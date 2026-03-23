# AmosChain 部署指南

本文档介绍如何部署和运维 AmosChain 节点。

---

## 1. 系统要求

### 1.1 硬件要求

| 配置 | 最低要求 | 推荐配置 |
|------|----------|----------|
| CPU | 2 核心 | 4+ 核心 (支持更多挖矿线程) |
| 内存 | 2 GB | 4+ GB |
| 存储 | 10 GB SSD | 50+ GB SSD |
| 网络 | 1 Mbps | 10+ Mbps |

### 1.2 软件要求

- **操作系统**: Windows 10+, Linux (Ubuntu 20.04+), macOS 11+
- **Go 版本**: 1.24.0 或更高
- **网络**: 开放 TCP 端口 10000 (P2P), 8080 (Web UI，可选)

---

## 2. 快速部署

### 2.1 Windows 部署

```powershell
# 1. 进入项目目录
cd C:\amoschain

# 2. 下载依赖
go mod download

# 3. 编译
go build -o amoschain.exe

# 4. 运行
amoschain.exe
```

### 2.2 Linux 部署

```bash
# 1. 安装 Go (如未安装)
wget https://go.dev/dl/go1.24.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.24.0.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# 2. 克隆/下载项目
cd /opt/amoschain

# 3. 下载依赖
go mod download

# 4. 编译
go build -o amoschain

# 5. 运行
./amoschain
```

### 2.3 macOS 部署

```bash
# 1. 安装 Go (如使用 Homebrew)
brew install go@1.24

# 2. 进入项目目录
cd ~/amoschain

# 3. 下载依赖
go mod download

# 4. 编译
go build -o amoschain

# 5. 运行
./amoschain
```

---

## 3. 配置选项

### 3.1 命令行参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `-workers` | 挖矿线程数 (1-128) | 4 |
| `-seeds` | 种子节点列表 (逗号分隔) | 内置默认 |

示例:
```bash
amoschain.exe -workers 8 -seeds "192.168.1.100:10000,192.168.1.101:10000"
```

### 3.2 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `AMOSCHAIN_DB_FILE` | 数据库文件路径 | `datamoschain.db` |
| `AMOSCHAIN_LISTEN_ADDR` | P2P 监听地址 | `:10000` |
| `AMOSCHAIN_WORKERS` | 挖矿线程数 | `4` |
| `AMOSCHAIN_SEEDS` | 种子节点列表 | - |
| `API_KEYS` | Web API 认证密钥 | - |
| `TLS_CERT_FILE` | TLS 证书文件 | - |
| `TLS_KEY_FILE` | TLS 私钥文件 | - |
| `RATE_LIMIT` | API 限流 (请求数/分钟) | `100` |

示例 (Linux):
```bash
export AMOSCHAIN_WORKERS=8
export AMOSCHAIN_LISTEN_ADDR=:10001
export API_KEYS="mysecretkey123,anotherkey456"
./amoschain
```

示例 (Windows PowerShell):
```powershell
$env:AMOSCHAIN_WORKERS=8
$env:AMOSCHAIN_LISTEN_ADDR=":10001"
$env:API_KEYS="mysecretkey123,anotherkey456"
.\amoschain.exe
```

### 3.3 配置文件 (可选)

创建配置文件 `~/.config/amoschain/config.json` 或 `/etc/amoschain/config.json`:

```json
{
  "seeds": [
    "192.168.1.100:10000",
    "192.168.1.101:10000"
  ]
}
```

---

## 4. 生产环境部署

### 4.1 防火墙配置

**Linux (ufw)**:
```bash
# 开放 P2P 端口
sudo ufw allow 10000/tcp

# 开放 Web UI 端口 (可选，建议通过反向代理)
sudo ufw allow 8080/tcp

# 启用防火墙
sudo ufw enable
```

**Windows (PowerShell)**:
```powershell
# 开放 P2P 端口
New-NetFirewallRule -DisplayName "AmosChain P2P" -Direction Inbound -Protocol TCP -LocalPort 10000 -Action Allow

# 开放 Web UI 端口
New-NetFirewallRule -DisplayName "AmosChain WebUI" -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow
```

