// miner.go
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"sync/atomic"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
)

const (
	INITIAL_REWARD                   = 128
	BLOCK_HALVING                    = 100000
	MIN_REWARD                       = 1
	MAX_TOTAL                        = uint64(100_000_000)
	DEFAULT_TIMESTAMP_WINDOW         = 120 // 默认时间戳验证窗口(秒)
	DEFAULT_TARGET_BLOCK_TIME        = 120 // 默认目标出块时间(秒)
	DEFAULT_DIFFICULTY_ADJUST_BLOCKS = 32 // 默认难度调整区块数
	DEFAULT_MAX_DIFFICULTY_ADJUST    = 3  // 默认最大难度调整系数
)

func NewMiner(chain *ChainStore, utxo *UTXOSet, mempool *Mempool, workers, baseDiff int, config ...map[string]int) *Miner {
	m := &Miner{
		chain:    chain,
		utxo:     utxo,
		mempool:  mempool,
		workers:  workers,
		baseDiff: baseDiff,
		stopChan: make(chan struct{}),
		candidateCh:      make(chan *Block, workers*50),
		workerDoneCh:     make(chan struct{}, workers),
		totalIssued:      chain.GetTotalIssued(),
		logCh:            make(chan string, 2048),
		timestampWindow:  DEFAULT_TIMESTAMP_WINDOW,
		targetBlockTime:  DEFAULT_TARGET_BLOCK_TIME,
		diffAdjustBlocks: DEFAULT_DIFFICULTY_ADJUST_BLOCKS,
		maxDiffAdjust:    DEFAULT_MAX_DIFFICULTY_ADJUST,
	}

	// 随机数种子（避免每次运行随机行为一致）
	rand.Seed(time.Now().UnixNano())

	if len(config) > 0 {
		if val, ok := config[0]["timestampWindow"]; ok {
			m.timestampWindow = val
		}
		if val, ok := config[0]["targetBlockTime"]; ok {
			m.targetBlockTime = val
		}
		if val, ok := config[0]["diffAdjustBlocks"]; ok {
			m.diffAdjustBlocks = val
		}
		if val, ok := config[0]["maxDiffAdjust"]; ok {
			m.maxDiffAdjust = val
		}
	}
	
	// 初始化链高度和难度
	m.totalIssued = chain.GetTotalIssued()
	if h, err := chain.GetHeight(); err == nil {
		atomic.StoreUint64(&m.lastHeightWritten, uint64(h))
	}
	m.refreshDifficulty()
	
	return m
}

func (m *Miner) Start(rewardAddr string) {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		LogMiner("miner already running")
		return
	}
	m.running = true
	m.mu.Unlock()
	
	// 启动前刷新一次难度
	m.refreshDifficulty()

	go m.logLoop()

	// 动态调整 candidateCh 缓冲，下限 workers*500，上限 workers*5000
	wantCap := m.workers * 1000
	if wantCap < 500 {
		wantCap = 500
	}
	if wantCap > 5000*m.workers {
		wantCap = 5000 * m.workers
	}
	// 如果当前容量不等于期望容量，直接新建一个替换掉
	if cap(m.candidateCh) != wantCap {
		m.candidateCh = make(chan *Block, wantCap)
	}

	m.wg.Add(1)
	if h, err := m.chain.GetHeight(); err == nil {
		atomic.StoreUint64(&m.lastHeightWritten, uint64(h))
	}
	go m.coordinator(rewardAddr)

	for i := 0; i < m.workers; i++ {
		m.wg.Add(1)
		LogMiner("Starting worker %d", i)
		go func(workerID int) {
			defer LogMiner("Worker %d exited", workerID)
			m.mineLoop(rewardAddr, workerID)
		}(i)
	}
}

func (m *Miner) Stop() {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return
	}
	m.running = false
	close(m.stopChan) // 通知所有 goroutine 停止
	m.mu.Unlock()

	// 等待所有 worker/coordinator 退出
	m.wg.Wait()

	// 停止日志循环
	close(m.logCh)

	// 重新初始化 channels，保证下次 Start 干净
	m.stopChan = make(chan struct{})
	m.candidateCh = make(chan *Block, m.workers*50)
	m.workerDoneCh = make(chan struct{}, m.workers)
}


