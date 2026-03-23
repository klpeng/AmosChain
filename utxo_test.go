package main

import (
	"testing"
)

// TestUTXOSet_ApplyTx 测试应用交易到 UTXO 集
func TestUTXOSet_ApplyTx(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	
	// 创建测试交易
	tx := &Tx{
		Txid: "test_txid_12345678901234567890123456",
		Outs: []TxOutput{
			{To: "AS1111111111111111111111111111111111", Value: 100},
			{To: "AS2222222222222222222222222222222222", Value: 50},
		},
	}
	
	// 应用交易
	utxo.ApplyTx(tx)
	
	// 验证输出已添加
	output, exists := utxo.GetOutput(tx.Txid, 0)
	if !exists {
		t.Error("Output 0 should exist")
	}
	if output == nil || output.Value != 100 {
		t.Errorf("Expected output value 100, got %v", output)
	}
	
	output, exists = utxo.GetOutput(tx.Txid, 1)
	if !exists {
		t.Error("Output 1 should exist")
	}
	if output == nil || output.Value != 50 {
		t.Errorf("Expected output value 50, got %v", output)
	}
}

// TestUTXOSet_ApplyTx_Spend 测试花费 UTXO
func TestUTXOSet_ApplyTx_Spend(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	
	// 先添加一个 UTXO
	inputTx := &Tx{
		Txid: "input_txid_123456789012345678901234",
		Outs: []TxOutput{
			{To: "AS1111111111111111111111111111111111", Value: 200},
		},
	}
	utxo.ApplyTx(inputTx)
	
	// 创建花费交易
	spendTx := &Tx{
		Txid: "spend_txid_123456789012345678901234",
		Inputs: []TxInput{
			{
				Txid: inputTx.Txid,
				Idx:  0,
			},
		},
		Outs: []TxOutput{
			{To: "AS2222222222222222222222222222222222", Value: 150},
		},
	}
	utxo.ApplyTx(spendTx)
	
	// 验证原 UTXO 已被删除
	_, exists := utxo.GetOutput(inputTx.Txid, 0)
	if exists {
		t.Error("Spent UTXO should be deleted")
	}
	
	// 验证新 UTXO 已添加
	output, exists := utxo.GetOutput(spendTx.Txid, 0)
	if !exists {
		t.Error("New UTXO should exist")
	}
	if output == nil || output.Value != 150 {
		t.Errorf("Expected output value 150, got %v", output)
	}
}

// TestUTXOSet_ApplyTx_Coinbase 测试 Coinbase 交易不删除输入
func TestUTXOSet_ApplyTx_Coinbase(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	
	// Coinbase 交易
	coinbase := &Tx{
		Txid:   "00000000000000000000000000000000",
		Inputs: []TxInput{},
		Outs:   []TxOutput{{To: "AS1111111111111111111111111111111111", Value: 128}},
	}
	
	utxo.ApplyTx(coinbase)
	
	// 验证输出已添加
	output, exists := utxo.GetOutput(coinbase.Txid, 0)
	if !exists {
		t.Error("Coinbase output should exist")
	}
	if output == nil || output.Value != 128 {
		t.Errorf("Expected coinbase value 128, got %v", output)
	}
}

// TestUTXOSet_GetOutput 测试获取 UTXO 输出
func TestUTXOSet_GetOutput(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	
	// 添加测试交易
	tx := &Tx{
		Txid: "test_txid",
		Outs: []TxOutput{
			{To: "AS111", Value: 100},
			{To: "AS222", Value: 200},
			{To: "AS333", Value: 300},
		},
	}
	utxo.ApplyTx(tx)
	
	// 获取存在的输出
	output, exists := utxo.GetOutput(tx.Txid, 0)
	if !exists {
		t.Error("Output should exist")
	}
	if output.Value != 100 {
		t.Errorf("Expected value 100, got %d", output.Value)
	}
	
	output, exists = utxo.GetOutput(tx.Txid, 1)
	if output.Value != 200 {
		t.Errorf("Expected value 200, got %d", output.Value)
	}
	
	// 获取不存在的索引
	_, exists = utxo.GetOutput(tx.Txid, 99)
	if exists {
		t.Error("Output at index 99 should not exist")
	}
	
	// 获取不存在的交易
	_, exists = utxo.GetOutput("non_existent_txid", 0)
	if exists {
		t.Error("Non-existent txid should not exist")
	}
}

