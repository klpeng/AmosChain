# AmosChain CLI 用户手册

版本：1.0  
日期：2025-09-25

---

## 1. Key Management（密钥管理）

| 命令 | 用法 | 描述 | 示例 |
|------|------|------|------|
| genkey | `genkey` | 生成新的密钥对 | `$ genkey` |
| importkey | `importkey <file>` | 导入原始私钥文件 | `$ importkey mykey.hex` |
| change-pass | `change-pass <keyfile>` | 修改指定密钥文件的密码 | `$ change-pass UTC--2025-09-25T19-06-55--AS123.json` |
| listkeys | `listkeys` | 列出所有密钥文件 | `$ listkeys` |
| exportkey | `exportkey <keyfile>` | 导出指定密钥文件的私钥 | `$ exportkey UTC--2025-09-25T19-06-55--AS123.json` |
| deletekey | `deletekey <keyfile>` | 删除指定密钥文件 | `$ deletekey UTC--2025-09-25T19-06-55--AS123.json` |
| getpubkey | `getpubkey <keyfile>` | 显示公钥及 AS 前缀地址 | `$ getpubkey UTC--2025-09-25T19-06-55--AS123.json` |

---

## 2. Blockchain Operations（区块链操作）

| 命令 | 用法 | 描述 | 示例 |
|------|------|------|------|
| mine | `mine <start/stop> <keyfile>` | 启动或停止挖矿，奖励发送到指定密钥地址 | `$ mine start UTC--2025-09-25T19-06-55--AS123.json` |
| chain | `chain` | 显示区块链当前高度 | `$ chain` |
| getblock | `getblock <height|hash>` | 获取指定高度或哈希的区块信息 | `$ getblock 10`<br>`$ getblock ASabcdef123456` |
| exportchain | `exportchain <file>` | 导出整个区块链到文件 | `$ exportchain chain.json` |
| importchain | `importchain <file>` | 从文件导入区块链数据 | `$ importchain chain.json` |
| rebuild-utxo | `rebuild-utxo` | 重建 UTXO 集 | `$ rebuild-utxo` |

---

## 3. Transaction Operations（交易操作）

| 命令 | 用法 | 描述 | 示例 |
|------|------|------|------|
| send | `send <keyfile> <to> <amount>` | 从指定密钥发送交易到目标地址 | `$ send UTC--2025-09-25T19-06-55--AS123.json AS456789 100` |
| gettx | `gettx <txid>` | 获取指定交易信息 | `$ gettx AStx123456` |
| listtxs | `listtxs <address>` | 列出指定地址的所有交易 | `$ listtxs AS123456789` |
| balance | `balance <address>` | 查询指定地址余额 | `$ balance AS123456789` |
| mempool | `mempool` | 显示当前内存池中待确认交易 | `$ mempool` |

---

## 4. Network Operations（网络操作）

| 命令 | 用法 | 描述 | 示例 |
|------|------|------|------|
| peers | `peers` | 列出已连接的 P2P 节点 | `$ peers` |
| connect | `connect <addr>` | 连接到指定 P2P 节点 | `$ connect 127.0.0.1:10001` |
| gossip | `gossip <tx|block> <file>` | 广播交易或区块数据文件 | `$ gossip tx tx.json`<br>`$ gossip block block.json` |

---

## 5. System Commands（系统命令）

| 命令 | 用法 | 描述 | 示例 |
|------|------|------|------|
| exit | `exit` | 退出程序 | `$ exit` |
| help | `help` | 显示命令帮助文档 | `$ help` |

---
