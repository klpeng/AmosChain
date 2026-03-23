package main

import (
	"math/big"
	"os"
	"testing"
	"time"

	"go.etcd.io/bbolt"
)

// setupTestDB 创建临时测试数据库
func setupTestDB(t *testing.T) (*bbolt.DB, func()) {
	t.Helper()
	
	dbPath := "test_" + time.Now().Format("20060102150405") + ".db"
	
	db, err := bbolt.Open(dbPath, 0600, &bbolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}
	
	cleanup := func() {
		db.Close()
		os.Remove(dbPath)
	}
	
	return db, cleanup
}

// TestChainStore_InitGenesis 测试创世块初始化
func TestChainStore_InitGenesis(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	
	// 初始化创世块
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 验证高度
	height, err := chain.GetHeight()
	if err != nil {
		t.Fatalf("GetHeight failed: %v", err)
	}
	if height != 1 {
		t.Errorf("Expected height 1, got %d", height)
	}
	
	// 验证创世块
	block, err := chain.GetBlockByHeight(1)
	if err != nil {
		t.Fatalf("GetBlockByHeight failed: %v", err)
	}
	if block == nil {
		t.Fatal("Genesis block is nil")
	}
	if block.Index != 1 {
		t.Errorf("Expected genesis block index 1, got %d", block.Index)
	}
	if len(block.Txs) != 1 {
		t.Errorf("Expected 1 transaction in genesis block, got %d", len(block.Txs))
	}
	
	// 验证 coinbase 交易
	coinbase := block.Txs[0]
	if len(coinbase.Inputs) != 0 {
		t.Errorf("Coinbase should have no inputs")
	}
	if len(coinbase.Outs) != 1 {
		t.Errorf("Coinbase should have 1 output, got %d", len(coinbase.Outs))
	}
	if coinbase.Outs[0].Value != INITIAL_REWARD {
		t.Errorf("Expected coinbase reward %d, got %d", INITIAL_REWARD, coinbase.Outs[0].Value)
	}
}

// TestChainStore_GetHeight 测试获取区块高度
func TestChainStore_GetHeight(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	
	// 空链高度应为 0
	height, err := chain.GetHeight()
	if err != nil {
		t.Fatalf("GetHeight failed: %v", err)
	}
	if height != 0 {
		t.Errorf("Expected empty chain height 0, got %d", height)
	}
	
	// 初始化创世块后高度应为 1
	err = chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	height, err = chain.GetHeight()
	if err != nil {
		t.Fatalf("GetHeight failed: %v", err)
	}
	if height != 1 {
		t.Errorf("Expected height 1 after genesis, got %d", height)
	}
}

// TestChainStore_GetBlockByHeight 测试按高度获取区块
func TestChainStore_GetBlockByHeight(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 获取存在的区块
	block, err := chain.GetBlockByHeight(1)
	if err != nil {
		t.Fatalf("GetBlockByHeight failed: %v", err)
	}
	if block == nil {
		t.Fatal("Block should not be nil")
	}
	if block.Index != 1 {
		t.Errorf("Expected block index 1, got %d", block.Index)
	}
	
	// 获取不存在的区块
	block, err = chain.GetBlockByHeight(999)
	if err != nil {
		t.Fatalf("GetBlockByHeight should not return error for non-existent block: %v", err)
	}
	if block != nil {
		t.Error("Expected nil for non-existent block")
	}
}

// TestChainStore_GetBlockByHash 测试按哈希获取区块
func TestChainStore_GetBlockByHash(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 获取创世块哈希
	genesis, err := chain.GetBlockByHeight(1)
	if err != nil {
		t.Fatalf("GetBlockByHeight failed: %v", err)
	}
	
	// 按哈希获取
	block, err := chain.GetBlockByHash(genesis.Hash)
	if err != nil {
		t.Fatalf("GetBlockByHash failed: %v", err)
	}
	if block == nil {
		t.Fatal("Block should not be nil")
	}
	if block.Hash != genesis.Hash {
		t.Errorf("Block hash mismatch")
	}
	
	// 获取不存在的哈希
	block, err = chain.GetBlockByHash("invalid_hash")
	if err != nil {
		t.Fatalf("GetBlockByHash should not return error for non-existent hash: %v", err)
	}
	if block != nil {
		t.Error("Expected nil for non-existent hash")
	}
}

// TestChainStore_GetHash 测试获取区块哈希
func TestChainStore_GetHash(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 获取创世块哈希
	hash := chain.GetHash(1)
	if hash == "" {
		t.Error("Expected non-empty hash")
	}
	
	// 获取不存在的高度
	hash = chain.GetHash(999)
	if hash != "" {
		t.Errorf("Expected empty hash for non-existent block, got %s", hash)
	}
}

// TestChainStore_ExportAll 测试导出所有区块
func TestChainStore_ExportAll(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	
	// 空链应返回空数组
	blocks, err := chain.ExportAll()
	if err != nil {
		t.Fatalf("ExportAll failed: %v", err)
	}
	if len(blocks) != 0 {
		t.Errorf("Expected 0 blocks for empty chain, got %d", len(blocks))
	}
	
	// 初始化创世块
	err = chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	blocks, err = chain.ExportAll()
	if err != nil {
		t.Fatalf("ExportAll failed: %v", err)
	}
	if len(blocks) != 1 {
		t.Errorf("Expected 1 block, got %d", len(blocks))
	}
	if blocks[0].Index != 1 {
		t.Errorf("Expected block index 1, got %d", blocks[0].Index)
	}
}

