// tx.go
package main

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/ethereum/go-ethereum/crypto"
)

// Tx类型定义已移至types.go

func SignTx(tx *Tx, priv *ecdsa.PrivateKey) {
	if priv == nil {
		return
	}
	data, _ := json.Marshal(tx.Inputs)
	hash := crypto.Keccak256Hash(data)
	sig, _ := crypto.Sign(hash.Bytes(), priv)
	tx.Sig = sig
	tx.Txid = sha256Hex(data)
}

func (tx *Tx) VerifySignatures() bool {
	for i, in := range tx.Inputs {
		if len(in.Signature) == 0 || len(in.PubKey) == 0 {
			return false
		}

		// 构造签名消息：通常是交易哈希 + 输入索引
		msg := tx.HashForInput(i)
		pubKey, err := crypto.UnmarshalPubkey(in.PubKey)
		if err != nil {
			return false
		}

		if !crypto.VerifySignature(crypto.FromECDSAPub(pubKey), msg, in.Signature[:len(in.Signature)-1]) {
			return false
		}
	}
	return true
}

// HashForInput 构造用于签名的交易哈希
func (tx *Tx) HashForInput(idx int) []byte {
	copyTx := *tx
	for i := range copyTx.Inputs {
		copyTx.Inputs[i].Signature = nil
	}
	data, _ := json.Marshal(copyTx)
	hash := crypto.Keccak256(data)
	return hash
}

// Verify transaction validity
func VerifyTx(tx *Tx, utxo *UTXOSet, mempool *Mempool) bool {
	// Check inputs exist
	for _, in := range tx.Inputs {
		if utxoVal := utxo.GetBalance(in.Txid); utxoVal == 0 {
			return false
		}
	}
	// Check double spend in mempool
	for _, t := range mempool.Snapshot() {
		for _, in := range t.Inputs {
			for _, nin := range tx.Inputs {
				if in.Txid == nin.Txid && in.Idx == nin.Idx {
					return false
				}
			}
		}
	}
	return tx.VerifySignatures()
}

// ComputeTxID 计算交易的唯一 ID（基于内容的哈希）
func ComputeTxID(tx *Tx) {
	// 先备份 Signature，coinbase 输入签名为 nil
	sigBackup := make([][]byte, len(tx.Inputs))
	for i := range tx.Inputs {
		sigBackup[i] = tx.Inputs[i].Signature
		tx.Inputs[i].Signature = nil
	}

	// 如果是coinbase交易，添加额外唯一标识
	if isCoinbase(tx) {
		extraData := struct {
			Tx      *Tx
			Counter int64
		}{
			Tx:      tx,
			Counter: nowUnix(),
		}
		data, _ := json.Marshal(extraData)
		hash := sha256.Sum256(data)
		tx.Txid = hex.EncodeToString(hash[:])
	} else {
		// 普通交易
		data, _ := json.Marshal(tx)
		hash := sha256.Sum256(data)
		tx.Txid = hex.EncodeToString(hash[:])
	}

	// 恢复原来的签名
	for i := range tx.Inputs {
		tx.Inputs[i].Signature = sigBackup[i]
	}
}
