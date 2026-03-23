//consensus.go 公共函数文件
package main

import (
    "fmt"
    "math/big"
)

// VerifyBlock 对区块进行完整验证（P2P 和 Miner 共用）
func VerifyBlock(chain *ChainStore, utxo *UTXOSet, mempool *Mempool, block *Block, diffCalc func(height int) *big.Int, rewardCalc func(height int) uint64, timestampWindow int64) error {
    h, err := chain.GetHeight()
    if err != nil {
        return fmt.Errorf("failed to get chain height: %v", err)
    }
    if block.Index != h+1 {
        return fmt.Errorf("invalid block index: expected %d, got %d", h+1, block.Index)
    }

    prevBlock, err := chain.GetBlockByHeight(h)
    if err != nil {
        return fmt.Errorf("failed to get previous block: %v", err)
    }
    if block.PrevHash != prevBlock.Hash {
        return fmt.Errorf("invalid previous hash")
    }

    // 验证难度
    diff := diffCalc(block.Index)
    maxTarget := new(big.Int).Lsh(big.NewInt(1), 256)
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

    // coinbase + 交易验证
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

    utxoCopy := utxo.Clone()
    totalFees := uint64(0)
    spent := make(map[string]bool)

    for _, tx := range block.Txs[1:] {
        if len(tx.Inputs) == 0 || len(tx.Outs) == 0 {
            return fmt.Errorf("transaction %s has no inputs or outputs", tx.Txid)
        }
        if !VerifyTx(tx, utxoCopy, mempool) {
            return fmt.Errorf("invalid transaction %s", tx.Txid)
        }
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

    expectedReward := rewardCalc(block.Index)
    coinbaseTotal := uint64(0)
    for _, out := range coinbase.Outs {
        coinbaseTotal += out.Value
    }
    if coinbaseTotal > expectedReward+totalFees {
        return fmt.Errorf("coinbase reward %d exceeds %d", coinbaseTotal, expectedReward+totalFees)
    }

    // 时间戳验证
    if block.Timestamp <= prevBlock.Timestamp ||
        block.Timestamp < prevBlock.Timestamp+1 ||
        block.Timestamp > nowUnix()+timestampWindow {
        return fmt.Errorf("invalid block timestamp: %d (prev: %d, now: %d)",
            block.Timestamp, prevBlock.Timestamp, nowUnix())
    }

    return nil
}

// ---------------- 难度调整 ----------------
// 返回新的难度 big.Int
func CalcDifficultyBig(chain *ChainStore, height int, baseDiff int64, maxDiffAdjust int, targetBlockTime int, diffAdjustBlocks int, lastDiffBig *big.Int) *big.Int {
	base := big.NewInt(baseDiff)

	// 创世块或高度太低
	if height <= 1 || diffAdjustBlocks <= 1 {
		if lastDiffBig == nil {
			return new(big.Int).Set(base)
		}
		return new(big.Int).Set(lastDiffBig)
	}

	// 不是调整点，返回上一次难度
	if height%diffAdjustBlocks != 0 {
		if lastDiffBig == nil {
			return new(big.Int).Set(base)
		}
		return new(big.Int).Set(lastDiffBig)
	}

	// 收集最近 diffAdjustBlocks 个区块
	blocks := make([]*Block, 0, diffAdjustBlocks)
	for i := height - 1; i >= 1 && len(blocks) < diffAdjustBlocks; i-- {
		blk, err := chain.GetBlockByHeight(i)
		if err != nil || blk == nil {
			continue
		}
		blocks = append(blocks, blk)
	}
	if len(blocks) < 2 {
		return new(big.Int).Set(base)
	}

	// 计算实际平均出块时间
	var totalTime int64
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
	if ratio > float64(maxDiffAdjust) {
		ratio = float64(maxDiffAdjust)
	} else if ratio < 1.0/float64(maxDiffAdjust) {
		ratio = 1.0 / float64(maxDiffAdjust)
	}

	// 平滑调整
	smoothFactor := 0.45
	prevDiff := big.NewFloat(float64(baseDiff))
	if lastDiffBig != nil {
		prevDiff.SetInt(lastDiffBig)
	}
	ratioF := big.NewFloat(1.0 + smoothFactor*(ratio-1.0))
	newDiffF := new(big.Float).Mul(prevDiff, ratioF)

	newDiff := new(big.Int)
	newDiffF.Int(newDiff)

	if newDiff.Cmp(base) < 0 {
		newDiff.Set(base)
	}

	return new(big.Int).Set(newDiff)
}
