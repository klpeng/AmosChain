# AmosChain 架构设计文档

本文档描述 AmosChain 的核心架构设计、数据流和关键算法。

---

## 1. 系统架构

### 1.1 整体架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         AmosChain Node                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                    Application Layer                      │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────────┐   │   │
│  │  │  CLI (main) │  │  Web UI     │  │  P2P Protocol   │   │   │
│  │  │             │  │  (:8080)    │  │  (TCP :10000)   │   │   │
│  │  └──────┬──────┘  └──────┬──────┘  └────────┬────────┘   │   │
│  │         │                │                   │            │   │
│  └─────────┼────────────────┼───────────────────┼────────────┘   │
│            │                │                   │                │
│  ┌─────────▼────────────────▼───────────────────▼────────────┐   │
│  │                      Core Layer                           │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────────┐   │   │
│  │  │   Chain     │  │   Miner     │  │  Peer Manager   │   │   │
│  │  │   Store     │  │   Engine    │  │                 │   │   │
│  │  └──────┬──────┘  └──────┬──────┘  └────────┬────────┘   │   │
│  │         │                │                   │            │   │
│  │  ┌──────▼────────────────▼───────────────────▼────────┐   │   │
│  │  │                 Consensus Layer                     │   │   │
│  │  │  ┌───────────┐  ┌───────────┐  ┌────────────────┐  │   │   │
│  │  │  │    UTXO   │  │  Mempool  │  │   Tx Verify    │  │   │   │
│  │  │  │    Set    │  │           │  │                │  │   │   │
│  │  │  └───────────┘  └───────────┘  └────────────────┘  │   │   │
│  │  └─────────────────────────────────────────────────────┘   │   │
│  │                                                             │   │
│  │  ┌─────────────────────────────────────────────────────┐   │   │
│  │  │                   Storage Layer                      │   │   │
│  │  │  ┌───────────────────────────────────────────────┐   │   │   │
│  │  │  │            bbolt Database                      │   │   │   │
│  │  │  │  ┌─────────┐ ┌─────────┐ ┌─────────────────┐  │   │   │   │
│  │  │  │  │ blocks  │ │  utxo   │ │     stats       │  │   │   │   │
│  │  │  │  │ bucket  │ │ bucket  │ │    bucket       │  │   │   │   │
│  │  │  │  └─────────┘ └─────────┘ └─────────────────┘  │   │   │   │
│  │  │  └───────────────────────────────────────────────┘   │   │   │
│  │  └─────────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

### 1.2 分层说明

| 层级 | 职责 | 关键组件 |
|------|------|----------|
| **应用层** | 用户交互接口 | CLI、Web UI、P2P 协议 |
| **核心层** | 区块链核心逻辑 | ChainStore、Miner、PeerManager |
| **共识层** | 状态验证与管理 | UTXOSet、Mempool、Tx Verify |
| **存储层** | 数据持久化 | bbolt (blocks/utxo/stats) |

---

## 2. 数据结构

### 2.1 区块 (Block)

```go
type Block struct {
    Index      int        // 区块高度
    Timestamp  int64      // Unix 时间戳
    PrevHash   string     // 前一区块哈希 (hex)
    Txs        []*Tx      // 交易列表
    Nonce      uint64     // 工作量证明随机数
    Difficulty *big.Int   // 挖矿难度
    MerkleRoot string     // 交易 Merkle 根 (hex)
    Hash       string     // 区块哈希 (hex)
}
```

**区块哈希计算**:
```
Hash = Keccak256(Index || Timestamp || PrevHash || Difficulty || MerkleRoot || Nonce)
```

### 2.2 交易 (Tx)

```go
type Tx struct {
    Txid   string     // 交易 ID (hex)
    Inputs []TxInput  // 输入列表
    Outs   []TxOutput // 输出列表
    Fee    uint64     // 交易费
    Sig    []byte     // 交易签名
}

type TxInput struct {
    Txid      string // 引用的交易 ID
    Idx       int    // 输出索引
    Signature []byte // 输入签名
    PubKey    []byte // 公钥
}

type TxOutput struct {
    Value uint64 // 金额
    To    string // 接收地址
}
```

### 2.3 地址格式

```
地址 = "AS" + EthereumAddress[2:]

示例:
Ethereum: 0x4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF
AmosChain: AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF
```

---

## 3. 核心流程

### 3.1 区块生成流程

```
┌─────────────────┐
│  获取链高度 h   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 获取前块哈希    │
│ prevHash = H(h) │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 从 Mempool 选取 │
│ 有效交易        │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 创建 Coinbase   │
│ 交易 (奖励+手续费)│
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 计算 Merkle Root│
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 设置难度、时间戳│
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   PoW 挖矿      │
│ (寻找有效 Nonce) │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 验证并写入区块链│
└─────────────────┘
```