func (m *Miner) refreshDifficulty() {
    if h, err := m.chain.GetHeight(); err == nil && h > 0 {
        if blk, err := m.chain.GetBlockByHeight(h); err == nil && blk != nil && blk.Difficulty != nil {
            m.lastDiffBig = new(big.Int).Set(blk.Difficulty)
        }
    }
}


func (m *Miner) logLoop() {
	for msg := range m.logCh {
		LogMiner(msg)
	}
}

// coordinator 循环
func (m *Miner) coordinator(rewardAddr string) {
	LogMiner("coordinator: started")
	defer m.wg.Done()

	for {
		select {
		case <-m.stopChan:
			LogMiner("coordinator: stopping")
			return
		case firstBlk := <-m.candidateCh:
			blocks := []*Block{firstBlk}
		BatchDrain:
			for len(blocks) < 100 {
				select {
				case b := <-m.candidateCh:
					blocks = append(blocks, b)
				default:
					break BatchDrain
				}
			}

			for _, block := range blocks {
				// 获取当前链高度和前一个区块哈希
				currentHeight, err := m.chain.GetHeight()
				if err != nil {
					m.logCh <- fmt.Sprintf("coordinator: failed to get chain height: %v", err)
					continue
				}
				currentHash := m.chain.GetHash(currentHeight)

				// 去重：已写入的高度直接跳过
				if uint64(block.Index) <= atomic.LoadUint64(&m.lastHeightWritten) {
					continue
				}

				// 索引或前置哈希不匹配就跳过
				if block.Index != currentHeight+1 || block.PrevHash != currentHash {
					m.logCh <- fmt.Sprintf(
						"coordinator: skipping block #%d, chain height=%d, prevHash mismatch (blockPrev=%s, chainPrev=%s)",
						block.Index, currentHeight, block.PrevHash, currentHash)
					continue
				}

				// 验证块
				if err := m.verifyBlock(block); err != nil {
					LogMiner("coordinator: block %d verification failed: %v", block.Index, err)
					continue
				}

				// 尝试写入链
				LogMiner("coordinator: attempting AddBlockAtomic block %d prevHash=%s", block.Index, block.PrevHash)
				if err := m.chain.AddBlockAtomic(block); err != nil {
					LogMiner("coordinator: AddBlockAtomic failed for block %d: %v", block.Index, err)
					continue
				}
				
				// 成功提交区块后，通知 miner 更新 lastDiffBig
				m.CommitBlock(block)  // 这里调用 CommitBlock
				
				// 块写入成功再计算奖励
				coinbaseReward := uint64(0)
				for _, out := range block.Txs[0].Outs {
					coinbaseReward += out.Value
				}
				if atomic.LoadUint64(&m.totalIssued)+coinbaseReward > MAX_TOTAL {
					continue
				}

				// 写入成功，更新状态
				m.mu.Lock()
				m.mempool.Clear()
				atomic.AddUint64(&m.totalIssued, coinbaseReward)
				atomic.StoreUint64(&m.lastHeightWritten, uint64(block.Index))
				curTotal := atomic.LoadUint64(&m.totalIssued)
				m.mu.Unlock()

				select {
				case m.logCh <- fmt.Sprintf("mined block #%d reward=%d totalIssued=%d hash=%s",
					block.Index, coinbaseReward, curTotal, block.Hash):
				default:
				}

				if pm := GetPeerManager(); pm != nil {
					go broadcastToPeers(pm, Message{
						Type: "block",
						ID:   sha256Hex([]byte(block.Hash)),
						Data: MarshalBlock(block),
					})
				}
			}
		}
	}
}