### 4.2 systemd 服务 (Linux)

创建服务文件 `/etc/systemd/system/amoschain.service`:

```ini
[Unit]
Description=AmosChain Node
After=network.target

[Service]
Type=simple
User=amoschain
WorkingDirectory=/opt/amoschain
ExecStart=/opt/amoschain/amoschain -workers 8
Restart=always
RestartSec=10
Environment="AMOSCHAIN_LISTEN_ADDR=:10000"
Environment="API_KEYS=your_secret_key"

# 安全加固
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/amoschain

[Install]
WantedBy=multi-user.target
```

启动服务:
```bash
# 重新加载 systemd
sudo systemctl daemon-reload

# 启用并启动服务
sudo systemctl enable amoschain
sudo systemctl start amoschain

# 查看状态
sudo systemctl status amoschain

# 查看日志
sudo journalctl -u amoschain -f
```

### 4.3 Windows 服务

使用 NSSM (Non-Sucking Service Manager):

```powershell
# 下载 NSSM
wget https://nssm.cc/release/nssm-2.24.zip
Expand-Archive nssm-2.24.zip
cd nssm-2.24\win64

# 安装服务
.\nssm.exe install AmosChain
# 在 GUI 中配置:
#   Path: C:\amoschain\amoschain.exe
#   Startup directory: C:\amoschain
#   Arguments: -workers 8

# 启动服务
.\nssm.exe start AmosChain
```

### 4.4 Docker 部署

创建 `Dockerfile`:

```dockerfile
FROM golang:1.24-alpine

WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o amoschain

EXPOSE 10000 8080

ENV AMOSCHAIN_LISTEN_ADDR=:10000
ENV AMOSCHAIN_WORKERS=4

CMD ["./amoschain"]
```

构建和运行:
```bash
# 构建镜像
docker build -t amoschain:latest .

# 运行容器
docker run -d \
  --name amoschain-node \
  -p 10000:10000 \
  -p 8080:8080 \
  -v amoschain-data:/app \
  -e API_KEYS=your_secret_key \
  -e AMOSCHAIN_WORKERS=4 \
  amoschain:latest

# 查看日志
docker logs -f amoschain-node
```

---

## 5. 反向代理配置

### 5.1 Nginx 配置

```nginx
server {
    listen 80;
    server_name amoschain.example.com;

    # 强制 HTTPS
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name amoschain.example.com;

    ssl_certificate /etc/letsencrypt/live/amoschain.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/amoschain.example.com/privkey.pem;

    # 安全头
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # API 限流
    location /api/ {
        limit_req zone=api burst=20 nodelay;
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

# 限流区域
http {
    limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
}
```

### 5.2 获取 TLS 证书

```bash
# 安装 Certbot
sudo apt install certbot python3-certbot-nginx

# 获取证书
sudo certbot --nginx -d amoschain.example.com
```

---

## 6. 监控与告警

### 6.1 Prometheus 指标

AmosChain 在 `/metrics` 端点暴露 Prometheus 格式指标:

```bash
curl http://localhost:8080/metrics
```

当前指标:
```
# HELP amoschain_blocks_total Total number of blocks
# TYPE amoschain_blocks_total counter
amoschain_blocks_total 1523
```

### 6.2 Prometheus 配置

```yaml
scrape_configs:
  - job_name: 'amoschain'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
    scrape_interval: 30s
```

### 6.3 Grafana 仪表板

导入以下面板 ID 或创建自定义仪表板:
- 区块高度趋势
- 交易池大小
- 连接节点数
- 挖矿哈希率

### 6.4 日志监控

**日志文件位置**:
- 主日志：控制台输出
- 挖矿日志：`miner.log`
- Web UI 日志：`webui.log`

**日志轮转 (logrotate)**:

创建 `/etc/logrotate.d/amoschain`:
```
/opt/amoschain/*.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 0640 amoschain amoschain
}
```

---

## 7. 备份与恢复

### 7.1 备份关键数据

