// utxo.go
package main

import (
	"encoding/json"
	"go.etcd.io/bbolt"
)

// TxInput, TxOutput and UTXOSet types are now defined in types.go

func OpenUTXO(db *bbolt.DB) *UTXOSet {
	// 初始化 UTXO bucket
	db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte("utxo"))
		return err
	})
	return &UTXOSet{
		db:    db,
		utxos: make(map[string][]*TxOutput),
	}
}

// Apply a transaction to UTXO
func (u *UTXOSet) ApplyTx(tx *Tx) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.db.Update(func(btx *bbolt.Tx) error {
		b := btx.Bucket([]byte("utxo"))
		// Skip input removal for coinbase transactions
		if !isCoinbase(tx) {
			// Remove inputs
			for _, in := range tx.Inputs {
				b.Delete([]byte(in.Txid))
				delete(u.utxos, in.Txid)
			}
		}
		// Add outputs
		if len(tx.Outs) > 0 {
			outputs := make([]*TxOutput, len(tx.Outs))
			for idx, out := range tx.Outs {
				outCopy := out
				outputs[idx] = &outCopy
				key := tx.Txid
				data, _ := json.Marshal(out)
				b.Put([]byte(key), data)
			}
			u.utxos[tx.Txid] = outputs
		}
		return nil
	})
}

// Helper function to check if a transaction is coinbase
func isCoinbase(tx *Tx) bool {
	// 创世块coinbase交易没有输入
	if len(tx.Inputs) == 0 {
		return true
	}
	// 普通区块coinbase交易有特定格式的输入
	return len(tx.Inputs) == 1 &&
		tx.Inputs[0].Txid == "00000000000000000000000000000000" &&
		tx.Inputs[0].Idx == -1
}

// GetOutput returns specific transaction output
func (u *UTXOSet) GetOutput(txid string, idx int) (*TxOutput, bool) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	if outs, ok := u.utxos[txid]; ok {
		if idx >= 0 && idx < len(outs) && outs[idx] != nil {
			return outs[idx], true
		}
	}
	return nil, false
}

// Get balance of address
func (u *UTXOSet) GetBalance(addr string) uint64 {
	var total uint64
	u.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("utxo"))
		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var out TxOutput
			json.Unmarshal(v, &out)
			if out.To == addr {
				total += out.Value
			}
		}
		return nil
	})
	return total
}

// Rebuild UTXO from chain
func RebuildUTXOFromChain(db *bbolt.DB, chain *ChainStore, utxo *UTXOSet) error {
	// 清空内存中的UTXO集
	utxo.mu.Lock()
	utxo.utxos = make(map[string][]*TxOutput)
	utxo.mu.Unlock()

	// 清空数据库中的UTXO集
	err := db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("utxo"))
		if b == nil {
			var err error
			b, err = tx.CreateBucket([]byte("utxo"))
			if err != nil {
				return err
			}
		}
		b.ForEach(func(k, v []byte) error {
			b.Delete(k)
			return nil
		})
		return nil
	})
	if err != nil {
		return err
	}

	// 从区块链重建UTXO集
	blocks, err := chain.ExportAll()
	if err != nil {
		return err
	}

	for _, blk := range blocks {
		for _, tx := range blk.Txs {
			utxo.ApplyTx(tx)
			LogInfo("Applied tx %s from block %d to UTXO set", tx.Txid, blk.Index)
		}
	}
	LogInfo("UTXO rebuilt from chain, processed %d blocks", len(blocks))
	return nil
}

// PrintUTXO prints all UTXOs for debugging
func (u *UTXOSet) PrintUTXO() {
	u.mu.RLock()
	defer u.mu.RUnlock()

	LogInfo("Current UTXO set:")
	for txid, outs := range u.utxos {
		for idx, out := range outs {
			if out != nil {
				LogInfo("TxID: %s, Index: %d, Value: %d, To: %s",
					txid, idx, out.Value, out.To)
			}
		}
	}
}

// Clone creates a deep copy of the current UTXOSet (in-memory only)
func (u *UTXOSet) Clone() *UTXOSet {
	u.mu.RLock()
	defer u.mu.RUnlock()

	// 深拷贝 map
	newMap := make(map[string][]*TxOutput, len(u.utxos))
	for txid, outs := range u.utxos {
		outCopies := make([]*TxOutput, len(outs))
		for i, out := range outs {
			if out != nil {
				outCopy := *out
				outCopies[i] = &outCopy
			} else {
				outCopies[i] = nil
			}
		}
		newMap[txid] = outCopies
	}

	return &UTXOSet{
		db:    u.db, // DB 引用可以共享（不复制）
		utxos: newMap,
	}
}