// TestChainStore_GetTotalIssued 测试获取总发行量
func TestChainStore_GetTotalIssued(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	
	// 空链总发行量应为 0
	total := chain.GetTotalIssued()
	if total != 0 {
		t.Errorf("Expected total issued 0 for empty chain, got %d", total)
	}
	
	// 初始化创世块后
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	total = chain.GetTotalIssued()
	if total != INITIAL_REWARD {
		t.Errorf("Expected total issued %d after genesis, got %d", INITIAL_REWARD, total)
	}
}

// TestChainStore_AddBlockAtomic 测试原子添加区块
func TestChainStore_AddBlockAtomic(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	_ = OpenUTXO(db)
	
	// 初始化创世块
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 创建测试区块
	block := &Block{
		Index:     2,
		Timestamp: nowUnix(),
		PrevHash:  chain.GetHash(1),
		Txs: []*Tx{
			{
				Txid:   "00000000000000000000000000000000",
				Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1, Signature: []byte{}}},
				Outs:   []TxOutput{{To: "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF", Value: INITIAL_REWARD}},
				Fee:    0,
			},
		},
		Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
	}
	block.Hash = block.ComputeBlockHash()
	
	// 添加区块
	err = chain.AddBlockAtomic(block)
	if err != nil {
		t.Fatalf("AddBlockAtomic failed: %v", err)
	}
	
	// 验证高度
	height, err := chain.GetHeight()
	if err != nil {
		t.Fatalf("GetHeight failed: %v", err)
	}
	if height != 2 {
		t.Errorf("Expected height 2, got %d", height)
	}
	
	// 验证区块已存储
	storedBlock, err := chain.GetBlockByHeight(2)
	if err != nil {
		t.Fatalf("GetBlockByHeight failed: %v", err)
	}
	if storedBlock == nil {
		t.Fatal("Stored block should not be nil")
	}
	if storedBlock.Hash != block.Hash {
		t.Errorf("Stored block hash mismatch")
	}
}

// TestChainStore_AddBlockAtomic_InvalidIndex 测试添加索引不连续的区块
func TestChainStore_AddBlockAtomic_InvalidIndex(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 创建索引不连续的区块
	block := &Block{
		Index:     5, // 应该是 2
		Timestamp: nowUnix(),
		PrevHash:  chain.GetHash(1),
		Txs: []*Tx{
			{
				Txid:   "00000000000000000000000000000000",
				Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1}},
				Outs:   []TxOutput{{To: "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF", Value: INITIAL_REWARD}},
			},
		},
		Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
	}
	block.Hash = block.ComputeBlockHash()
	
	// 应该失败
	err = chain.AddBlockAtomic(block)
	if err == nil {
		t.Error("Expected error for invalid block index")
	}
}

// TestChainStore_ImportFrom 测试导入区块
func TestChainStore_ImportFrom(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	
	chain := OpenChainStore(db)
	err := chain.InitGenesis()
	if err != nil {
		t.Fatalf("InitGenesis failed: %v", err)
	}
	
	// 创建测试区块
	block := &Block{
		Index:     2,
		Timestamp: nowUnix(),
		PrevHash:  chain.GetHash(1),
		Txs: []*Tx{
			{
				Txid:   "00000000000000000000000000000000",
				Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1}},
				Outs:   []TxOutput{{To: "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF", Value: INITIAL_REWARD}},
			},
		},
		Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
	}
	block.Hash = block.ComputeBlockHash()
	
	// 导入区块
	err = chain.ImportFrom([]*Block{block})
	if err != nil {
		t.Fatalf("ImportFrom failed: %v", err)
	}
	
	// 验证
	height, err := chain.GetHeight()
	if err != nil {
		t.Fatalf("GetHeight failed: %v", err)
	}
	if height != 2 {
		t.Errorf("Expected height 2, got %d", height)
	}
}

// TestDecodeKeyToHeight 测试高度 key 解码
func TestDecodeKeyToHeight(t *testing.T) {
	// 测试二进制 key (8 字节大端序)
	binaryKey := encodeHeightKey(1234)
	height, err := decodeKeyToHeight(binaryKey)
	if err != nil {
		t.Fatalf("decodeKeyToHeight failed for binary key: %v", err)
	}
	if height != 1234 {
		t.Errorf("Expected height 1234, got %d", height)
	}
	
	// 测试 ASCII decimal key
	asciiKey := []byte("5678")
	height, err = decodeKeyToHeight(asciiKey)
	if err != nil {
		t.Fatalf("decodeKeyToHeight failed for ASCII key: %v", err)
	}
	if height != 5678 {
		t.Errorf("Expected height 5678, got %d", height)
	}
	
	// 测试空 key
	_, err = decodeKeyToHeight([]byte{})
	if err == nil {
		t.Error("Expected error for empty key")
	}
}
