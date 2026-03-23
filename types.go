package main

import (
	"encoding/hex"
	"net"
	"sync"
	"time"
	"math/big"
	//"strings"

	"go.etcd.io/bbolt"
)

// Block represents a block in the blockchain
type Block struct {
	Index      int    `json:"index"`
	Timestamp  int64  `json:"timestamp"`
	PrevHash   string `json:"prev_hash"` // hex encoded
	Txs        []*Tx  `json:"txs"`
	Nonce      uint64 `json:"nonce"`
	Difficulty *big.Int `json:"difficulty"`
	MerkleRoot string `json:"merkle_root"`    // hex encoded
	Hash       string `json:"hash,omitempty"` // hex encoded
}

// HashToHex converts bytes to hex string
//func HashToHex(hash []byte) string {
//	return "AS" + hex.EncodeToString(hash)
//}

// HexToHash converts hex string to bytes
//func HexToHash(hashStr string) ([]byte, error) {
//	if strings.HasPrefix(hashStr, "AS") {
//		return hex.DecodeString(hashStr[2:])
//	}
//	return hex.DecodeString(hashStr)
//}

func HashToHex(hash []byte) string {
	return hex.EncodeToString(hash)
}

func HexToHash(hashStr string) ([]byte, error) {
	return hex.DecodeString(hashStr)
}


// ChainStore manages the blockchain storage
type ChainStore struct {
	db *bbolt.DB
}

// UTXOSet manages unspent transaction outputs
type UTXOSet struct {
	db    *bbolt.DB
	mu    sync.RWMutex
	utxos map[string][]*TxOutput // txid -> outputs
}

// Mempool stores pending transactions
type Mempool struct {
	mtx     sync.RWMutex
	txs     map[string]*Tx
	stop    chan struct{}
	stopped bool
}

// PeerManager manages peer connections
type PeerManager struct {
	peers      map[string]time.Time
	mtx        sync.RWMutex
	msgCache   map[string]int64
	cacheMtx   sync.RWMutex
	connPool   map[string]net.Conn  // 持久连接池
	connMtx    sync.Mutex           // 连接池专用锁
	heartbeats map[string]time.Time // 心跳记录
}

// Miner handles block mining
type Miner struct {
	chain        *ChainStore
	utxo         *UTXOSet
	mempool      *Mempool
	workers      int
	baseDiff     int
	running      bool
	mu           sync.Mutex
	wg           sync.WaitGroup
	stopChan     chan struct{}
	totalIssued  uint64
	candidateCh  chan *Block   // Channel for worker candidates
	workerDoneCh chan struct{} // Channel for worker completion
	logCh        chan string

	// 新增配置参数
	timestampWindow   int
	targetBlockTime   int
	diffAdjustBlocks  int
	maxDiffAdjust     int
	lastHeightWritten uint64 // 原子记录最后写入的区块高度
	lastDiffBig 	  *big.Int // 保存上一次难度
}

// Tx represents a transaction
type Tx struct {
	Txid   string     `json:"txid"`
	Inputs []TxInput  `json:"inputs"`
	Outs   []TxOutput `json:"outs"`
	Fee    uint64     `json:"fee"`
	Sig    []byte     `json:"sig,omitempty"`
}

// TxInput represents a transaction input
type TxInput struct {
	Txid      string `json:"txid"`
	Idx       int    `json:"idx"`
	Signature []byte `json:"signature"`
	PubKey    []byte `json:"pukey"`
}

// TxOutput represents a transaction output
type TxOutput struct {
	Value uint64 `json:"value"`
	To    string `json:"to"`
}
