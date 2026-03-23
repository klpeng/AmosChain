// p2p.go
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net"
	"sync"
	"time"
)

const (
	MSG_CACHE_TTL   = 10 * time.Minute
	MSG_CACHE_CLEAN = 1 * time.Minute
	PEER_RECONNECT  = 5 * time.Second
	NET_TIMEOUT     = 5 * time.Second
)

type Message struct {
	Type string          `json:"type"`
	ID   string          `json:"id"`
	Data json.RawMessage `json:"data"`
}

var globalPeerManager *PeerManager
var once sync.Once

// GetPeerManager returns the global PeerManager instance
func GetPeerManager() *PeerManager {
	once.Do(func() {
		globalPeerManager = NewPeerManager()
	})
	return globalPeerManager
}

// NewPeerManager returns a thread-safe peer manager
func NewPeerManager() *PeerManager {
	pm := &PeerManager{
		peers:      make(map[string]time.Time),
		msgCache:   make(map[string]int64),
		connPool:   make(map[string]net.Conn),
		heartbeats: make(map[string]time.Time),
	}
	go pm.cacheCleaner()
	go pm.heartbeatMonitor()
	return pm
}

// AddPeer adds or updates a peer's timestamp
func (pm *PeerManager) AddPeer(addr string) {
	pm.mtx.Lock()
	pm.peers[addr] = time.Now()
	pm.mtx.Unlock()
}

// RemovePeer removes a peer
func (pm *PeerManager) RemovePeer(addr string) {
	pm.mtx.Lock()
	delete(pm.peers, addr)
	pm.mtx.Unlock()

	// 清理连接池中的连接
	pm.connMtx.Lock()
	if conn, ok := pm.connPool[addr]; ok {
		conn.Close()
		delete(pm.connPool, addr)
		delete(pm.heartbeats, addr)
	}
	pm.connMtx.Unlock()
}

// ListPeers returns a copy of all peers
func (pm *PeerManager) ListPeers() []string {
	pm.mtx.RLock()
	defer pm.mtx.RUnlock()
	out := make([]string, 0, len(pm.peers))
	for p := range pm.peers {
		out = append(out, p)
	}
	return out
}

// Seen checks whether a message ID was seen; adds if not
func (pm *PeerManager) Seen(msgid string) bool {
	pm.cacheMtx.Lock()
	defer pm.cacheMtx.Unlock()
	if _, ok := pm.msgCache[msgid]; ok {
		return true
	}
	pm.msgCache[msgid] = time.Now().Unix()
	return false
}

// Periodically clean old message IDs
func (pm *PeerManager) cacheCleaner() {
	ticker := time.NewTicker(MSG_CACHE_CLEAN)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now().Unix()
		pm.cacheMtx.Lock()
		for k, t := range pm.msgCache {
			if now-t > int64(MSG_CACHE_TTL.Seconds()) {
				delete(pm.msgCache, k)
			}
		}
		pm.cacheMtx.Unlock()
	}
}

// heartbeatMonitor periodically checks peer connections
func (pm *PeerManager) heartbeatMonitor() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		pm.connMtx.Lock()
		for addr, conn := range pm.connPool {
			// Send ping message
			err := sendHeartbeat(conn, addr)
			if err != nil {
				LogError("Heartbeat failed for", addr, ":", err)
				conn.Close()
				delete(pm.connPool, addr)
				delete(pm.heartbeats, addr)
			} else {
				pm.heartbeats[addr] = time.Now()
			}
		}
		pm.connMtx.Unlock()
	}
}

// sendHeartbeat sends a ping message to a peer
func sendHeartbeat(conn net.Conn, addr string) error {
	conn.SetDeadline(time.Now().Add(NET_TIMEOUT))
	msg := Message{
		Type: "ping",
		ID:   sha256Hex([]byte(time.Now().String())),
	}
	b, _ := json.Marshal(msg)
	b = append(b, '\n')
	_, err := conn.Write(b)
	return err
}

// Start P2P listener
func startP2P(listen string, pm *PeerManager, onMsg func(string, Message)) error {
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				LogError("P2P accept error:", err)
				continue
			}
			go handleConn(conn, pm, onMsg)
		}
	}()
	return nil
}

