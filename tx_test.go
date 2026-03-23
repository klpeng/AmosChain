package main

import (
	"bytes"
	"crypto/ecdsa"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

// generateTestKey 生成测试用密钥对
func generateTestKey(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}
	
	addr := ASAddress(priv.PublicKey)
	return priv, addr
}

// TestSignTx 测试交易签名
func TestSignTx(t *testing.T) {
	priv, fromAddr := generateTestKey(t)
	_, toAddr := generateTestKey(t)
	
	// 创建交易
	tx := &Tx{
		Inputs: []TxInput{
			{
				Txid:   "test_txid_12345678901234567890123456",
				Idx:    0,
				PubKey: crypto.FromECDSAPub(&priv.PublicKey),
			},
		},
		Outs: []TxOutput{
			{To: toAddr, Value: 100},
			{To: fromAddr, Value: 50}, // 找零
		},
		Fee: 0,
	}
	
	// 签名前 Txid 应为空或初始值
	if tx.Txid != "" {
		t.Log("Txid before sign:", tx.Txid)
	}
	
	// 签名
	SignTx(tx, priv)
	
	// 验证签名后 Txid 不为空
	if tx.Txid == "" {
		t.Error("Txid should not be empty after signing")
	}
	
	// 验证签名不为空
	if tx.Sig == nil || len(tx.Sig) == 0 {
		t.Error("Signature should not be empty after signing")
	}
}

// TestSignTx_NilPrivKey 测试空私钥签名
func TestSignTx_NilPrivKey(t *testing.T) {
	tx := &Tx{
		Inputs: []TxInput{
			{Txid: "test", Idx: 0},
		},
		Outs: []TxOutput{{To: "AS123", Value: 100}},
	}
	
	// 空私钥签名不应 panic
	SignTx(tx, nil)
	
	// 签名应为空
	if tx.Sig != nil && len(tx.Sig) > 0 {
		t.Error("Signature should be empty when privKey is nil")
	}
}

// TestTx_VerifySignatures 测试交易签名验证
func TestTx_VerifySignatures(t *testing.T) {
	priv, _ := generateTestKey(t)
	_, toAddr := generateTestKey(t)
	
	// 创建并签名交易
	tx := &Tx{
		Inputs: []TxInput{
			{
				Txid:   "test_txid_12345678901234567890123456",
				Idx:    0,
				PubKey: crypto.FromECDSAPub(&priv.PublicKey),
			},
		},
		Outs: []TxOutput{
			{To: toAddr, Value: 100},
		},
	}
	
	SignTx(tx, priv)
	
	// 验证签名
	if !tx.VerifySignatures() {
		t.Error("Signature verification should pass")
	}
}

// TestTx_VerifySignatures_InvalidSignature 测试无效签名验证
func TestTx_VerifySignatures_InvalidSignature(t *testing.T) {
	priv, addr := generateTestKey(t)
	
	// 创建交易
	tx := &Tx{
		Inputs: []TxInput{
			{
				Txid:   "test_txid",
				Idx:    0,
				PubKey: crypto.FromECDSAPub(&priv.PublicKey),
			},
		},
		Outs: []TxOutput{{To: addr, Value: 100}},
	}
	
	// 签名
	SignTx(tx, priv)
	
	// 篡改签名
	tx.Sig[0] ^= 0xFF
	
	// 验证应失败
	if tx.VerifySignatures() {
		t.Error("Signature verification should fail for tampered signature")
	}
}

// TestTx_VerifySignatures_EmptySignature 测试空签名验证
func TestTx_VerifySignatures_EmptySignature(t *testing.T) {
	tx := &Tx{
		Inputs: []TxInput{
			{
				Txid:      "test_txid",
				Idx:       0,
				Signature: []byte{},
				PubKey:    []byte{1, 2, 3},
			},
		},
		Outs: []TxOutput{{To: "AS123", Value: 100}},
	}
	
	if tx.VerifySignatures() {
		t.Error("Signature verification should fail for empty signature")
	}
}

