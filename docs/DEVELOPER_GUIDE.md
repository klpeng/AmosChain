# AmosChain 开发者指南

本文档面向希望在 AmosChain 上进行开发或贡献的开发者。

---

## 1. 开发环境搭建

### 1.1 安装 Go

```bash
# Windows
# 下载并运行安装程序：https://go.dev/dl/

# Linux
wget https://go.dev/dl/go1.24.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.24.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# macOS
brew install go@1.24
```

验证安装:
```bash
go version
# 输出：go version go1.24.0 ...
```

### 1.2 克隆项目

```bash
# 如果项目已存在
cd C:\amoschain

# 或者从 Git 仓库克隆 (假设)
git clone https://github.com/your-org/amoschain.git
cd amoschain
```

### 1.3 安装依赖

```bash
go mod download
```

### 1.4 编译

```bash
# 开发版本 (带 race detector)
go build -race -o amoschain_debug.exe

# 生产版本
go build -o amoschain.exe

# 优化版本
go build -ldflags="-s -w" -o amoschain.exe
```

### 1.5 运行测试

```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./chain
go test ./miner

# 带覆盖率
go test -cover ./...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

---

## 2. 代码结构

```
C:\amoschain/
├── main.go              # 程序入口，CLI 命令处理
├── types.go             # 核心数据结构定义
├── chain.go             # 区块链存储与操作
├── consensus.go         # 共识验证逻辑
├── miner.go             # 挖矿引擎
├── p2p.go               # P2P 网络层
├── utxo.go              # UTXO 集合管理
├── tx.go                # 交易处理
├── keystore.go          # 密钥加密存储
├── mempool.go           # 交易池
├── webui.go             # Web UI 和 HTTP API
├── logger.go            # 日志系统
├── go.mod               # Go 模块定义
├── go.sum               # 依赖校验
├── docs/                # 文档目录
│   ├── ARCHITECTURE.md
│   ├── DEPLOYMENT.md
│   └── API_REFERENCE.md
├── keystore/            # 密钥存储 (运行时生成)
└── datamoschain.db      # 区块链数据库 (运行时生成)
```

---

## 3. 核心模块详解

### 3.1 区块链存储 (chain.go)

**关键函数**:

```go
// 打开区块链存储
func OpenChainStore(db *bbolt.DB) *ChainStore

// 初始化创世块
func (c *ChainStore) InitGenesis() error

// 原子添加区块
func (c *ChainStore) AddBlockAtomic(block *Block) error

// 获取当前高度
func (c *ChainStore) GetHeight() (int, error)

// 按高度获取区块
func (c *ChainStore) GetBlockByHeight(height int) (*Block, error)

// 按哈希获取区块
func (c *ChainStore) GetBlockByHash(hash string) (*Block, error)

// 导出所有区块
func (c *ChainStore) ExportAll() ([]*Block, error)

// 导入区块
func (c *ChainStore) ImportFrom(blocks []*Block) error
```

**使用示例**:

```go
// 获取最新区块高度
height, err := chain.GetHeight()
if err != nil {
    log.Fatal(err)
}

// 获取指定区块
block, err := chain.GetBlockByHeight(100)
if err != nil {
    log.Fatal(err)
}

// 验证区块连续性
if block.Index != height+1 {
    return fmt.Errorf("invalid block index")
}
```

---

### 3.2 UTXO 管理 (utxo.go)

**关键函数**:

```go
// 打开 UTXO 存储
func OpenUTXO(db *bbolt.DB) *UTXOSet

// 应用交易到 UTXO 集
func (u *UTXOSet) ApplyTx(tx *Tx)

// 获取特定输出
func (u *UTXOSet) GetOutput(txid string, idx int) (*TxOutput, bool)

// 获取地址余额
func (u *UTXOSet) GetBalance(addr string) uint64

// 克隆 UTXO 集 (用于验证)
func (u *UTXOSet) Clone() *UTXOSet

// 从区块链重建 UTXO
func RebuildUTXOFromChain(db *bbolt.DB, chain *ChainStore, utxo *UTXOSet) error
```

**使用示例**:

```go
// 查询余额
balance := utxo.GetBalance("AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF")
fmt.Println("Balance:", balance)

