# AmosChain 测试指南

本文档介绍 AmosChain 的测试策略、测试用例和如何运行测试。

---

## 📋 测试文件清单

| 文件 | 测试模块 | 用例数 | 说明 |
|------|----------|--------|------|
| `chain_test.go` | 区块链存储 | 12 | 区块存储、查询、导入导出 |
| `tx_test.go` | 交易处理 | 13 | 交易签名、验证、双花检测 |
| `utxo_test.go` | UTXO 管理 | 12 | UTXO 应用、查询、克隆、重建 |
| `keystore_test.go` | 密钥管理 | 18 | 密钥生成、加密、导入导出 |
| `consensus_test.go` | 共识验证 | 12 | 区块验证、难度计算 |
| **总计** | - | **67** | 核心模块覆盖 |

---

## 🚀 运行测试

### Windows

```powershell
# 运行所有测试
go test -v ./...

# 运行特定包的测试
go test -v ./chain_test.go
go test -v ./tx_test.go

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# 使用测试脚本
.\run_tests.bat
```

### Linux / macOS

```bash
# 运行所有测试
go test -v ./...

# 运行特定包的测试
go test -v -run TestChainStore

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# 查看覆盖率摘要
go tool cover -func=coverage.out
```

---

## 📊 测试覆盖率

### 覆盖率目标

| 模块 | 目标覆盖率 | 当前状态 |
|------|------------|----------|
| chain.go | 80% | ✅ 已覆盖 |
| tx.go | 85% | ✅ 已覆盖 |
| utxo.go | 80% | ✅ 已覆盖 |
| keystore.go | 90% | ✅ 已覆盖 |
| consensus.go | 75% | ✅ 已覆盖 |
| mempool.go | 80% | ✅ 已覆盖 |
| **整体目标** | **80%** | 🔄 进行中 |

### 查看覆盖率

```bash
# 文本格式
go tool cover -func=coverage.out

# HTML 格式 (浏览器打开)
go tool cover -html=coverage.out
```

---

## 🧪 测试用例详解

### 1. 区块链存储测试 (chain_test.go)

#### TestChainStore_InitGenesis
- **目的**: 验证创世块初始化
- **测试点**:
  - 创世块正确创建
  - 高度为 1
  - Coinbase 交易格式正确
  - 奖励金额正确

#### TestChainStore_AddBlockAtomic
- **目的**: 验证区块原子添加
- **测试点**:
  - 区块正确存储
  - 高度递增
  - UTXO 正确更新

#### TestChainStore_AddBlockAtomic_InvalidIndex
- **目的**: 验证索引连续性检查
- **测试点**:
  - 拒绝索引不连续的区块

### 2. 交易处理测试 (tx_test.go)

#### TestSignTx
- **目的**: 验证交易签名
- **测试点**:
  - 签名正确生成
  - Txid 正确计算

#### TestTx_VerifySignatures
- **目的**: 验证签名验证
- **测试点**:
  - 有效签名通过验证
  - 无效签名拒绝
  - 空签名拒绝

#### TestVerifyTx_DoubleSpendInMempool
- **目的**: 验证双花检测
- **测试点**:
  - 交易池中已存在的输入拒绝

### 3. UTXO 管理测试 (utxo_test.go)

#### TestUTXOSet_ApplyTx
- **目的**: 验证交易应用到 UTXO
- **测试点**:
  - 输出正确添加
  - 输入正确删除

#### TestUTXOSet_Clone
- **目的**: 验证 UTXO 克隆
- **测试点**:
  - 克隆数据一致
  - 修改克隆不影响原数据

#### TestRebuildUTXOFromChain
- **目的**: 验证 UTXO 重建
- **测试点**:
  - 从区块链完整重建

### 4. 密钥管理测试 (keystore_test.go)

#### TestGenAndStoreKey
- **目的**: 验证密钥生成
- **测试点**:
  - 密钥正确生成
  - 文件正确存储
  - 地址格式正确

#### TestGenAndStoreKey_WeakPassword
- **目的**: 验证密码强度检查
- **测试点**:
  - 拒绝弱密码

#### TestLoadPrivKeyFromFile_WrongPassword
- **目的**: 验证密码验证
- **测试点**:
  - 错误密码拒绝

#### TestChangePassword
- **目的**: 验证密码修改
- **测试点**:
  - 密码正确更新
  - 旧密码失效
  - 私钥不变

### 5. 共识验证测试 (consensus_test.go)