// TestTx_VerifySignatures_EmptyPubKey 测试空公钥验证
func TestTx_VerifySignatures_EmptyPubKey(t *testing.T) {
	tx := &Tx{
		Inputs: []TxInput{
			{
				Txid:      "test_txid",
				Idx:       0,
				Signature: []byte{1, 2, 3},
				PubKey:    []byte{},
			},
		},
		Outs: []TxOutput{{To: "AS123", Value: 100}},
	}
	
	if tx.VerifySignatures() {
		t.Error("Signature verification should fail for empty public key")
	}
}

// TestTx_HashForInput 测试交易输入哈希计算
func TestTx_HashForInput(t *testing.T) {
	priv, fromAddr := generateTestKey(t)
	_, toAddr := generateTestKey(t)
	
	tx := &Tx{
		Inputs: []TxInput{
			{
				Txid:      "test_txid",
				Idx:       0,
				PubKey:    crypto.FromECDSAPub(&priv.PublicKey),
				Signature: []byte{1, 2, 3},
			},
		},
		Outs: []TxOutput{
			{To: toAddr, Value: 100},
			{To: fromAddr, Value: 50},
		},
	}
	
	// 计算哈希
	hash1 := tx.HashForInput(0)
	if len(hash1) == 0 {
		t.Error("Hash should not be empty")
	}
	
	// 再次计算应得到相同结果
	hash2 := tx.HashForInput(0)
	if !bytes.Equal(hash1, hash2) {
		t.Error("Hash should be deterministic")
	}
	
	// 原始交易签名不应被修改
	if len(tx.Inputs[0].Signature) == 0 {
		t.Error("Original signature should not be modified")
	}
}

// TestVerifyTx 测试交易验证
func TestVerifyTx(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	mempool := NewMempool()
	
	priv, fromAddr := generateTestKey(t)
	_, toAddr := generateTestKey(t)
	
	// 先在 UTXO 中添加输入
	utxo.ApplyTx(&Tx{
		Txid: "input_txid_123456789012345678901234",
		Outs: []TxOutput{{To: fromAddr, Value: 200}},
	})
	
	// 创建交易
	tx := &Tx{
		Txid: "test_txid_12345678901234567890123456",
		Inputs: []TxInput{
			{
				Txid:   "input_txid_123456789012345678901234",
				Idx:    0,
				PubKey: crypto.FromECDSAPub(&priv.PublicKey),
			},
		},
		Outs: []TxOutput{
			{To: toAddr, Value: 100},
			{To: fromAddr, Value: 100},
		},
	}
	
	SignTx(tx, priv)
	
	// 验证交易
	if !VerifyTx(tx, utxo, mempool) {
		t.Error("Transaction verification should pass")
	}
}

// TestVerifyTx_InvalidInput 测试无效输入验证
func TestVerifyTx_InvalidInput(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	mempool := NewMempool()
	
	priv, _ := generateTestKey(t)
	
	// 创建交易，输入不存在于 UTXO
	tx := &Tx{
		Txid: "test_txid",
		Inputs: []TxInput{
			{
				Txid:   "non_existent_txid",
				Idx:    0,
				PubKey: crypto.FromECDSAPub(&priv.PublicKey),
			},
		},
		Outs: []TxOutput{{To: "AS123", Value: 100}},
	}
	
	SignTx(tx, priv)
	
	// 验证应失败
	if VerifyTx(tx, utxo, mempool) {
		t.Error("Transaction verification should fail for invalid input")
	}
}