// 验证交易输入
for _, input := range tx.Inputs {
    output, exists := utxo.GetOutput(input.Txid, input.Idx)
    if !exists {
        return fmt.Errorf("input not found")
    }
}
```

---

### 3.3 交易处理 (tx.go)

**关键函数**:

```go
// 签名交易
func SignTx(tx *Tx, priv *ecdsa.PrivateKey)

// 验证交易签名
func (tx *Tx) VerifySignatures() bool

// 验证交易有效性
func VerifyTx(tx *Tx, utxo *UTXOSet, mempool *Mempool) bool

// 计算交易 ID
func ComputeTxID(tx *Tx)

// 构造输入签名哈希
func (tx *Tx) HashForInput(idx int) []byte
```

**创建交易示例**:

```go
// 加载私钥
priv, err := LoadPrivKeyFromFile("keystore/UTC--...", "password")
if err != nil {
    log.Fatal(err)
}

// 创建交易
tx := &Tx{
    Inputs: []TxInput{
        {
            Txid:   "ASprev123...",
            Idx:    0,
            PubKey: crypto.FromECDSAPub(&priv.PublicKey),
        },
    },
    Outs: []TxOutput{
        {To: "ASrecipient...", Value: 100},
        {To: "AS4b3E40b4...", Value: 50}, // 找零
    },
    Fee: 0,
}

// 签名
SignTx(tx, priv)

// 验证
if !VerifyTx(tx, utxo, mempool) {
    log.Fatal("invalid transaction")
}

// 添加到交易池
mempool.Add(tx, func(t *Tx) bool { return VerifyTx(t, utxo, mempool) })
```

---

### 3.4 挖矿引擎 (miner.go)

**关键函数**:

```go
// 创建矿工
func NewMiner(chain *ChainStore, utxo *UTXOSet, mempool *Mempool, 
              workers, baseDiff int, config ...map[string]int) *Miner

// 启动挖矿
func (m *Miner) Start(rewardAddr string)

// 停止挖矿
func (m *Miner) Stop()

// 计算奖励
func (m *Miner) calcReward(height int) uint64

// 计算难度
func (m *Miner) calcDifficultyBig(height int) *big.Int

// 获取区块模板
func (m *Miner) getBlockTemplate(rewardAddr string) *Block

// 验证区块
func (m *Miner) verifyBlock(block *Block) error
```

**挖矿配置示例**:

```go
// 自定义挖矿参数
config := map[string]int{
    "timestampWindow":  120,
    "targetBlockTime":  120,
    "diffAdjustBlocks": 32,
    "maxDiffAdjust":    3,
}

miner := NewMiner(chain, utxo, mempool, 8, 1280000, config)

// 启动挖矿
rewardAddr := "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF"
miner.Start(rewardAddr)

// 停止挖矿
miner.Stop()
```

---

### 3.5 P2P 网络 (p2p.go)

**关键函数**:

```go
// 获取全局 PeerManager
func GetPeerManager() *PeerManager

// 创建 PeerManager
func NewPeerManager() *PeerManager

// 添加节点
func (pm *PeerManager) AddPeer(addr string)

// 移除节点
func (pm *PeerManager) RemovePeer(addr string)

// 列出节点
func (pm *PeerManager) ListPeers() []string

// 启动 P2P 监听
func startP2P(listen string, pm *PeerManager, onMsg func(string, Message)) error

// 广播消息
func broadcastToPeers(pm *PeerManager, msg Message)

// 连接节点
func connectPeerLoop(addr string, pm *PeerManager)
```

**发送消息示例**:

```go
// 创建消息
msg := Message{
    Type: "tx",
    ID:   sha256Hex([]byte(tx.Txid)),
    Data: mustMarshal(tx),
}

// 广播到所有节点
broadcastToPeers(pm, msg)
```

---

### 3.6 密钥管理 (keystore.go)

**关键函数**:

```go
// 生成并存储密钥
func GenAndStoreKey(pass string) (string, *ecdsa.PrivateKey, error)

// 导入原始私钥
func ImportRawKey(rawFile, pass string) (string, error)

// 加载私钥
func LoadPrivKeyFromFile(file, pass string) (*ecdsa.PrivateKey, error)

// 列出密钥
func ListKeys() ([]string, error)

// 导出私钥
func ExportKey(fname, pass string) (string, error)

