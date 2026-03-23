// mempool.go
package main

// sync is now imported in types.go

// Mempool type is now defined in types.go

// NewMempool 初始化 Mempool
func NewMempool() *Mempool {
	return &Mempool{
		txs:  make(map[string]*Tx),
		stop: make(chan struct{}),
	}
}

// Add 添加交易到 Mempool，如果验证函数 verify 返回 true，则添加
func (m *Mempool) Add(tx *Tx, verify func(*Tx) bool) bool {
	if !verify(tx) {
		return false
	}
	m.mtx.Lock()
	defer m.mtx.Unlock()
	m.txs[tx.Txid] = tx
	return true
}

// Remove 从 Mempool 删除交易
func (m *Mempool) Remove(txid string) {
	m.mtx.Lock()
	defer m.mtx.Unlock()
	delete(m.txs, txid)
}

// Snapshot 返回当前 Mempool 所有交易快照
func (m *Mempool) Snapshot() []*Tx {
	m.mtx.RLock()
	defer m.mtx.RUnlock()
	list := make([]*Tx, 0, len(m.txs))
	for _, t := range m.txs {
		list = append(list, t)
	}
	return list
}

// Clear 清空 Mempool
func (m *Mempool) Clear() {
	m.mtx.Lock()
	defer m.mtx.Unlock()
	m.txs = make(map[string]*Tx)
}

// Stop 停止 Mempool（可用于后台任务，扩展用）
func (m *Mempool) Stop() {
	if m.stopped {
		return
	}
	close(m.stop)
	m.stopped = true
}