// TestVerifyTx_DoubleSpendInMempool 测试双花检测
func TestVerifyTx_DoubleSpendInMempool(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	mempool := NewMempool()
	
	priv, fromAddr := generateTestKey(t)
	_, toAddr1 := generateTestKey(t)
	_, toAddr2 := generateTestKey(t)
	
	// 添加 UTXO
	utxo.ApplyTx(&Tx{
		Txid: "input_txid_123456789012345678901234",
		Outs: []TxOutput{{To: fromAddr, Value: 200}},
	})
	
	// 创建第一笔交易
	tx1 := &Tx{
		Txid: "tx1_12345678901234567890123456789",
		Inputs: []TxInput{
			{
				Txid:   "input_txid_123456789012345678901234",
				Idx:    0,
				PubKey: crypto.FromECDSAPub(&priv.PublicKey),
			},
		},
		Outs: []TxOutput{{To: toAddr1, Value: 100}},
	}
	SignTx(tx1, priv)
	
	// 添加到交易池
	mempool.Add(tx1, func(t *Tx) bool { return true })
	
	// 创建双花交易
	tx2 := &Tx{
		Txid: "tx2_12345678901234567890123456789",
		Inputs: []TxInput{
			{
				Txid:   "input_txid_123456789012345678901234",
				Idx:    0,
				PubKey: crypto.FromECDSAPub(&priv.PublicKey),
			},
		},
		Outs: []TxOutput{{To: toAddr2, Value: 100}},
	}
	SignTx(tx2, priv)
	
	// 验证双花交易应失败
	if VerifyTx(tx2, utxo, mempool) {
		t.Error("Transaction verification should fail for double spend")
	}
}

// TestComputeTxID 测试交易 ID 计算
func TestComputeTxID(t *testing.T) {
	priv, fromAddr := generateTestKey(t)
	_, toAddr := generateTestKey(t)
	
	tx := &Tx{
		Inputs: []TxInput{
			{
				Txid:   "input_txid_123456789012345678901234",
				Idx:    0,
				PubKey: crypto.FromECDSAPub(&priv.PublicKey),
			},
		},
		Outs: []TxOutput{
			{To: toAddr, Value: 100},
			{To: fromAddr, Value: 50},
		},
	}
	
	// 计算交易 ID
	ComputeTxID(tx)
	
	if tx.Txid == "" {
		t.Error("Txid should not be empty")
	}
	
	// 保存原始 ID
	originalTxid := tx.Txid
	
	// 再次计算应得到相同结果
	ComputeTxID(tx)
	if tx.Txid != originalTxid {
		t.Error("Txid should be deterministic")
	}
}

// TestComputeTxID_Coinbase 测试 Coinbase 交易 ID 计算
func TestComputeTxID_Coinbase(t *testing.T) {
	tx := &Tx{
		Inputs: []TxInput{}, // Coinbase 无输入
		Outs:   []TxOutput{{To: "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF", Value: 128}},
	}
	
	// Coinbase 交易 ID 计算不应 panic
	ComputeTxID(tx)
	
	if tx.Txid == "" {
		t.Error("Coinbase txid should not be empty")
	}
}

// TestIsCoinbase 测试 Coinbase 交易识别
func TestIsCoinbase(t *testing.T) {
	// 无输入的交易 (创世块 coinbase)
	genesisCoinbase := &Tx{
		Inputs: []TxInput{},
		Outs:   []TxOutput{{To: "AS123", Value: 128}},
	}
	if !isCoinbase(genesisCoinbase) {
		t.Error("Genesis coinbase should be recognized")
	}
	
	// 标准 coinbase
	standardCoinbase := &Tx{
		Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1, Signature: []byte{}}},
		Outs:   []TxOutput{{To: "AS123", Value: 128}},
	}
	if !isCoinbase(standardCoinbase) {
		t.Error("Standard coinbase should be recognized")
	}
	
	// 普通交易
	normalTx := &Tx{
		Inputs: []TxInput{{Txid: "some_txid", Idx: 0}},
		Outs:   []TxOutput{{To: "AS123", Value: 100}},
	}
	if isCoinbase(normalTx) {
		t.Error("Normal transaction should not be recognized as coinbase")
	}
}