// Handle single peer connection
func handleConn(conn net.Conn, pm *PeerManager, onMsg func(string, Message)) {
	defer conn.Close()
	peer := conn.RemoteAddr().String()
	pm.AddPeer(peer)

	// set read/write deadlines
	conn.SetDeadline(time.Now().Add(NET_TIMEOUT))
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			LogError("P2P read error from", peer, ":", err)
			pm.RemovePeer(peer)
			return
		}
		// 限制JSON消息大小 (1MB)
		if len(line) > 1<<20 {
			LogError("P2P message too large:", len(line))
			continue
		}

		var msg Message
		decoder := json.NewDecoder(bytes.NewReader(bytes.TrimSpace(line)))
		decoder.DisallowUnknownFields() // 禁止未知字段
		if err := decoder.Decode(&msg); err != nil {
			LogError("P2P unmarshal error:", err)
			continue
		}
		processP2PMsg(peer, msg, pm, onMsg)
	}
}

// processP2PMsg: 主消息处理分发器
func processP2PMsg(peer string, msg Message, pm *PeerManager, onMsg func(string, Message)) {
	// 去重
	if pm.Seen(msg.ID) {
		return
	}
	// 验证基本格式
	if msg.Type == "" || msg.ID == "" {
		LogError("invalid message format from", peer)
		return
	}

	// 先交给上层回调（异步）
	if onMsg != nil {
		go onMsg(peer, msg)
	}

	switch msg.Type {
	case "ping":
		// 回复 pong 并附带本地 peer 列表（轻量）
		pm.AddPeer(peer)
		resp := Message{
			Type: "pong",
			ID:   sha256Hex([]byte(time.Now().String())),
			Data: mustMarshal(pm.ListPeers()),
		}
		_ = sendP2P(peer, resp)
	case "pong":
		// 更新心跳/peer 活跃时间
		pm.AddPeer(peer)
	case "getpeers":
		// 对方请求我们的 peer 列表
		resp := Message{
			Type: "peers",
			ID:   sha256Hex([]byte(time.Now().String())),
			Data: mustMarshal(pm.ListPeers()),
		}
		_ = sendP2P(peer, resp)
	case "peers":
		// 对方发来 peer 列表，加入并尝试连接
		var peers []string
		if err := json.Unmarshal(msg.Data, &peers); err != nil {
			LogError("invalid peers payload from", peer, ":", err)
			return
		}
		for _, p := range peers {
			if p == "" || p == peer {
				continue
			}
			// 加入、并尝试连接（不阻塞主流程）
			pm.AddPeer(p)
			go connectPeerLoop(p, pm)
		}
	case "getblocks":
		// 请求区块： {from: <height>, limit: <n>}
		var req GetBlocksReq
		if err := json.Unmarshal(msg.Data, &req); err != nil {
			LogError("invalid getblocks payload from", peer, ":", err)
			return
		}
		go sendBlocksFromPeer(peer, req.From, req.Limit)
	case "block":
		// 收到区块（对等节点发来的完整块），尝试校验并写入
		go handleIncomingBlock(peer, msg.Data)
	default:
		// 未知类型：记录并忽略
		LogInfo("unknown p2p msg type from", peer, ":", msg.Type)
	}
}

// ---------------- Message processing & helpers ----------------

// getblocks request struct
type GetBlocksReq struct {
	From  int `json:"from"`
	Limit int `json:"limit,omitempty"`
}

// block response helper: send a sequence of blocks from (from+1)..upTo (inclusive)
func sendBlocksFromPeer(peer string, fromHeight int, limit int) {
	if limit <= 0 {
		limit = 200 // 默认上限
	}
	// get current chain height
	h, err := chain.GetHeight()
	if err != nil {
		LogError("sendBlocksFromPeer: failed to GetHeight:", err)
		return
	}
	to := h
	if to > fromHeight+limit {
		to = fromHeight + limit
	}
	for height := fromHeight + 1; height <= to; height++ {
		blk, err := chain.GetBlockByHeight(height)
		if err != nil || blk == nil {
			break
		}
		msg := Message{
			Type: "block",
			ID:   sha256Hex([]byte(blk.Hash)),
			Data: json.RawMessage(MarshalBlock(blk)),
		}
		// Best-effort send
		_ = sendP2P(peer, msg)
		// 节流，避免瞬时发送过快
		time.Sleep(50 * time.Millisecond)
	}
}