// TestUTXOSet_GetBalance 测试获取地址余额
func TestUTXOSet_GetBalance(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	
	addr := "AS1111111111111111111111111111111111"
	
	// 空 UTXO 集余额应为 0
	balance := utxo.GetBalance(addr)
	if balance != 0 {
		t.Errorf("Expected balance 0, got %d", balance)
	}
	
	// 添加多个输出
	utxo.ApplyTx(&Tx{
		Txid: "tx1",
		Outs: []TxOutput{{To: addr, Value: 100}},
	})
	utxo.ApplyTx(&Tx{
		Txid: "tx2",
		Outs: []TxOutput{{To: addr, Value: 200}},
	})
	utxo.ApplyTx(&Tx{
		Txid: "tx3",
		Outs: []TxOutput{{To: addr, Value: 300}},
	})
	
	// 验证总余额
	balance = utxo.GetBalance(addr)
	if balance != 600 {
		t.Errorf("Expected balance 600, got %d", balance)
	}
	
	// 其他地址余额应为 0
	otherBalance := utxo.GetBalance("AS9999999999999999999999999999999999")
	if otherBalance != 0 {
		t.Errorf("Expected other address balance 0, got %d", otherBalance)
	}
}

// TestUTXOSet_Clone 测试 UTXO 集克隆
func TestUTXOSet_Clone(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	
	// 添加测试数据
	utxo.ApplyTx(&Tx{
		Txid: "tx1",
		Outs: []TxOutput{
			{To: "AS111", Value: 100},
			{To: "AS222", Value: 200},
		},
	})
	
	// 克隆
	clone := utxo.Clone()
	
	// 验证克隆数据一致
	output, exists := clone.GetOutput("tx1", 0)
	if !exists {
		t.Error("Cloned output should exist")
	}
	if output.Value != 100 {
		t.Errorf("Expected cloned value 100, got %d", output.Value)
	}
	
	// 修改克隆不应影响原数据
	clone.ApplyTx(&Tx{
		Txid: "tx2",
		Outs: []TxOutput{{To: "AS333", Value: 300}},
	})
	
	// 原 UTXO 集不应有 tx2
	_, exists = utxo.GetOutput("tx2", 0)
	if exists {
		t.Error("Original UTXO should not have tx2")
	}
}

// TestUTXOSet_PrintUTXO 测试打印 UTXO (不验证输出，只确保不 panic)
func TestUTXOSet_PrintUTXO(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	utxo := OpenUTXO(db)
	
	// 添加测试数据
	utxo.ApplyTx(&Tx{
		Txid: "tx1",
		Outs: []TxOutput{{To: "AS111", Value: 100}},
	})
	
	// 不应 panic
	utxo.PrintUTXO()
}

// TestRebuildUTXOFromChain 测试从区块链重建 UTXO
func TestRebuildUTXOFromChain(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	utxo := OpenUTXO(db)
	
	// 初始化创世块
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 清空 UTXO
	utxo.utxos = make(map[string][]*TxOutput)
	
	// 重建
	err = RebuildUTXOFromChain(db, chain, utxo)
	if err != nil {
		t.Fatalf("RebuildUTXOFromChain failed: %v", err)
	}
	
	// 验证创世块 coinbase 输出已重建
	balance := utxo.GetBalance("AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF")
	if balance != INITIAL_REWARD {
		t.Errorf("Expected balance %d after rebuild, got %d", INITIAL_REWARD, balance)
	}
}