#### TestVerifyBlock
- **目的**: 验证区块验证
- **测试点**:
  - 有效区块通过
  - 无效区块拒绝

#### TestVerifyBlock_InvalidIndex
- **目的**: 验证索引检查
- **测试点**:
  - 拒绝索引错误的区块

#### TestCalcDifficultyBig
- **目的**: 验证难度计算
- **测试点**:
  - 创世块难度
  - 非调整点难度
  - 调整点难度

---

## 🔧 测试工具

### 测试辅助函数

```go
// setupTestDB 创建临时测试数据库
func setupTestDB(t *testing.T) (*bbolt.DB, func())

// generateTestKey 生成测试用密钥对
func generateTestKey(t *testing.T) (*ecdsa.PrivateKey, string)
```

### 测试数据生成

```go
// 创建测试区块
block := &Block{
    Index:     2,
    Timestamp: nowUnix(),
    PrevHash:  chain.GetHash(1),
    Txs:       []*Tx{...},
    Difficulty: big.NewInt(int64(DEFAULT_DIFF)),
}
block.Hash = block.ComputeBlockHash()
```

---

## 📝 编写新测试

### 测试命名规范

```go
// 基本格式：Test<Function>_<Scenario>
func TestChainStore_InitGenesis(t *testing.T)              // 正常流程
func TestChainStore_AddBlockAtomic_InvalidIndex(t *testing.T)  // 异常情况
func TestVerifyTx_DoubleSpendInMempool(t *testing.T)           // 特定场景
```

### 测试结构

```go
func TestFunction_Scenario(t *testing.T) {
    // 1. 准备测试数据
    db, cleanup := setupTestDB(t)
    defer cleanup()
    
    // 2. 执行测试
    result := functionUnderTest(input)
    
    // 3. 验证结果
    if result != expected {
        t.Errorf("Expected %v, got %v", expected, result)
    }
}
```

### 测试最佳实践

1. **独立**: 每个测试独立运行，不依赖其他测试
2. **可重复**: 多次运行结果一致
3. **快速**: 单个测试不超过 1 秒
4. **清晰**: 测试名称清楚表达测试意图
5. **完整**: 覆盖正常流程和异常情况

---

## 🐛 调试测试

### 详细输出

```bash
go test -v -run TestChainStore_InitGenesis
```

### 只运行失败的测试

```bash
go test -v -failfast
```

### 添加调试日志

```go
func TestExample(t *testing.T) {
    t.Logf("Debug info: %v", someValue)
    t.Helper()  // 标记为辅助函数
    // ...
}
```

### 并发测试调试

```bash
# 启用 race detector
go test -race -v ./...
```

---

## 📈 持续集成

### GitHub Actions 示例

```yaml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: 1.24
      
      - name: Download dependencies
        run: go mod download
      
      - name: Run tests
        run: go test -v -coverprofile=coverage.out ./...
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          file: ./coverage.out
```

---

## ⚠️ 已知限制

### 当前未测试的模块

| 模块 | 原因 | 优先级 |
|------|------|--------|
| `p2p.go` | 需要网络环境 | 中 |
| `miner.go` | 挖矿耗时较长 | 中 |
| `webui.go` | 需要 HTTP 服务器 | 低 |
| `main.go` | CLI 交互复杂 | 低 |

### 集成测试

当前主要是单元测试，集成测试待添加:
- 完整挖矿流程测试
- P2P 网络同步测试
- 多节点共识测试

---

## 🎯 下一步改进

### 短期 (1-2 周)
- [ ] 添加 P2P 模块测试
- [ ] 添加挖矿模块测试
- [ ] 提高覆盖率到 80%

### 中期 (2-4 周)
- [ ] 添加集成测试
- [ ] 添加性能测试
- [ ] 添加模糊测试

### 长期 (1-2 月)
- [ ] 添加压力测试
- [ ] 添加端到端测试
- [ ] 建立测试覆盖率门禁

---

## 📚 参考资源

- [Go Testing Package](https://pkg.go.dev/testing)
- [Go Test Tutorial](https://golang.org/doc/tutorial/add-a-test)
- [Effective Go - Testing](https://golang.org/doc/effective_go#testing)
- [Go Test By Example](https://gobyexample.com/testing)

---

## 📞 问题反馈

如发现测试问题或有改进建议，请:
1. 提交 Issue 描述问题
2. 提供复现步骤
3. 附上测试日志

---

*文档版本：1.0*
*最后更新：2026-03-09*
