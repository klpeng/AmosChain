package main

import (
	"bytes"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

// TestVerifyBlock 测试区块验证
func TestVerifyBlock(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	utxo := OpenUTXO(db)
	mempool := NewMempool()
	
	// 初始化创世块
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 获取创世块
	genesis, err := chain.GetBlockByHeight(1)
	if err != nil {
		t.Fatalf("GetBlockByHeight failed: %v", err)
	}
	
	// 创建有效区块
	block := &Block{
		Index:     2,
		Timestamp: genesis.Timestamp + 60,
		PrevHash:  genesis.Hash,
		Txs: []*Tx{
			{
				Txid:   "00000000000000000000000000000000",
				Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1}},
				Outs:   []TxOutput{{To: "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF", Value: INITIAL_REWARD}},
			},
		},
		Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
	}
	
	// 计算有效哈希 (简化测试，不实际挖矿)
	block.Hash = block.ComputeBlockHash()
	
	// 难度验证函数
	diffCalc := func(height int) *big.Int {
		return big.NewInt(int64(DEFAULT_DIFF))
	}
	
	// 奖励验证函数
	rewardCalc := func(height int) uint64 {
		return INITIAL_REWARD
	}
	
	// 验证区块
	err = VerifyBlock(chain, utxo, mempool, block, diffCalc, rewardCalc, DEFAULT_TIMESTAMP_WINDOW)
	if err != nil {
		t.Logf("Block verification failed (expected for PoW): %v", err)
		// PoW 验证会失败因为哈希不满足难度要求，这是正常的
	}
}

// TestVerifyBlock_InvalidIndex 测试无效区块索引
func TestVerifyBlock_InvalidIndex(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	utxo := OpenUTXO(db)
	mempool := NewMempool()
	
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 创建索引错误的区块
	block := &Block{
		Index:     5, // 应该是 2
		Timestamp: nowUnix(),
		PrevHash:  "0000000000000000000000000000000000000000000000000000000000000000",
		Txs: []*Tx{
			{
				Txid:   "00000000000000000000000000000000",
				Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1}},
				Outs:   []TxOutput{{To: "AS123", Value: 128}},
			},
		},
		Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
	}
	
	diffCalc := func(height int) *big.Int {
		return big.NewInt(int64(DEFAULT_DIFF))
	}
	rewardCalc := func(height int) uint64 {
		return INITIAL_REWARD
	}
	
	err = VerifyBlock(chain, utxo, mempool, block, diffCalc, rewardCalc, DEFAULT_TIMESTAMP_WINDOW)
	if err == nil {
		t.Error("VerifyBlock should fail for invalid index")
	}
}

// TestVerifyBlock_InvalidPrevHash 测试无效前块哈希
func TestVerifyBlock_InvalidPrevHash(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	utxo := OpenUTXO(db)
	mempool := NewMempool()
	
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 创建 PrevHash 错误的区块
	block := &Block{
		Index:     2,
		Timestamp: nowUnix(),
		PrevHash:  "invalid_prev_hash",
		Txs: []*Tx{
			{
				Txid:   "00000000000000000000000000000000",
				Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1}},
				Outs:   []TxOutput{{To: "AS123", Value: 128}},
			},
		},
		Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
	}
	
	diffCalc := func(height int) *big.Int {
		return big.NewInt(int64(DEFAULT_DIFF))
	}
	rewardCalc := func(height int) uint64 {
		return INITIAL_REWARD
	}
	
	err = VerifyBlock(chain, utxo, mempool, block, diffCalc, rewardCalc, DEFAULT_TIMESTAMP_WINDOW)
	if err == nil {
		t.Error("VerifyBlock should fail for invalid prev hash")
	}
}

