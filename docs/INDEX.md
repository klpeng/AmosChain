# AmosChain 文档索引

欢迎使用 AmosChain 文档！本索引帮助你快速找到所需信息。

---

## 📚 文档导航

### 新手入门

| 文档 | 说明 | 适合人群 |
|------|------|----------|
| [README.md](../README.md) | 项目概述、快速开始、使用指南 | 所有用户 |
| [AMOSChain_CLI.md](../AMOSChain_CLI.md) | CLI 命令参考手册 | CLI 用户 |

### 部署运维

| 文档 | 说明 | 适合人群 |
|------|------|----------|
| [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | 部署指南、配置、监控、备份 | 运维人员 |
| [docs/API_REFERENCE.md](docs/API_REFERENCE.md) | RESTful API 和 P2P 协议参考 | 开发者、集成人员 |

### 开发贡献

| 文档 | 说明 | 适合人群 |
|------|------|----------|
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | 系统架构、数据结构、核心算法 | 开发者 |
| [docs/DEVELOPER_GUIDE.md](docs/DEVELOPER_GUIDE.md) | 开发环境、代码结构、扩展开发 | 贡献者 |
| [CHANGELOG.md](../CHANGELOG.md) | 版本变更历史 | 所有用户 |
| [PROJECT_ANALYSIS.md](../PROJECT_ANALYSIS.md) | 项目分析报告、改进建议 | 开发者、贡献者 |

---

## 🔍 快速查找

### 我想...

| 需求 | 查看文档 | 章节 |
|------|----------|------|
| **快速启动节点** | [README.md](../README.md) | ⚡ 快速开始 |
| **了解如何挖矿** | [README.md](../README.md) | 📚 使用指南 → 挖矿操作 |
| **发送交易** | [README.md](../README.md) | 📚 使用指南 → 交易操作 |
| **管理密钥** | [README.md](../README.md) | 📚 使用指南 → 密钥管理 |
| **部署到服务器** | [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | 2. 快速部署 |
| **配置 systemd 服务** | [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | 4.2 systemd 服务 |
| **配置防火墙** | [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | 4.1 防火墙配置 |
| **使用 Docker 部署** | [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) | 4.4 Docker 部署 |
| **调用 API 发送交易** | [docs/API_REFERENCE.md](docs/API_REFERENCE.md) | 3.5 发送交易 |
| **开发新功能** | [docs/DEVELOPER_GUIDE.md](docs/DEVELOPER_GUIDE.md) | 4. 扩展开发 |
| **理解共识机制** | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | 3.2 PoW 挖矿算法 |
| **了解数据结构** | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | 2. 数据结构 |
| **查看版本历史** | [CHANGELOG.md](../CHANGELOG.md) | 全部 |
| **了解项目问题** | [PROJECT_ANALYSIS.md](../PROJECT_ANALYSIS.md) | ⚠️ 已识别问题 |

---

## 📖 阅读顺序建议

### 对于新用户

```
1. README.md          → 了解项目、快速启动
2. AMOSChain_CLI.md   → 学习 CLI 命令
3. docs/DEPLOYMENT.md → 生产环境部署（可选）
```

### 对于开发者

```
1. README.md                → 项目概述
2. PROJECT_ANALYSIS.md      → 了解项目现状和问题
3. docs/ARCHITECTURE.md     → 理解系统设计
4. docs/DEVELOPER_GUIDE.md  → 开发环境和扩展
5. docs/API_REFERENCE.md    → API 集成
```

### 对于运维人员

```
1. README.md                → 基础了解
2. docs/DEPLOYMENT.md       → 部署和配置
3. docs/API_REFERENCE.md    → 监控指标
4. CHANGELOG.md             → 版本变更
```

---

## 🏷️ 文档版本

| 文档 | 版本 | 最后更新 |
|------|------|----------|
| README.md | 1.0 | 2026-03-08 |
| AMOSChain_CLI.md | 1.0 | 2025-09-25 |
| docs/ARCHITECTURE.md | 1.0 | 2026-03-08 |
| docs/DEPLOYMENT.md | 1.0 | 2026-03-08 |
| docs/API_REFERENCE.md | 1.0 | 2026-03-08 |
| docs/DEVELOPER_GUIDE.md | 1.0 | 2026-03-08 |
| CHANGELOG.md | 1.0 | 2026-03-08 |
| PROJECT_ANALYSIS.md | 1.0 | 2026-03-08 |
| docs/INDEX.md | 1.0 | 2026-03-08 |

---

## 🔗 外部资源

- **Go 语言**: https://golang.org
- **bbolt 数据库**: https://github.com/etcd-io/bbolt
- **go-ethereum/crypto**: https://github.com/ethereum/go-ethereum/tree/master/crypto
- **Effective Go**: https://golang.org/doc/effective_go

---

## 📝 文档维护

### 更新文档

1. 修改对应 `.md` 文件
2. 更新版本号和时间戳
3. 如有需要，更新 `CHANGELOG.md`
4. 提交更改

### 文档规范

- 使用 Markdown 格式
- 代码块标注语言类型
- 表格对齐
- 标题层级清晰 (H1 → H2 → H3)
- 包含版本号和最后更新时间

---

## ❓ 找不到需要的信息？

如果文档中没有你需要的信息，可以：

1. 查看 [PROJECT_ANALYSIS.md](../PROJECT_ANALYSIS.md) 了解项目现状
2. 阅读源代码注释
3. 提交 Issue 请求补充文档
4. 提交 PR 改进文档

---

*文档索引版本：1.0*
*最后更新：2026-03-08*
