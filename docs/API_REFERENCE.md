# AmosChain API 参考

本文档描述 AmosChain 提供的 RESTful API 和 P2P 协议。

---

## 1. RESTful API

### 1.1 基础信息

- **默认地址**: `http://localhost:8080`
- **认证**: 部分端点需要 API Key
- **格式**: JSON

### 1.2 认证

需要认证的端点必须在请求头中包含:

```
X-API-Key: your_api_key
```

或通过查询参数:

```
?api_key=your_api_key
```

**配置 API 密钥**:
```bash
export API_KEYS="key1,key2,key3"
```

---

## 2. 公共端点 (无需认证)

### 2.1 健康检查

```http
GET /health
```

**响应**:
```json
{
  "status": "healthy",
  "timestamp": 1741435200,
  "version": "v1.0.0"
}
```

**状态码**:
- `200 OK`: 服务正常
- `503 Service Unavailable`: 服务异常

---

### 2.2 Prometheus 指标

```http
GET /metrics
```

**响应** (Prometheus 格式):
```
# HELP amoschain_blocks_total Total number of blocks
# TYPE amoschain_blocks_total counter
amoschain_blocks_total 1523
```

---

### 2.3 API 文档

```http
GET /api-docs
```

**响应**: HTML 格式的 API 文档页面

---

## 3. 受保护端点 (需要认证)

### 3.1 获取区块链数据

```http
GET /api/chain
```

**请求头**:
```
X-API-Key: your_api_key
```

**响应**:
```json
[
  {
    "index": 1,
    "timestamp": 1741435200,
    "prev_hash": "0000000000000000000000000000000000000000000000000000000000000000",
    "txs": [
      {
        "txid": "0000000000000000000000000000000000000000",
        "inputs": [],
        "outs": [
          {
            "to": "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF",
            "value": 128
          }
        ],
        "fee": 0
      }
    ],
    "nonce": 0,
    "difficulty": "1280000",
    "merkle_root": "...",
    "hash": "abc123..."
  },
  ...
]
```

**状态码**:
- `200 OK`: 成功
- `401 Unauthorized`: 缺少或无效的 API Key

---

### 3.2 获取交易池

```http
GET /api/mempool
```

**响应**:
```json
[
  {
    "txid": "AStx1234567890abcdef...",
    "inputs": [
      {
        "txid": "ASprev123...",
        "idx": 0,
        "signature": "...",
        "pukey": "..."
      }
    ],
    "outs": [
      {
        "to": "AS9876543210abcdef...",
        "value": 100
      },
      {
        "to": "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF",
        "value": 50
      }
    ],
    "fee": 0
  }
]
```

---

### 3.3 获取节点列表

```http
GET /api/peers
```

**响应**:
```json
[
  "192.168.1.100:10000",
  "192.168.1.101:10000",
  "192.168.1.102:10000"
]
```

---

### 3.4 控制挖矿

```http
GET /api/mine?action=<start|stop>
```

**参数**:
| 参数 | 值 | 说明 |
|------|-----|------|
| `action` | `start` | 启动挖矿 (需奖励地址，当前未实现) |
| `action` | `stop` | 停止挖矿 |

**响应**:
```
miner stopped
```

**注意**: `start` 动作目前需要奖励地址参数，建议通过 CLI 启动挖矿。

---

### 3.5 发送交易

```http
POST /api/send
Content-Type: application/json
X-API-Key: your_api_key
```

**请求体**:
```json
{
  "keyfile": "keystore/UTC--2026-03-08T12-00-00--4b3e40b4.json",
  "pass": "YourStrongP@ssw0rd!",
  "to": "AS9876543210abcdef",
  "amount": 100
}
```

**参数**:
| 字段 | 类型 | 说明 |
|------|------|------|
| `keyfile` | string | 密钥文件路径 |
| `pass` | string | 密钥密码 |
| `to` | string | 接收地址 (AS 前缀) |
| `amount` | uint64 | 转账金额 |

**成功响应**:
```
tx added: AStx1234567890abcdef...
```

**错误响应**:
```
load key error: ...
no utxo
insufficient funds
verify failed
```