// TestMempool_Add 测试添加交易到交易池
func TestMempool_Add(t *testing.T) {
	mempool := NewMempool()
	
	tx := &Tx{
		Txid: "test_txid_12345678901234567890123456",
		Outs: []TxOutput{{To: "AS111", Value: 100}},
	}
	
	// 添加交易 (验证函数总是返回 true)
	added := mempool.Add(tx, func(t *Tx) bool { return true })
	if !added {
		t.Error("Transaction should be added")
	}
	
	// 验证交易在池中
	snapshot := mempool.Snapshot()
	if len(snapshot) != 1 {
		t.Errorf("Expected 1 transaction in mempool, got %d", len(snapshot))
	}
}

// TestMempool_Add_InvalidTx 测试添加无效交易
func TestMempool_Add_InvalidTx(t *testing.T) {
	mempool := NewMempool()
	
	tx := &Tx{
		Txid: "test_txid",
	}
	
	// 添加交易 (验证函数返回 false)
	added := mempool.Add(tx, func(t *Tx) bool { return false })
	if added {
		t.Error("Invalid transaction should not be added")
	}
	
	// 验证交易不在池中
	snapshot := mempool.Snapshot()
	if len(snapshot) != 0 {
		t.Errorf("Expected 0 transactions in mempool, got %d", len(snapshot))
	}
}

// TestMempool_Remove 测试从交易池移除交易
func TestMempool_Remove(t *testing.T) {
	mempool := NewMempool()
	
	tx := &Tx{
		Txid: "test_txid_12345678901234567890123456",
	}
	
	mempool.Add(tx, func(t *Tx) bool { return true })
	
	// 移除交易
	mempool.Remove(tx.Txid)
	
	// 验证交易已移除
	snapshot := mempool.Snapshot()
	if len(snapshot) != 0 {
		t.Errorf("Expected 0 transactions after removal, got %d", len(snapshot))
	}
}

// TestMempool_Snapshot 测试交易池快照
func TestMempool_Snapshot(t *testing.T) {
	mempool := NewMempool()
	
	// 添加多个交易
	for i := 0; i < 5; i++ {
		tx := &Tx{
			Txid: string(rune('a' + i)) + "test_txid",
		}
		mempool.Add(tx, func(t *Tx) bool { return true })
	}
	
	// 获取快照
	snapshot := mempool.Snapshot()
	if len(snapshot) != 5 {
		t.Errorf("Expected 5 transactions in snapshot, got %d", len(snapshot))
	}
	
	// 修改快照不应影响原交易池
	snapshot = append(snapshot, &Tx{Txid: "extra"})
	
	newSnapshot := mempool.Snapshot()
	if len(newSnapshot) != 5 {
		t.Error("Original mempool should not be affected by snapshot modification")
	}
}

// TestMempool_Clear 测试清空交易池
func TestMempool_Clear(t *testing.T) {
	mempool := NewMempool()
	
	// 添加交易
	for i := 0; i < 10; i++ {
		tx := &Tx{Txid: string(rune('a' + i))}
		mempool.Add(tx, func(t *Tx) bool { return true })
	}
	
	// 清空
	mempool.Clear()
	
	// 验证已清空
	snapshot := mempool.Snapshot()
	if len(snapshot) != 0 {
		t.Errorf("Expected 0 transactions after clear, got %d", len(snapshot))
	}
}

// TestMempool_Stop 测试停止交易池
func TestMempool_Stop(t *testing.T) {
	mempool := NewMempool()
	
	// 停止
	mempool.Stop()
	
	// 再次停止不应 panic
	mempool.Stop()
}

// TestMempool_Concurrent 测试并发安全性
func TestMempool_Concurrent(t *testing.T) {
	mempool := NewMempool()
	
	done := make(chan bool)
	
	// 并发添加
	go func() {
		for i := 0; i < 100; i++ {
			tx := &Tx{Txid: string(rune('a'+(i%26))) + string(rune(i))}
			mempool.Add(tx, func(t *Tx) bool { return true })
		}
		done <- true
	}()
	
	// 并发读取
	go func() {
		for i := 0; i < 100; i++ {
			mempool.Snapshot()
		}
		done <- true
	}()
	
	// 等待完成
	<-done
	<-done
	
	// 不应 panic
}