```bash
# 备份脚本
#!/bin/bash
BACKUP_DIR="/backup/amoschain"
DATE=$(date +%Y%m%d_%H%M%S)

mkdir -p $BACKUP_DIR

# 备份数据库
cp datamoschain.db $BACKUP_DIR/datamoschain_$DATE.db

# 备份密钥
tar -czf $BACKUP_DIR/keystore_$DATE.tar.gz keystore/

# 备份配置文件 (如有)
cp -r ~/.config/amoschain $BACKUP_DIR/config_$DATE/

# 清理 7 天前的备份
find $BACKUP_DIR -name "*.db" -mtime +7 -delete
find $BACKUP_DIR -name "*.tar.gz" -mtime +7 -delete
```

### 7.2 恢复数据

```bash
# 停止节点
systemctl stop amoschain

# 恢复数据库
cp /backup/amoschain/datamoschain_20260308_120000.db datamoschain.db

# 恢复密钥
tar -xzf /backup/amoschain/keystore_20260308_120000.tar.gz

# 启动节点
systemctl start amoschain
```

---

## 8. 安全加固

### 8.1 密钥安全

- ✅ 使用强密码 (大小写 + 数字 + 特殊字符，最少 12 位)
- ✅ 定期备份密钥文件到离线存储
- ✅ 不要在版本控制中提交密钥文件
- ✅ 生产环境使用硬件钱包或 HSM

### 8.2 网络安全

- ✅ 配置防火墙，仅开放必要端口
- ✅ 使用反向代理 + HTTPS
- ✅ 设置 API 密钥认证
- ✅ 配置速率限制
- ✅ 定期更新系统和 Go 版本

### 8.3 系统安全

```bash
# 创建专用用户
sudo useradd -r -s /bin/false amoschain

# 设置文件权限
chown -R amoschain:amoschain /opt/amoschain
chmod 750 /opt/amoschain
chmod 600 /opt/amoschain/keystore/*
```

---

## 9. 故障排查

### 9.1 常见问题

**问题 1: 无法启动节点**
```bash
# 检查端口占用
netstat -tlnp | grep 10000
netstat -tlnp | grep 8080

# 检查数据库锁
lsof datamoschain.db

# 查看详细日志
./amoschain 2>&1 | tee debug.log
```

**问题 2: 无法连接其他节点**
```bash
# 检查防火墙
sudo ufw status

# 测试连接
telnet 192.168.1.100 10000

# 检查种子节点配置
echo $AMOSCHAIN_SEEDS
```

**问题 3: 挖矿不产出区块**
```bash
# 检查挖矿状态
> chain  # 查看高度是否增长

# 检查难度
> getblock <latest_height>

# 查看挖矿日志
tail -f miner.log
```

**问题 4: UTXO 数据不一致**
```bash
# 重建 UTXO 集
> rebuild-utxo
```

### 9.2 调试模式

```bash
# 编译调试版本
go build -race -o amoschain_debug

# 运行并输出详细日志
AMOSCHAIN_WORKERS=2 ./amoschain_debug
```

---

## 10. 升级指南

### 10.1 平滑升级

```bash
# 1. 备份数据
./backup.sh

# 2. 停止服务
systemctl stop amoschain

# 3. 备份旧版本
mv amoschain amoschain.bak

# 4. 编译新版本
go build -o amoschain

# 5. 启动新版本
systemctl start amoschain

# 6. 验证运行
systemctl status amoschain
tail -f webui.log
```

### 10.2 回滚

```bash
# 停止服务
systemctl stop amoschain

# 恢复旧版本
mv amoschain.bak amoschain

# 启动
systemctl start amoschain
```

---

## 附录 A: 端口汇总

| 端口 | 协议 | 用途 | 是否必须 |
|------|------|------|----------|
| 10000 | TCP | P2P 节点通信 | ✅ |
| 8080 | TCP | Web UI / API | ❌ (可禁用) |

---

## 附录 B: 文件结构

```
/opt/amoschain/
├── amoschain              # 可执行文件
├── datamoschain.db        # 区块链数据库
├── miner.log              # 挖矿日志
├── webui.log              # Web UI 日志
├── keystore/              # 密钥存储目录
│   ├── UTC--2026-03-08T12-00-00--xxxx.json
│   └── ...
└── config.json            # 配置文件 (可选)
```

---

*文档版本：1.0*
*最后更新：2026-03-08*