### 3.2 PoW 挖矿算法

```go
// 目标值计算
maxTarget = 2^256
target = maxTarget / difficulty

// 挖矿循环
for {
    hash = Keccak256(BlockHeader || Nonce)
    if hash < target {
        // 找到有效解
        return Nonce
    }
    Nonce += step
}
```

**难度调整公式**:
```
每 N 个区块调整一次 (N=32)

avgTime = 最近 N 块的平均出块时间
expectedTime = 目标出块时间 (120 秒)
ratio = expectedTime / avgTime

newDiff = prevDiff * (1 + 0.45 * (ratio - 1))

限制：newDiff ∈ [baseDiff, baseDiff * maxAdjust]
maxAdjust = 3
```

### 3.3 交易验证流程

```
┌─────────────────┐
│  检查输入存在   │
│ (UTXO 中存在)   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  检查双花       │
│ (Mempool 中无)   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  验证签名       │
│ (ECDSA secp256k1)│
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  验证通过       │
└─────────────────┘
```

### 3.4 UTXO 更新流程

```
对于每个交易:
1. 删除所有输入引用的 UTXO
2. 添加所有输出为新的 UTXO

Coinbase 交易:
- 只添加输出，不删除输入
```

---

## 4. P2P 协议

### 4.1 消息类型

| 类型 | 方向 | 说明 |
|------|------|------|
| `ping` | 双向 | 心跳检测 |
| `pong` | 双向 | 心跳响应 |
| `getpeers` | 请求 | 请求节点列表 |
| `peers` | 响应 | 返回节点列表 |
| `getblocks` | 请求 | 请求区块 (from, limit) |
| `block` | 广播 | 广播区块 |
| `tx` | 广播 | 广播交易 |

### 4.2 消息格式

```json
{
  "type": "block",
  "id": "unique_message_id",
  "data": {...}
}
```

### 4.3 节点同步流程

```
新节点加入:
1. 连接种子节点
2. 发送 ping → 建立连接
3. 发送 getpeers → 获取其他节点
4. 发送 getblocks (from=0) → 同步区块
5. 进入正常广播模式
```

### 4.4 消息去重

```go
// 消息缓存
msgCache map[string]int64  // msgID -> timestamp

// TTL: 10 分钟
// 清理周期：1 分钟
```

---

## 5. 存储设计

### 5.1 数据库结构

```
bbolt database (datamoschain.db)
├── blocks bucket
│   ├── key: 8 字节大端序高度
│   └── value: Block JSON
│
├── utxo bucket
│   ├── key: txid
│   └── value: TxOutput JSON
│
└── stats bucket
    └── key: "totalIssued"
        value: 8 字节大端序 uint64
```

### 5.2 原子写入

```go
AddBlockAtomic(block):
1. 开启数据库事务
2. 验证区块索引连续性
3. 验证 PrevHash 正确性
4. 验证 Coinbase 格式
5. 验证并应用交易到 UTXO
6. 存储区块
7. 更新 totalIssued
8. 提交事务
```

---

## 6. 挖矿架构

### 6.1 工作线程模型

```
┌─────────────────────────────────────────────┐
│              Miner Coordinator              │
│  - 分发区块模板                             │
│  - 收集候选区块                             │
│  - 验证并写入区块链                         │
│  - 广播成功区块                             │
└───────────────────┬─────────────────────────┘
                    │
        ┌───────────┼───────────┐
        │           │           │
        ▼           ▼           ▼
   ┌─────────┐ ┌─────────┐ ┌─────────┐
   │ Worker 0│ │ Worker 1│ │ Worker N│
   │ Nonce:0 │ │Nonce:1  │ │Nonce:N  │
   │ Step:N  │ │Step:N   │ │Step:N   │
   └─────────┘ └─────────┘ └─────────┘
```

### 6.2 动态限速

```go
queueUsage = len(candidateCh) / cap(candidateCh)

if queueUsage > 0.9:
    sleep = 50ms  // 队列接近满，降速
elif queueUsage > 0.75:
    sleep = 10ms  // 队列较满，适度降速
else:
    sleep = 1ms   // 正常速度
```

### 6.3 区块奖励计算

```go
func calcReward(height int) uint64:
    halvings = (height - 1) / 100000
    reward = 128
    
    for i in 0..halvings:
        reward /= 2
        if reward < 1:
            reward = 1
            break
    
    if totalIssued + reward > 100000000:
        return 100000000 - totalIssued
    
    return reward
```