// handle incoming block message: unmarshal, verify (if miner present), add to chain
func handleIncomingBlock(peer string, raw json.RawMessage) {
	var blk Block
	if err := json.Unmarshal(raw, &blk); err != nil {
		LogError("invalid block payload from", peer, ":", err)
		return
	}
	
	//校验逻辑抽离待完善
	/*if err := VerifyBlock(chain, utxo, mempool, &blk, chain.CalcDifficultyBig, chain.CalcReward, 300); err != nil {
		LogError("invalid block from %s: %v", peer, err)
		return
	}*/

	// AddBlockAtomic 会做写入并防重
	if err := chain.AddBlockAtomic(&blk); err != nil {
		LogError("chain AddBlockAtomic failed:", err)
		return
	}
	
	// 通知 miner 更新 lastHeight 等（如果需要）
	LogInfo("synced block #%d from %s hash=%s", blk.Index, peer, blk.Hash)
	// 广播给其它 peers（选项），这里用 inv/直接广播 block 覆盖性较强但带宽大
	broadcastToPeers(GetPeerManager(), Message{Type:"block", ID:sha256Hex([]byte(blk.Hash)), Data: MarshalBlock(&blk)})
}

// ---------------- Send / connection helpers ----------------

// sendP2P: 发送消息到一个地址（使用连接池），带重试与指数退避
func sendP2P(addr string, msg Message) error {
	const maxRetries = 3
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		pm := GetPeerManager()

		// 尝试从连接池获取连接
		pm.connMtx.Lock()
		conn, ok := pm.connPool[addr]
		pm.connMtx.Unlock()

		if !ok || conn == nil {
			var err error
			conn, err = net.DialTimeout("tcp", addr, NET_TIMEOUT)
			if err != nil {
				lastErr = err
				time.Sleep(time.Duration(i+1) * 500 * time.Millisecond)
				continue
			}

			pm.connMtx.Lock()
			pm.connPool[addr] = conn
			pm.connMtx.Unlock()

			pm.heartbeats[addr] = time.Now()
		}

		conn.SetDeadline(time.Now().Add(NET_TIMEOUT))
		b, _ := json.Marshal(msg)
		b = append(b, '\n')
		_, err := conn.Write(b)
		if err == nil {
			return nil
		}

		// 失败，清理连接并重试
		pm.connMtx.Lock()
		if c, ok := pm.connPool[addr]; ok && c != nil {
			c.Close()
			delete(pm.connPool, addr)
		}
		pm.connMtx.Unlock()
		lastErr = err
		time.Sleep(time.Duration(i+1) * 500 * time.Millisecond)
	}

	return lastErr
}

// broadcastToPeers: 简单广播（异步）
func broadcastToPeers(pm *PeerManager, msg Message) {
	for _, peer := range pm.ListPeers() {
		go func(p string) {
			if err := sendP2P(p, msg); err != nil {
				// 不要太频繁记录错误
				LogInfo("broadcast send to", p, "failed:", err)
			}
		}(peer)
	}
}

// connectPeerLoop: 连接并初始化同步（ping -> getpeers -> getblocks）
func connectPeerLoop(addr string, pm *PeerManager) {
	for {
		// 先 ping
		err := sendP2P(addr, Message{
			Type: "ping",
			ID:   sha256Hex([]byte(time.Now().String())),
		})
		if err != nil {
			LogError("connect to", addr, "failed:", err)
			time.Sleep(PEER_RECONNECT)
			continue
		}

		// 标记为已知 peer
		pm.AddPeer(addr)

		// 请求对方 peers（以扩展节点集合）
		_ = sendP2P(addr, Message{
			Type: "getpeers",
			ID:   sha256Hex([]byte(time.Now().String())),
		})

		// 请求区块（从我们当前高度开始同步）
		if chain != nil {
			if h, err := chain.GetHeight(); err == nil {
				req := GetBlocksReq{From: h, Limit: 200}
				data, _ := json.Marshal(req)
				_ = sendP2P(addr, Message{
					Type: "getblocks",
					ID:   sha256Hex([]byte(time.Now().String())),
					Data: json.RawMessage(data),
				})
			}
		}

		// 连接并初始化成功后退出重试循环
		return
	}
}