// Worker 循环
func (m *Miner) mineLoop(rewardAddr string, workerID int) {
	defer m.wg.Done()
	nonceStart := uint64(workerID)
	nonceStep := uint64(m.workers)

	lastHeartbeat := time.Now()
	hashCount := 0
	lastDropLog := time.Now().Add(-10 * time.Second)

	for {
		select {
		case <-m.stopChan:
			return
		default:
			block := m.getBlockTemplate(rewardAddr)
			if block == nil {
				m.logCh <- fmt.Sprintf("worker %d: failed to get block template", workerID)
				time.Sleep(10 * time.Millisecond)
				continue
			}

			// 避免重复生成已写入的块
			if uint64(block.Index) <= atomic.LoadUint64(&m.lastHeightWritten) {
				time.Sleep(1 * time.Millisecond)
				continue
			}

			block.Nonce = nonceStart
			diff := m.calcDifficultyBig(block.Index)
			maxTarget := new(big.Int).Lsh(big.NewInt(1), 256) // 2^256
			target := new(big.Int).Div(maxTarget, diff)
			if target.Sign() == 0 {
				target.SetInt64(1)
			}

			// 构建基础数据缓冲
			buf := new(bytes.Buffer)
			prevHashBytes, _ := HexToHash(block.PrevHash)
			_ = binary.Write(buf, binary.BigEndian, uint32(block.Index))
			_ = binary.Write(buf, binary.BigEndian, block.Timestamp)
			buf.Write(prevHashBytes)
			_ = binary.Write(buf, binary.BigEndian, block.Difficulty)

			txIDs := make([]string, len(block.Txs))
			for i, tx := range block.Txs {
				txIDs[i] = tx.Txid
			}
			buf.Write(computeMerkleRoot(txIDs))

			found := false
			for i := 0; i < 50000 && !found; i++ {
				select {
				case <-m.stopChan:
					return
				default:
					tmpBuf := bytes.NewBuffer(buf.Bytes())
					_ = binary.Write(tmpBuf, binary.BigEndian, block.Nonce)
					hash := crypto.Keccak256(tmpBuf.Bytes())
					hashCount++

					if new(big.Int).SetBytes(hash).Cmp(target) < 0 {
						block.Hash = HashToHex(hash)

						queueLen := len(m.candidateCh)
						if queueLen > cap(m.candidateCh)*3/4 {
							if time.Since(lastDropLog) > 5*time.Second {
								m.logCh <- fmt.Sprintf("worker %d: candidateCh nearly full (%d/%d)",
									workerID, queueLen, cap(m.candidateCh))
								lastDropLog = time.Now()
							}
							// 动态丢弃
							dropProb := float64(queueLen)/float64(cap(m.candidateCh)) - 0.75
							if rand.Float64() < dropProb {
								continue
							}
						}

						// 非阻塞入队
						blkSnapshot := deepCopyBlock(block)
						select {
						case m.candidateCh <- blkSnapshot:
						default:
							// 队列满丢弃
							if time.Since(lastDropLog) > 5*time.Second {
								m.logCh <- fmt.Sprintf("worker %d: queue full, drop block %d (%d/%d)",
									workerID, block.Index, queueLen, cap(m.candidateCh))
								lastDropLog = time.Now()
							}
						}

						found = true
						break
					}

					block.Nonce += nonceStep

					// 每秒心跳
					if time.Since(lastHeartbeat) >= 1*time.Second {
						hashrate := float64(hashCount) / time.Since(lastHeartbeat).Seconds()
						m.logCh <- fmt.Sprintf("worker %d: mining, nonce=%d, hashrate=%.2f H/s, queue=%d/%d",
							workerID, block.Nonce, hashrate, len(m.candidateCh), cap(m.candidateCh))
						lastHeartbeat = time.Now()
						hashCount = 0
					}
				}
			}

			// 动态限速
			queueUsage := float64(len(m.candidateCh)) / float64(cap(m.candidateCh))
			sleepDuration := 1 * time.Millisecond
			if queueUsage > 0.9 {
				sleepDuration = 50 * time.Millisecond
			} else if queueUsage > 0.75 {
				sleepDuration = 10 * time.Millisecond
			}
			time.Sleep(sleepDuration)
		}
	}
}