---

## 7. 安全机制

### 7.1 密钥加密

```
加密流程:
1. 生成随机 salt (32 字节)
2. scrypt(pass, salt) → 派生密钥 (32 字节)
3. AES-256-GCM 加密私钥
4. 计算 MAC = SHA256(dk[16:32] || ciphertext)
5. 存储：salt, IV, ciphertext, MAC

解密流程:
1. scrypt(pass, salt) → 派生密钥
2. 验证 MAC
3. AES-256-GCM 解密
```

### 7.2 交易签名

```
签名:
1. 序列化交易输入 (签名置空)
2. hash = Keccak256(inputs)
3. sig = ECDSA.Sign(hash, privateKey)

验证:
1. 恢复公钥从签名
2. 验证签名与公钥匹配
3. 验证公钥与输入中的公钥匹配
```

### 7.3 双花防护

```
Mempool 层:
- 检查新交易的输入是否在已有交易中花费

UTXO 层:
- 验证输入是否存在于 UTXO 集
- 区块验证时标记已花费的 UTXO
```

---

## 8. 性能优化

### 8.1 UTXO 缓存

```go
type UTXOSet struct {
    db    *bbolt.DB
    mu    sync.RWMutex
    utxos map[string][]*TxOutput  // 内存缓存
}

// 读取优先内存，回退数据库
// 写入同时更新内存和数据库
```

### 8.2 连接池

```go
type PeerManager struct {
    connPool map[string]net.Conn  // 持久连接
    // 避免频繁建立 TCP 连接
}
```

### 8.3 批量区块同步

```
getblocks 请求:
- from: 起始高度
- limit: 最大数量 (默认 200)

发送时节流：50ms/区块
```

---

## 9. 配置参数汇总

| 参数 | 常量名 | 默认值 | 说明 |
|------|--------|--------|------|
| 初始奖励 | `INITIAL_REWARD` | 128 | 创世区块奖励 |
| 减半周期 | `BLOCK_HALVING` | 100000 | 减半区块间隔 |
| 最小奖励 | `MIN_REWARD` | 1 | 奖励下限 |
| 最大供应 | `MAX_TOTAL` | 100,000,000 | 总币量上限 |
| 目标出块时间 | `DEFAULT_TARGET_BLOCK_TIME` | 120 秒 | 期望区块间隔 |
| 难度调整周期 | `DEFAULT_DIFFICULTY_ADJUST_BLOCKS` | 32 | 调整间隔 |
| 最大难度调整 | `DEFAULT_MAX_DIFFICULTY_ADJUST` | 3 | 单次最大倍数 |
| 时间戳窗口 | `DEFAULT_TIMESTAMP_WINDOW` | 120 秒 | 允许的未来时间 |
| P2P 端口 | `LISTEN_ADDR` | :10000 | 监听地址 |
| Web UI 端口 | - | :8080 | HTTP 服务 |
| 挖矿线程 | `WORKERS` | 4 | CPU 线程数 |
| 消息缓存 TTL | `MSG_CACHE_TTL` | 10 分钟 | 去重缓存 |
| 心跳间隔 | - | 30 秒 | P2P 心跳 |

---

## 10. 扩展方向

### 10.1 短期优化
- [ ] 实现交易费市场机制
- [ ] 添加区块大小限制
- [ ] 实现 Bloom Filter 轻客户端支持
- [ ] 添加更多监控指标

### 10.2 中期扩展
- [ ] JSON-RPC API (兼容以太坊)
- [ ] 智能合约支持 (EVM)
- [ ] 钱包应用 (桌面/移动)
- [ ] 区块浏览器

### 10.3 长期愿景
- [ ] 跨链桥接
- [ ] 二层扩容 (状态通道)
- [ ] 隐私交易 (零知识证明)
- [ ] 治理机制 (DAO)

---

## 附录 A: 关键公式

### A.1 区块哈希
```
Hash = Keccak256(
    BigEndian(Index) ||
    BigEndian(Timestamp) ||
    HexToBytes(PrevHash) ||
    BigEndian(Difficulty) ||
    HexToBytes(MerkleRoot) ||
    BigEndian(Nonce)
)
```

### A.2 交易 ID
```
Txid = SHA256(JSON(Inputs))  // 签名前
```

### A.3 难度目标
```
target = 2^256 / difficulty
```

### A.4 地址生成
```
pubKey = ECDSA.GenerateKey()
ethAddr = Keccak256(pubKey)[12:20]
address = "AS" + HexEncode(ethAddr)
```

---

*文档版本：1.0*
*最后更新：2026-03-08*