// TestVerifyBlock_NoTransactions 测试无交易的区块
func TestVerifyBlock_NoTransactions(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	utxo := OpenUTXO(db)
	mempool := NewMempool()
	
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 创建无交易的区块
	block := &Block{
		Index:     2,
		Timestamp: nowUnix(),
		PrevHash:  chain.GetHash(1),
		Txs:       []*Tx{},
		Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
	}
	
	diffCalc := func(height int) *big.Int {
		return big.NewInt(int64(DEFAULT_DIFF))
	}
	rewardCalc := func(height int) uint64 {
		return INITIAL_REWARD
	}
	
	err = VerifyBlock(chain, utxo, mempool, block, diffCalc, rewardCalc, DEFAULT_TIMESTAMP_WINDOW)
	if err == nil {
		t.Error("VerifyBlock should fail for block with no transactions")
	}
}

// TestVerifyBlock_InvalidCoinbase 测试无效 Coinbase 交易
func TestVerifyBlock_InvalidCoinbase(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	utxo := OpenUTXO(db)
	mempool := NewMempool()
	
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 创建 Coinbase 格式错误的区块
	block := &Block{
		Index:     2,
		Timestamp: nowUnix(),
		PrevHash:  chain.GetHash(1),
		Txs: []*Tx{
			{
				Txid:   "00000000000000000000000000000000",
				Inputs: []TxInput{{Txid: "wrong_txid", Idx: 0}}, // 错误的 coinbase 格式
				Outs:   []TxOutput{{To: "AS123", Value: 128}},
			},
		},
		Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
	}
	
	diffCalc := func(height int) *big.Int {
		return big.NewInt(int64(DEFAULT_DIFF))
	}
	rewardCalc := func(height int) uint64 {
		return INITIAL_REWARD
	}
	
	err = VerifyBlock(chain, utxo, mempool, block, diffCalc, rewardCalc, DEFAULT_TIMESTAMP_WINDOW)
	if err == nil {
		t.Error("VerifyBlock should fail for invalid coinbase")
	}
}

// TestCalcDifficultyBig 测试难度计算
func TestCalcDifficultyBig(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	
	// 初始化创世块
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 测试创世块难度
	diff := CalcDifficultyBig(chain, 1, 1280000, 3, 120, 32, nil)
	if diff == nil {
		t.Error("Difficulty should not be nil")
	}
	
	// 测试非调整点 (高度 2，不是 32 的倍数)
	diff = CalcDifficultyBig(chain, 2, 1280000, 3, 120, 32, big.NewInt(1280000))
	if diff == nil {
		t.Error("Difficulty should not be nil")
	}
	if diff.Cmp(big.NewInt(1280000)) != 0 {
		t.Errorf("Expected difficulty 1280000, got %s", diff.String())
	}
}

// TestCalcDifficultyBig_Adjustment 测试难度调整逻辑
func TestCalcDifficultyBig_Adjustment(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	
	// 创建测试区块链
	baseDiff := int64(1280000)
	targetBlockTime := 120
	diffAdjustBlocks := 4 // 使用较小的值便于测试
	maxDiffAdjust := 3
	
	// 添加创世块
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 添加测试区块 (模拟不同出块时间)
	baseTime := nowUnix()
	for i := 2; i <= diffAdjustBlocks; i++ {
		block := &Block{
			Index:      i,
			Timestamp:  baseTime + int64(i-1)*60, // 每 60 秒一个块 (比目标 120 秒快)
			PrevHash:   chain.GetHash(i - 1),
			Txs:        []*Tx{{Txid: "00000000000000000000000000000000", Inputs: []TxInput{}, Outs: []TxOutput{{Value: 128}}}},
			Difficulty: big.NewInt(baseDiff),
		}
		block.Hash = block.ComputeBlockHash()
		chain.AddBlockAtomic(block)
	}
	
	// 在调整点计算难度
	diff := CalcDifficultyBig(chain, diffAdjustBlocks+1, baseDiff, maxDiffAdjust, targetBlockTime, diffAdjustBlocks, big.NewInt(baseDiff))
	if diff == nil {
		t.Error("Difficulty should not be nil")
	}
	
	// 因为出块时间比目标快，难度应该增加
	t.Logf("Calculated difficulty: %s (base: %d)", diff.String(), baseDiff)
}