// 获取 block template
func (m *Miner) getBlockTemplate(rewardAddr string) *Block {
	m.mu.Lock()
	h, _ := m.chain.GetHeight()
	prevBlock, _ := m.chain.GetBlockByHeight(h)
	prevHash := ""
	if prevBlock != nil {
		prevHash = prevBlock.Hash
	}
	m.mu.Unlock()

	rawTxs := m.mempool.Snapshot()
	validTxs := make([]*Tx, 0, len(rawTxs))
	utxoCopy := m.utxo.Clone()

	for _, tx := range rawTxs {
		if len(tx.Inputs) == 0 {
			continue
		}
		if !tx.VerifySignatures() {
			continue
		}
		if !VerifyTx(tx, utxoCopy, m.mempool) {
			continue
		}
		allInputsValid := true
		for _, in := range tx.Inputs {
			if _, ok := utxoCopy.GetOutput(in.Txid, in.Idx); !ok {
				allInputsValid = false
				break
			}
		}
		if allInputsValid {
			validTxs = append(validTxs, tx)
			utxoCopy.ApplyTx(tx)
		}
	}

	reward := m.calcReward(h + 1)
	if reward == 0 {
		return nil
	}

	totalFees := uint64(0)
	for _, tx := range validTxs {
		totalFees += tx.Fee
	}

	coinbase := &Tx{
		Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1, Signature: []byte{}}},
		Outs:   []TxOutput{{To: rewardAddr, Value: reward + totalFees}},
		Fee:    0,
	}

	data := struct {
		Tx    *Tx
		Block int
		Time  int64
	}{Tx: coinbase, Block: h + 1, Time: nowUnix()}
	hash := sha256.Sum256([]byte(fmt.Sprintf("%v", data)))
	coinbase.Txid = hex.EncodeToString(hash[:])

	txs := append([]*Tx{coinbase}, validTxs...)

	merkleRoot, _ := computeMerkleRootSafe(func() []string {
		ids := make([]string, len(txs))
		for i, tx := range txs {
			ids[i] = tx.Txid
		}
		return ids
	}())

	timestamp := nowUnix()
	if prevBlock != nil && timestamp <= prevBlock.Timestamp {
		timestamp = prevBlock.Timestamp + 1
	}

	return &Block{
		Index:      h + 1,
		Timestamp:  timestamp,
		PrevHash:   prevHash,
		Txs:        txs,
		MerkleRoot: merkleRoot,
		Difficulty: m.calcDifficultyBig(h + 1),
	}
}