**状态码**:
- `200 OK`: 交易成功添加到交易池
- `400 Bad Request`: 请求参数错误
- `401 Unauthorized`: 缺少或无效的 API Key
- `500 Internal Server Error`: 服务器错误

---

## 4. 错误响应格式

### 4.1 HTTP 状态码

| 状态码 | 说明 |
|--------|------|
| `200` | 成功 |
| `400` | 请求参数错误 |
| `401` | 未授权 (缺少或无效的 API Key) |
| `403` | 禁止访问 (CSRF 保护) |
| `404` | 资源不存在 |
| `405` | 方法不允许 |
| `429` | 请求过多 (限流) |
| `500` | 服务器内部错误 |

### 4.2 错误响应示例

```json
{
  "error": "insufficient funds"
}
```

或纯文本:
```
load key error: invalid password
```

---

## 5. 速率限制

默认限制：**100 请求/分钟/IP**

**响应头**:
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1741435260
```

**超限响应**:
```http
HTTP/1.1 429 Too Many Requests
Content-Type: text/plain

Too many requests
```

**自定义限流**:
```bash
export RATE_LIMIT=200
export RATE_WINDOW=2m
```

---

## 6. cURL 示例

### 6.1 健康检查

```bash
curl http://localhost:8080/health
```

### 6.2 获取区块链数据

```bash
curl -H "X-API-Key: mysecretkey" \
     http://localhost:8080/api/chain
```

### 6.3 获取交易池

```bash
curl -H "X-API-Key: mysecretkey" \
     http://localhost:8080/api/mempool
```

### 6.4 发送交易

```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -H "X-API-Key: mysecretkey" \
  -d '{
    "keyfile": "keystore/UTC--2026-03-08T12-00-00--4b3e40b4.json",
    "pass": "YourStrongP@ssw0rd!",
    "to": "AS9876543210abcdef",
    "amount": 100
  }' \
  http://localhost:8080/api/send
```

### 6.5 停止挖矿

```bash
curl -H "X-API-Key: mysecretkey" \
     "http://localhost:8080/api/mine?action=stop"
```

---

## 7. JavaScript 示例

### 7.1 使用 Fetch API

```javascript
const API_KEY = 'mysecretkey';
const BASE_URL = 'http://localhost:8080';

// 获取区块链高度
async function getChainHeight() {
  const response = await fetch(`${BASE_URL}/api/chain`, {
    headers: { 'X-API-Key': API_KEY }
  });
  const blocks = await response.json();
  return blocks.length > 0 ? blocks[blocks.length - 1].index : 0;
}

// 发送交易
async function sendTransaction(keyfile, pass, to, amount) {
  const response = await fetch(`${BASE_URL}/api/send`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': API_KEY
    },
    body: JSON.stringify({ keyfile, pass, to, amount })
  });
  const text = await response.text();
  if (!response.ok) {
    throw new Error(text);
  }
  return text;
}

// 使用示例
(async () => {
  try {
    const height = await getChainHeight();
    console.log('Chain height:', height);
    
    const result = await sendTransaction(
      'keystore/UTC--2026-03-08T12-00-00--4b3e40b4.json',
      'YourStrongP@ssw0rd!',
      'AS9876543210abcdef',
      100
    );
    console.log('Transaction result:', result);
  } catch (error) {
    console.error('Error:', error.message);
  }
})();
```

### 7.2 使用 Axios

```javascript
const axios = require('axios');

const api = axios.create({
  baseURL: 'http://localhost:8080',
  headers: { 'X-API-Key': 'mysecretkey' }
});

// 获取节点列表
async function getPeers() {
  const response = await api.get('/api/peers');
  return response.data;
}

// 发送交易
async function sendTx(keyfile, pass, to, amount) {
  const response = await api.post('/api/send', {
    keyfile, pass, to, amount
  });
  return response.data;
}
```

---

## 8. Python 示例

```python
import requests

API_KEY = 'mysecretkey'
BASE_URL = 'http://localhost:8080'

headers = {'X-API-Key': API_KEY}

# 获取区块链数据
def get_chain():
    response = requests.get(f'{BASE_URL}/api/chain', headers=headers)
    return response.json()

# 获取交易池
def get_mempool():
    response = requests.get(f'{BASE_URL}/api/mempool', headers=headers)
    return response.json()

