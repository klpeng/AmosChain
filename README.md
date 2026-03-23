# AmosChain

<div align="center">

**一个基于 Go 语言的轻量级 CPU 挖矿公链**

[![Go Version](https://img.shields.io/badge/Go-1.24.0-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

</div>

---

## 📖 简介

AmosChain 是一个采用 **PoW（工作量证明）** 共识机制的公链实现，使用 CPU 进行挖矿，具备完整的区块链核心功能：

- 🔗 **区块链存储** - 基于 bbolt 的持久化存储
- ⛏️ **CPU 挖矿** - 多线程挖矿引擎，支持动态难度调整
- 🔐 **UTXO 模型** - 未花费交易输出管理
- 🌐 **P2P 网络** - 去中心化节点通信与区块同步
- 💰 **交易系统** - ECDSA 签名验证，双重支付防护
- 🗝️ **密钥管理** - AES-256-GCM 加密存储
- 🖥️ **Web UI** - 可视化界面与 RESTful API

---

## ⚡ 快速开始

### 环境要求

- Go 1.24.0 或更高版本
- Windows / Linux / macOS

### 安装依赖

```bash
cd C:\amoschain
go mod download
```

### 编译

```bash
go build -o amoschain.exe
```

### 运行节点

```bash
# 默认启动（4 个挖矿线程）
amoschain.exe

# 指定挖矿线程数
amoschain.exe -workers 8

# 指定 P2P 种子节点
amoschain.exe -seeds "192.168.1.100:10000,192.168.1.101:10000"
```

### 环境变量配置

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `AMOSCHAIN_DB_FILE` | `datamoschain.db` | 数据库文件路径 |
| `AMOSCHAIN_LISTEN_ADDR` | `:10000` | P2P 监听地址 |
| `AMOSCHAIN_WORKERS` | `4` | 挖矿线程数 |
| `AMOSCHAIN_SEEDS` | - | 种子节点列表（逗号分隔） |
| `API_KEYS` | - | Web API 认证密钥（逗号分隔） |

示例：
```bash
set AMOSCHAIN_WORKERS=8
set AMOSCHAIN_LISTEN_ADDR=:10001
set API_KEYS=mysecretkey123
amoschain.exe
```

---

## 🎯 核心特性

### 1. 挖矿机制

| 参数 | 值 | 说明 |
|------|-----|------|
| 初始区块奖励 | 128 AMOS | 每个区块的基础奖励 |
| 减半周期 | 100,000 块 | 每 10 万区块奖励减半 |
| 最小奖励 | 1 AMOS | 奖励下限 |
| 最大供应量 | 100,000,000 AMOS | 总量上限 |
| 目标出块时间 | 120 秒 | 期望的区块间隔 |
| 难度调整周期 | 32 块 | 每 32 块调整一次难度 |
| 最大难度调整 | 3x | 单次调整最大倍数 |

### 2. 交易特性

- **签名算法**: ECDSA secp256k1（与比特币、以太坊相同）
- **交易 ID**: SHA256 哈希
- **地址格式**: `AS` + 40 位十六进制（如 `AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF`）
- **交易费**: 支持（当前为 0，可扩展）

### 3. 密钥安全

- **加密算法**: AES-256-GCM
- **密钥派生**: scrypt (N=262144, R=8, P=1)
- **密码策略**: 最少 8 字符，需包含大小写字母、数字、特殊字符
- **存储格式**: 兼容 Ethereum keystore v3

---

## 📚 使用指南

### 密钥管理

```bash
# 生成新密钥对
> genkey
pass: YourStrongP@ssw0rd!
saved: keystore\UTC--2026-03-08T12-00-00--4b3e40b4.json addr: AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF

# 列出所有密钥
> listkeys
UTC--2026-03-08T12-00-00--4b3e40b4.json

# 查看公钥和地址
> getpubkey UTC--2026-03-08T12-00-00--4b3e40b4.json
pass: YourStrongP@ssw0rd!
public key: 04a1b2c3d4...
address: AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF

# 导出私钥（谨慎使用！）
> exportkey UTC--2026-03-08T12-00-00--4b3e40b4.json
pass: YourStrongP@ssw0rd!
private key: abc123def456...

# 修改密码
> change-pass UTC--2026-03-08T12-00-00--4b3e40b4.json
old: YourStrongP@ssw0rd!
new: NewStr0ngP@ss!

# 删除密钥
> deletekey UTC--2026-03-08T12-00-00--4b3e40b4.json
deleted
```

### 区块链操作

```bash
# 查看区块高度
> chain
height 1523

# 查看区块详情
> getblock 1500
{
  "index": 1500,
  "timestamp": 1741435200,
  "prev_hash": "abc123...",
  "txs": [...],
  "nonce": 12345678,
  "difficulty": "1280000",
  "merkle_root": "def456...",
  "hash": "789xyz..."
}

# 按哈希查询区块
> getblock AS789xyz...

# 导出区块链
> exportchain backup.json
exported

# 导入区块链
> importchain backup.json
imported and rebuilt utxo

# 重建 UTXO 集（数据恢复用）
> rebuild-utxo
ok
```

### 交易操作

```bash
# 查询余额
> balance AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF
balance: 2560

# 发送交易
> send UTC--2026-03-08T12-00-00--4b3e40b4.json AS9876543210abcdef 100
pass: YourStrongP@ssw0rd!
tx added: AStx1234567890abcdef...

# 查看交易详情
> gettx AStx1234567890abcdef...
{
  "txid": "AStx1234567890abcdef...",
  "inputs": [...],
  "outs": [
    {"to": "AS9876543210abcdef", "value": 100}
  ],
  "fee": 0
}

# 查看地址交易历史
> listtxs AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF
[...]

# 查看待确认交易池
> mempool
AStx123... fee=0
AStx456... fee=0
```

### 挖矿操作

```bash
# 启动挖矿
> mine start UTC--2026-03-08T12-00-00--4b3e40b4.json
pass: YourStrongP@ssw0rd!

# 停止挖矿
> mine stop
```

### 网络操作

```bash
# 查看已连接节点
> peers
192.168.1.100:10000
192.168.1.101:10000

# 连接新节点
> connect 192.168.1.102:10000
connecting to 192.168.1.102:10000

# 广播交易
> gossip tx tx.json
tx broadcasted: AStx123...

# 广播区块
> gossip block block.json
block broadcasted: 1524
```

### 系统命令

```bash
# 显示帮助
> help

# 退出程序
> exit
bye
```

---

## 🌐 Web UI

启动节点后，访问 **http://localhost:8080** 即可使用 Web 界面。

### 功能
- 📊 实时查看区块链高度
- 📋 查看待确认交易池
- 🌐 查看已连接节点
- ⛏️ 启动/停止挖矿
- 💸 发送交易

### RESTful API

| 端点 | 方法 | 说明 | 认证 |
|------|------|------|------|
| `/health` | GET | 健康检查 | ❌ |
| `/metrics` | GET | Prometheus 指标 | ❌ |
| `/api/chain` | GET | 获取区块链数据 | ✅ |
| `/api/mempool` | GET | 获取交易池 | ✅ |
| `/api/peers` | GET | 获取节点列表 | ✅ |
| `/api/mine` | GET | 控制挖矿 | ✅ |
| `/api/send` | POST | 发送交易 | ✅ |

**API 认证**: 在请求头中添加 `X-API-Key: your_api_key`

示例：
```bash
curl -H "X-API-Key: mysecretkey123" http://localhost:8080/api/chain
```

---

## 🏗️ 架构概览

```
┌─────────────────────────────────────────────────────────────┐
│                        AmosChain Node                       │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Web UI    │  │    Miner    │  │    Peer Manager     │  │
│  │  (HTTP/8080)│  │  (CPU PoW)  │  │   (P2P/TCP/10000)   │  │
│  └──────┬──────┘  └──────┬──────┘  └──────────┬──────────┘  │
│         │                │                     │             │
│         └────────────────┼─────────────────────┘             │
│                          │                                   │
│  ┌───────────────────────┴───────────────────────────────┐  │
│  │                    Core Layer                         │  │
│  │  ┌───────────┐  ┌───────────┐  ┌─────────────────┐   │  │
│  │  │   Chain   │  │   UTXO    │  │    Mempool      │   │  │
│  │  │  Store    │  │    Set    │  │  (Transaction)  │   │  │
│  │  └─────┬─────┘  └─────┬─────┘  └────────┬────────┘   │  │
│  │        │              │                 │             │  │
│  │        └──────────────┴─────────────────┘             │  │
│  │                         │                              │  │
│  │              ┌──────────┴──────────┐                   │  │
│  │              │   bbolt Database    │                   │  │
│  │              │  (blocks/utxo/stats)│                   │  │
│  │              └─────────────────────┘                   │  │
│  └─────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### 模块说明

| 模块 | 文件 | 职责 |
|------|------|------|
| **主程序** | `main.go` | CLI 入口、命令分发 |
| **数据结构** | `types.go` | Block、Tx、UTXOSet 等定义 |
| **区块链** | `chain.go` | 区块存储、查询、导入导出 |
| **共识** | `consensus.go` | 区块验证、难度计算 |
| **挖矿** | `miner.go` | PoW 挖矿引擎、工作线程 |
| **P2P** | `p2p.go` | 节点通信、消息广播 |
| **UTXO** | `utxo.go` | 未花费输出管理 |
| **交易** | `tx.go` | 交易创建、签名、验证 |
| **密钥** | `keystore.go` | 密钥加密存储 |
| **交易池** | `mempool.go` | 待确认交易管理 |
| **Web UI** | `webui.go` | HTTP 服务、API、前端 |
| **日志** | `logger.go` | 日志系统 |

---

## 📊 网络拓扑

```
        ┌──────────────┐
        │  Seed Node   │
        │  :10000      │
        └──────┬───────┘
               │
       ┌───────┼───────┐
       │       │       │
  ┌────▼────┐ ┌▼──────┐ ┌────────┐
  │ Node A  │ │ Node B│ │ Node C │
  │:10000   │ │:10000 │ │:10000  │
  └─────────┘ └───────┘ └────────┘
```

**节点发现流程**:
1. 启动时连接种子节点
2. 通过 `getpeers` 获取其他节点
3. 自动建立 P2P 连接
4. 区块和交易通过广播同步

---

## 🔧 开发指南

### 项目结构

```
C:\amoschain\
├── main.go              # 程序入口
├── types.go             # 数据结构
├── chain.go             # 区块链
├── consensus.go         # 共识验证
├── miner.go             # 挖矿引擎
├── p2p.go               # P2P 网络
├── utxo.go              # UTXO 管理
├── tx.go                # 交易处理
├── keystore.go          # 密钥管理
├── mempool.go           # 交易池
├── webui.go             # Web UI
├── logger.go            # 日志系统
├── go.mod               # Go 模块定义
├── go.sum               # 依赖校验
└── keystore/            # 密钥存储目录
```

### 构建开发版本

```bash
go build -race -o amoschain_debug.exe
```

### 运行测试（待实现）

```bash
go test ./...
```

---

## 🛡️ 安全提示

1. **私钥安全**: 永远不要分享你的私钥或密钥文件
2. **密码强度**: 使用强密码（大小写 + 数字 + 特殊字符）
3. **备份**: 定期备份 `keystore/` 目录和 `datamoschain.db`
4. **网络**: 生产环境请配置防火墙，仅开放必要端口
5. **API 密钥**: 生产环境务必设置 `API_KEYS` 环境变量

---

## 📄 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

---

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

---

## 📞 联系

- 项目分析文档：[PROJECT_ANALYSIS.md](PROJECT_ANALYSIS.md)
- CLI 手册：[AMOSChain_CLI.md](AMOSChain_CLI.md)