func (m *Miner) calcReward(height int) uint64 {
	halvings := (height - 1) / BLOCK_HALVING
	reward := uint64(INITIAL_REWARD)
	for i := 0; i < halvings; i++ {
		reward /= 2
		if reward < MIN_REWARD {
			reward = MIN_REWARD
			break
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.totalIssued >= MAX_TOTAL {
		return 0
	}
	if m.totalIssued+reward > MAX_TOTAL {
		return MAX_TOTAL - m.totalIssued
	}
	return reward
}

func (m *Miner) verifyBlock(block *Block) error {
	h, err := m.chain.GetHeight()
	if err != nil {
		m.logCh <- fmt.Sprintf("failed to get chain height: %v", err)
		return fmt.Errorf("failed to get chain height: %v", err)
	}
	MinerLogger.Printf("chain height=%d, got block #%d", h, block.Index)
	if block.Index != h+1 {
		MinerLogger.Printf("invalid block index: expected %d, got %d", h+1, block.Index)
		return fmt.Errorf("invalid block index")
	}
	blk, err := m.chain.GetBlockByHeight(h)
	if block.PrevHash != blk.Hash {
		return fmt.Errorf("invalid previous hash")
	}

	diff := m.calcDifficultyBig(block.Index)
	maxTarget := new(big.Int).Lsh(big.NewInt(1), 256) // 2^256
	target := new(big.Int).Div(maxTarget, diff)
	if target.Sign() == 0 {
		target.SetInt64(1)
	}

	hash := block.ComputeBlockHash()
	hashBytes, err := HexToHash(hash)
	if err != nil {
		return fmt.Errorf("invalid block hash")
	}
	if new(big.Int).SetBytes(hashBytes).Cmp(target) >= 0 {
		return fmt.Errorf("insufficient proof of work")
	}

	if len(block.Txs) == 0 {
		return fmt.Errorf("block must contain at least one transaction")
	}

	// 严格验证第一个交易必须是coinbase交易
	if len(block.Txs) == 0 {
		return fmt.Errorf("block must contain at least one transaction")
	}
	coinbase := block.Txs[0]
	if len(coinbase.Inputs) != 1 ||
		coinbase.Inputs[0].Txid != "00000000000000000000000000000000" ||
		coinbase.Inputs[0].Idx != -1 ||
		len(coinbase.Inputs[0].Signature) != 0 ||
		len(coinbase.Outs) == 0 {
		return fmt.Errorf("first transaction must be coinbase")
	}

	utxoCopy := m.utxo.Clone()
	totalFees := uint64(0)
	spent := make(map[string]bool)

	for _, tx := range block.Txs[1:] {
		// 加强交易验证
		if len(tx.Inputs) == 0 || len(tx.Outs) == 0 {
			return fmt.Errorf("transaction %s has no inputs or outputs", tx.Txid)
		}
		if !VerifyTx(tx, utxoCopy, m.mempool) {
			return fmt.Errorf("invalid transaction %s", tx.Txid)
		}
		// 检查交易签名
		if !tx.VerifySignatures() {
			return fmt.Errorf("invalid signatures in transaction %s", tx.Txid)
		}
		for _, in := range tx.Inputs {
			key := fmt.Sprintf("%s:%d", in.Txid, in.Idx)
			if spent[key] {
				return fmt.Errorf("double spend in block: %s", key)
			}
			if _, ok := utxoCopy.GetOutput(in.Txid, in.Idx); !ok {
				return fmt.Errorf("invalid input %s", key)
			}
			spent[key] = true
		}
		utxoCopy.ApplyTx(tx)
		totalFees += tx.Fee
	}

	expectedReward := m.calcReward(block.Index)
	coinbaseTotal := uint64(0)
	for _, out := range coinbase.Outs {
		coinbaseTotal += out.Value
	}
	if coinbaseTotal > expectedReward+totalFees {
		return fmt.Errorf("coinbase reward %d exceeds %d", coinbaseTotal, expectedReward+totalFees)
	}

	prevBlock, err := m.chain.GetBlockByHeight(block.Index - 1)
	if err != nil {
		return fmt.Errorf("failed to get previous block: %v", err)
	}
	// 可配置的时间戳验证窗口
	if block.Timestamp <= prevBlock.Timestamp ||
		block.Timestamp < prevBlock.Timestamp+1 ||
		block.Timestamp > nowUnix()+int64(m.timestampWindow) {
		return fmt.Errorf("invalid block timestamp: %d (prev: %d, now: %d)",
			block.Timestamp, prevBlock.Timestamp, nowUnix())
	}

	return nil
}

//难度调整，挖矿核心策略
func (m *Miner) calcDifficultyBig(height int) *big.Int {
    baseDiff := big.NewInt(int64(m.baseDiff))
    maxAdjust := m.maxDiffAdjust
    targetBlockTime := m.targetBlockTime
    nBlocks := m.diffAdjustBlocks
    smoothFactor := 0.45 // 平滑系数, 0~1, 越小越平滑

    // 创世块或高度过低
    if height <= 1 || nBlocks <= 1 {
        if m.lastDiffBig == nil {
            m.lastDiffBig = new(big.Int).Set(baseDiff)
        }
        return new(big.Int).Set(m.lastDiffBig)
    }

    // 不是调整点，返回上一次难度
    if height%nBlocks != 0 {
        if m.lastDiffBig == nil {
            m.lastDiffBig = new(big.Int).Set(baseDiff)
        }
        return new(big.Int).Set(m.lastDiffBig)
    }

    // 收集最近 nBlocks 区块
    blocks := make([]*Block, 0, nBlocks)
    for i := height - 1; i >= 1 && len(blocks) < nBlocks; i-- {
        blk, err := m.chain.GetBlockByHeight(i)
        if err != nil || blk == nil {
            continue
        }
        blocks = append(blocks, blk)
    }
    if len(blocks) < 2 {
        return new(big.Int).Set(baseDiff)
    }

    // 计算实际平均出块时间 (滑动平均)
    var totalTime int64 = 0
    for i := 0; i < len(blocks)-1; i++ {
        dt := blocks[i].Timestamp - blocks[i+1].Timestamp
        if dt <= 0 {
            dt = 1
        }
        totalTime += dt
    }
    avgBlockTime := float64(totalTime) / float64(len(blocks)-1)

    expectedTime := float64(targetBlockTime)
    ratio := expectedTime / avgBlockTime

    // 限制最大调整倍数
    if ratio > float64(maxAdjust) {
        ratio = float64(maxAdjust)
    } else if ratio < 1.0/float64(maxAdjust) {
        ratio = 1.0 / float64(maxAdjust)
    }

    // 计算新的难度，加入平滑系数
    prevDiff := big.NewFloat(float64(m.baseDiff))
    if m.lastDiffBig != nil {
        prevDiff.SetInt(m.lastDiffBig)
    }

    ratioF := big.NewFloat(1.0 + smoothFactor*(ratio-1.0)) // 平滑调整
    newDiffF := new(big.Float).Mul(prevDiff, ratioF)

    newDiff := new(big.Int)
    newDiffF.Int(newDiff)

    if newDiff.Cmp(baseDiff) < 0 {
        newDiff.Set(baseDiff)
    }

    return new(big.Int).Set(newDiff)
}


// 提交新区块时，更新 lastDiffBig
func (m *Miner) CommitBlock(block *Block) {
    m.lastDiffBig = block.Difficulty
}



// GetPeerManager is defined in p2p.go
func MarshalBlock(block *Block) []byte {
	data, _ := json.Marshal(block)
	return data
}

func (b *Block) ComputeBlockHash() string {
	buf := new(bytes.Buffer)
	prevHashBytes, _ := HexToHash(b.PrevHash)
	_ = binary.Write(buf, binary.BigEndian, uint32(b.Index))
	_ = binary.Write(buf, binary.BigEndian, b.Timestamp)
	buf.Write(prevHashBytes)
	_ = binary.Write(buf, binary.BigEndian, b.Difficulty)

	txIDs := make([]string, len(b.Txs))
	for i, tx := range b.Txs {
		txIDs[i] = tx.Txid
	}
	buf.Write(computeMerkleRoot(txIDs))
	_ = binary.Write(buf, binary.BigEndian, b.Nonce)

	hash := crypto.Keccak256(buf.Bytes())
	b.Hash = HashToHex(hash)
	return b.Hash
}

func computeMerkleRoot(txIDs []string) []byte {
	if len(txIDs) == 0 {
		return make([]byte, 32)
	}
	hashes := make([][]byte, len(txIDs))
	for i, txid := range txIDs {
		hash, err := HexToHash(txid)
		if err != nil {
			LogMiner("invalid txid in merkle root: %s", txid)
			hash = make([]byte, 32)
		}
		hashes[i] = hash
	}
	for len(hashes) > 1 {
		var level [][]byte
		for i := 0; i < len(hashes); i += 2 {
			left := hashes[i]
			right := left
			if i+1 < len(hashes) {
				right = hashes[i+1]
			}
			level = append(level, crypto.Keccak256(append(left, right...)))
		}
		hashes = level
	}
	return hashes[0]
}

func computeMerkleRootSafe(txIDs []string) (string, error) {
	root := computeMerkleRoot(txIDs) // []byte
	return HashToHex(root), nil
}

// 深拷贝区块，避免 worker 和 coordinator 之间数据竞争
func deepCopyBlock(b *Block) *Block {
	if b == nil {
		return nil
	}
	copyBlk := *b

	if b.Txs != nil {
		copyBlk.Txs = make([]*Tx, len(b.Txs))
		for i, tx := range b.Txs {
			if tx == nil {
				continue
			}
			txCopy := *tx
			if tx.Inputs != nil {
				txCopy.Inputs = make([]TxInput, len(tx.Inputs))
				copy(txCopy.Inputs, tx.Inputs)
			}
			if tx.Outs != nil {
				txCopy.Outs = make([]TxOutput, len(tx.Outs))
				copy(txCopy.Outs, tx.Outs)
			}
			// 深拷贝签名
			for j := range txCopy.Inputs {
				if tx.Inputs[j].Signature != nil {
					sig := make([]byte, len(tx.Inputs[j].Signature))
					copy(sig, tx.Inputs[j].Signature)
					txCopy.Inputs[j].Signature = sig
				}
			}
			copyBlk.Txs[i] = &txCopy
		}
	}

	if b.MerkleRoot != "" {
		copyBlk.MerkleRoot = b.MerkleRoot
	}

	return &copyBlk
}