// 删除密钥
func DeleteKey(fname string) error

// 修改密码
func ChangePassword(fname, oldPass, newPass string) error
```

**密钥操作示例**:

```go
// 生成新密钥
pass := "YourStrongP@ssw0rd!"
filename, priv, err := GenAndStoreKey(pass)
if err != nil {
    log.Fatal(err)
}

// 获取地址
addr := ASAddress(priv.PublicKey)
fmt.Println("Address:", addr)

// 加载私钥
priv, err := LoadPrivKeyFromFile(filename, pass)
if err != nil {
    log.Fatal(err)
}
```

---

## 4. 扩展开发

### 4.1 添加新的 CLI 命令

在 `main.go` 的 `switch` 语句中添加:

```go
case "mycommand":
    if len(parts) < 2 {
        fmt.Println("usage: mycommand <arg1> <arg2>")
        continue
    }
    arg1 := parts[1]
    arg2 := parts[2]
    
    // 实现你的逻辑
    result := doSomething(arg1, arg2)
    fmt.Println("result:", result)
```

同时更新 `help` 命令的输出:

```go
fmt.Println("\n=== Custom Commands ===")
fmt.Println("mycommand <arg1> <arg2>   - Do something cool")
```

---

### 4.2 添加新的 API 端点

在 `webui.go` 中添加路由:

```go
// 注册路由
router.HandleFunc("/api/mystats", apiAuthMiddleware(ui.handleMyStats))

// 实现处理函数
func (ui *WebUI) handleMyStats(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "only GET", http.StatusMethodNotAllowed)
        return
    }
    
    // 获取数据
    height, _ := ui.Chain.GetHeight()
    peers := ui.PM.ListPeers()
    mempoolSize := len(ui.Mempool.Snapshot())
    
    // 返回 JSON
    response := map[string]interface{}{
        "height":      height,
        "peers":       len(peers),
        "mempoolSize": mempoolSize,
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}
```

---

### 4.3 添加新的 P2P 消息类型

在 `p2p.go` 的 `processP2PMsg` 函数中添加:

```go
switch msg.Type {
    // ... 现有类型 ...
    
    case "mymessage":
        var data MyDataType
        if err := json.Unmarshal(msg.Data, &data); err != nil {
            LogError("invalid mymessage payload from", peer, ":", err)
            return
        }
        go handleMyMessage(peer, data)
```

实现处理函数:

```go
func handleMyMessage(peer string, data MyDataType) {
    // 处理逻辑
    LogInfo("Received mymessage from", peer)
}
```

---

### 4.4 实现交易费机制

当前 `Tx.Fee` 字段存在但未使用。可以实现如下:

```go
// 在矿工计算奖励时包含手续费
func (m *Miner) getBlockTemplate(rewardAddr string) *Block {
    // ... 现有代码 ...
    
    // 计算总手续费
    totalFees := uint64(0)
    for _, tx := range validTxs {
        totalFees += tx.Fee
    }
    
    // Coinbase 奖励 = 区块奖励 + 手续费
    coinbase := &Tx{
        Inputs: []TxInput{{Txid: "00000000000000000000000000000000", Idx: -1}},
        Outs:   []TxOutput{{To: rewardAddr, Value: reward + totalFees}},
        Fee:    0,
    }
    
    // ... 剩余代码 ...
}
```

---

## 5. 调试技巧

### 5.1 启用详细日志

修改 `logger.go`:

```go
func initLoggers() {
    // 添加调试日志
    DebugLogger = log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile)
}

func LogDebug(format string, v ...interface{}) {
    if os.Getenv("DEBUG") != "" {
        if len(v) == 0 {
            DebugLogger.Println(format)
        } else {
            DebugLogger.Printf(format, v...)
        }
    }
}
```

使用:
```bash
set DEBUG=1
amoschain.exe
```

---

### 5.2 使用 Race Detector

```bash
# 编译带 race detector 的版本
go build -race -o amoschain_debug.exe

# 运行
amoschain_debug.exe
```

---

### 5.3 性能分析

```bash
# CPU 分析
go tool pprof http://localhost:6060/debug/pprof/profile

# 内存分析
go tool pprof http://localhost:6060/debug/pprof/heap