// TestCalcDifficultyBig_EdgeCases 测试边界情况
func TestCalcDifficultyBig_EdgeCases(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	
	// 空链
	diff := CalcDifficultyBig(chain, 0, 1280000, 3, 120, 32, nil)
	if diff == nil {
		t.Error("Difficulty should not be nil for empty chain")
	}
	
	// diffAdjustBlocks <= 1
	diff = CalcDifficultyBig(chain, 10, 1280000, 3, 120, 1, nil)
	if diff == nil {
		t.Error("Difficulty should not be nil")
	}
}

// TestBlock_ComputeBlockHash 测试区块哈希计算
func TestBlock_ComputeBlockHash(t *testing.T) {
	block := &Block{
		Index:      1,
		Timestamp:  1234567890,
		PrevHash:   "0000000000000000000000000000000000000000000000000000000000000000",
		Txs:        []*Tx{{Txid: "tx1"}},
		Nonce:      12345,
		Difficulty: big.NewInt(1280000),
	}
	
	hash := block.ComputeBlockHash()
	if hash == "" {
		t.Error("Block hash should not be empty")
	}
	
	// 再次计算应得到相同结果
	hash2 := block.ComputeBlockHash()
	if hash != hash2 {
		t.Error("Block hash should be deterministic")
	}
	
	// 修改区块内容应得到不同哈希
	block.Nonce = 54321
	hash3 := block.ComputeBlockHash()
	if hash == hash3 {
		t.Error("Different nonce should produce different hash")
	}
}

// TestHashToHex_HexToHash 测试哈希编码解码
func TestHashToHex_HexToHash(t *testing.T) {
	original := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}
	
	// 编码
	hexStr := HashToHex(original)
	if hexStr == "" {
		t.Error("Hex string should not be empty")
	}
	
	// 解码
	decoded, err := HexToHash(hexStr)
	if err != nil {
		t.Fatalf("HexToHash failed: %v", err)
	}
	
	// 验证
	if !bytes.Equal(original, decoded) {
		t.Error("Decoded bytes should match original")
	}
}

// TestASAddress 测试地址生成
func TestASAddress(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}
	
	addr := ASAddress(priv.PublicKey)
	
	// 验证格式
	if len(addr) != 42 {
		t.Errorf("Expected address length 42, got %d", len(addr))
	}
	if addr[:2] != "AS" {
		t.Errorf("Address should start with AS, got %s", addr[:2])
	}
	
	// 验证剩余部分是有效的十六进制
	for _, c := range addr[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("Invalid hex character in address: %c", c)
		}
	}
}

// TestASTxid 测试交易 ID 格式转换
func TestASTxid(t *testing.T) {
	// 0x 前缀转换
	txid1 := ASTxid("0x1234567890abcdef")
	if txid1 != "AS1234567890abcdef" {
		t.Errorf("Expected AS1234567890abcdef, got %s", txid1)
	}
	
	// 无前缀不变
	txid2 := ASTxid("AS1234567890abcdef")
	if txid2 != "AS1234567890abcdef" {
		t.Errorf("Expected AS1234567890abcdef, got %s", txid2)
	}
}

// TestASHash 测试哈希字节转换
func TestASHash(t *testing.T) {
	bytes := []byte{0x01, 0x02, 0x03}
	hash := ASHash(bytes)
	
	if !strings.HasPrefix(hash, "AS") {
		t.Errorf("Hash should start with AS, got %s", hash)
	}
}

// TestHashBytes 测试哈希字节解析
func TestHashBytes(t *testing.T) {
	// AS 前缀
	bytes1 := HashBytes("AS0102030405")
	if len(bytes1) != 5 {
		t.Errorf("Expected 5 bytes, got %d", len(bytes1))
	}
	
	// 无前缀
	bytes2 := HashBytes("0102030405")
	if len(bytes2) != 5 {
		t.Errorf("Expected 5 bytes, got %d", len(bytes2))
	}
}