# 发送交易
def send_transaction(keyfile, pass_, to, amount):
    response = requests.post(
        f'{BASE_URL}/api/send',
        headers=headers,
        json={
            'keyfile': keyfile,
            'pass': pass_,
            'to': to,
            'amount': amount
        }
    )
    if response.ok:
        return response.text
    else:
        raise Exception(response.text)

# 使用示例
if __name__ == '__main__':
    chain = get_chain()
    print(f'Chain height: {len(chain)}')
    
    mempool = get_mempool()
    print(f'Mempool size: {len(mempool)}')
    
    # result = send_transaction(
    #     'keystore/UTC--2026-03-08T12-00-00--4b3e40b4.json',
    #     'YourStrongP@ssw0rd!',
    #     'AS9876543210abcdef',
    #     100
    # )
    # print(f'Transaction: {result}')
```

---

## 9. Go 示例

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

type SendTxRequest struct {
    Keyfile string `json:"keyfile"`
    Pass    string `json:"pass"`
    To      string `json:"to"`
    Amount  uint64 `json:"amount"`
}

type Block struct {
    Index      int    `json:"index"`
    Hash       string `json:"hash"`
    // ... 其他字段
}

func getChain(apiKey string) ([]Block, error) {
    req, _ := http.NewRequest("GET", "http://localhost:8080/api/chain", nil)
    req.Header.Set("X-API-Key", apiKey)
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    body, _ := io.ReadAll(resp.Body)
    var blocks []Block
    json.Unmarshal(body, &blocks)
    return blocks, nil
}

func sendTransaction(apiKey string, req SendTxRequest) (string, error) {
    body, _ := json.Marshal(req)
    httpReq, _ := http.NewRequest("POST", "http://localhost:8080/api/send", bytes.NewReader(body))
    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("X-API-Key", apiKey)
    
    resp, err := http.DefaultClient.Do(httpReq)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    
    respBody, _ := io.ReadAll(resp.Body)
    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("error: %s", string(respBody))
    }
    return string(respBody), nil
}
```

---

## 10. WebSocket API (待实现)

未来版本计划支持 WebSocket 实时推送:

```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onopen = () => {
  console.log('Connected to WebSocket');
  ws.send(JSON.stringify({ type: 'subscribe', channel: 'blocks' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('New block:', data);
};
```

---

## 11. P2P 协议

### 11.1 消息格式

所有 P2P 消息使用 JSON 格式，以换行符分隔:

```json
{"type":"block","id":"unique_msg_id","data":{...}}\n
```

### 11.2 消息类型

| 类型 | 方向 | 描述 |
|------|------|------|
| `ping` | 双向 | 心跳检测 |
| `pong` | 双向 | 心跳响应 |
| `getpeers` | 请求 | 请求节点列表 |
| `peers` | 响应 | 返回节点列表 `[]string` |
| `getblocks` | 请求 | 请求区块 `{"from":int,"limit":int}` |
| `block` | 广播 | 广播完整区块 |
| `tx` | 广播 | 广播交易 |

### 11.3 消息示例

**Ping**:
```json
{"type":"ping","id":"abc123..."}
```

**Pong**:
```json
{"type":"pong","id":"def456..."}
```

**GetPeers**:
```json
{"type":"getpeers","id":"ghi789..."}
```

**Peers Response**:
```json
{"type":"peers","id":"jkl012...","data":["192.168.1.100:10000","192.168.1.101:10000"]}
```

**GetBlocks**:
```json
{"type":"getblocks","id":"mno345...","data":{"from":1500,"limit":100}}
```

**Block Broadcast**:
```json
{"type":"block","id":"pqr678...","data":{"index":1501,"timestamp":...,"txs":...}}
```

---

## 附录 A: 限流配置

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| `RATE_LIMIT` | 100 | 每分钟最大请求数 |
| `RATE_WINDOW` | 1m | 限流时间窗口 |

---

## 附录 B: 相关文档

- [README.md](../README.md) - 项目概述
- [ARCHITECTURE.md](ARCHITECTURE.md) - 架构设计
- [DEPLOYMENT.md](DEPLOYMENT.md) - 部署指南

---

*文档版本：1.0*
*最后更新：2026-03-08*