# 需要导入 _ "net/http/pprof" 并启动分析服务器
```

添加分析服务器:

```go
import _ "net/http/pprof"

func main() {
    // 启动分析服务器
    go func() {
        http.ListenAndServe("localhost:6060", nil)
    }()
    
    // ... 其余代码 ...
}
```

---

## 6. 代码规范

### 6.1 Go 代码风格

遵循 [Effective Go](https://golang.org/doc/effective_go):

```go
// ✅ 好的命名
var blockHeight int
func calculateDifficulty() *big.Int

// ❌ 避免的命名
var bh int
func calc() *big.Int
```

### 6.2 错误处理

```go
// ✅ 正确处理错误
result, err := doSomething()
if err != nil {
    return fmt.Errorf("doSomething failed: %w", err)
}

// ❌ 忽略错误
result, _ := doSomething()
```

### 6.3 并发安全

```go
// ✅ 使用锁保护共享状态
type SafeCounter struct {
    mu    sync.Mutex
    value int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

// ❌ 数据竞争
type UnsafeCounter struct {
    value int
}

func (c *UnsafeCounter) Increment() {
    c.value++  // 多个 goroutine 同时访问会竞争
}
```

---

## 7. 测试指南

### 7.1 单元测试示例

创建 `chain_test.go`:

```go
package main

import (
    "os"
    "testing"
    "go.etcd.io/bbolt"
)

func TestChainStore_InitGenesis(t *testing.T) {
    // 创建临时数据库
    db, err := bbolt.Open("test.db", 0600, &bbolt.Options{Timeout: 1 * time.Second})
    if err != nil {
        t.Fatal(err)
    }
    defer os.Remove("test.db")
    defer db.Close()
    
    // 初始化
    chain := OpenChainStore(db)
    err = chain.InitGenesis()
    if err != nil {
        t.Fatal(err)
    }
    
    // 验证高度
    height, err := chain.GetHeight()
    if err != nil {
        t.Fatal(err)
    }
    if height != 1 {
        t.Errorf("expected height 1, got %d", height)
    }
}

func TestChainStore_AddBlockAtomic(t *testing.T) {
    // 测试用例
}
```

运行测试:
```bash
go test -v ./chain_test.go
```

---

### 7.2 集成测试

创建 `integration_test.go`:

```go
package main

import (
    "testing"
    "time"
)

func TestFullMiningCycle(t *testing.T) {
    // 1. 初始化数据库
    // 2. 创建创世块
    // 3. 启动矿工
    // 4. 等待区块产生
    // 5. 验证区块
    
    miner.Start(rewardAddr)
    defer miner.Stop()
    
    time.Sleep(30 * time.Second)
    
    height, _ := chain.GetHeight()
    if height < 2 {
        t.Errorf("expected at least 2 blocks, got %d", height)
    }
}
```

---

## 8. 贡献指南

### 8.1 提交 PR

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

### 8.2 代码审查要点

- [ ] 代码遵循 Go 风格指南
- [ ] 添加了必要的单元测试
- [ ] 错误处理完整
- [ ] 并发安全
- [ ] 文档已更新
- [ ] 无敏感信息泄露

---

## 9. 常见问题 (FAQ)

### Q: 如何重置区块链？

```bash
# 删除数据库文件
rm datamoschain.db

# 重启节点，会自动创建创世块
amoschain.exe
```

### Q: 如何导出私钥？

```bash
# 在 CLI 中
> exportkey UTC--2026-03-08T12-00-00--xxxx.json
pass: YourPassword
private key: abc123...
```

### Q: 挖矿哈希率太低？

- 增加 worker 数量：`-workers 16`
- 降低难度 (测试网): 修改 `DEFAULT_DIFF`
- 检查 CPU 使用率：任务管理器查看

### Q: 如何连接其他节点？

```bash
# CLI 命令
> connect 192.168.1.100:10000

# 或启动时指定种子节点
amoschain.exe -seeds "192.168.1.100:10000,192.168.1.101:10000"
```

---

## 10. 相关资源

- [Go 官方文档](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go)
- [bbolt 文档](https://github.com/etcd-io/bbolt)
- [go-ethereum/crypto](https://github.com/ethereum/go-ethereum/tree/master/crypto)

---

*文档版本：1.0*
*最后更新：2026-03-08*
