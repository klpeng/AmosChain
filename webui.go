package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/google/uuid"
	"go.etcd.io/bbolt"
)

// 包装 ResponseWriter
type responseWriterWrapper struct {
	http.ResponseWriter
	status int
}

func (w *responseWriterWrapper) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// -------------------- WebUI --------------------
type WebUI struct {
	Chain       *ChainStore
	Mempool     *Mempool
	PM          *PeerManager
	Miner       *Miner
	apiKeys     map[string]bool
	apiMutex    sync.RWMutex
	rateLimiter *RateLimiter
	config      Config
	configPath  string
	stopChan    chan struct{}
	logFile     *os.File
	logger      *log.Logger
}

// 处理指标请求
func (ui *WebUI) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("# HELP amoschain_blocks_total Total number of blocks\n"))
	w.Write([]byte("# TYPE amoschain_blocks_total counter\n"))
	height, err := ui.Chain.GetHeight()
	if err != nil {
		w.Write([]byte("# ERROR getting chain height\n"))
		return
	}
	w.Write([]byte(fmt.Sprintf("amoschain_blocks_total %d\n", height)))
}

// 处理API文档请求
func (ui *WebUI) handleAPIDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	tmpl := template.Must(template.New("docs").Parse(`
		<h1>AMOSChain API Documentation</h1>
		<p>Available endpoints:</p>
		<ul>
			<li>/api/chain - Get chain info</li>
			<li>/api/mempool - Get mempool transactions</li>
			<li>/api/peers - Get peer list</li>
			<li>/api/mine - Mine a new block</li>
			<li>/api/send - Send a transaction</li>
		</ul>
	`))
	tmpl.Execute(w, nil)
}

// 日志初始化
func (ui *WebUI) initLogger() error {
	logFile, err := os.OpenFile("webui.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	ui.logFile = logFile
	ui.logger = log.New(logFile, "", log.LstdFlags)
	return nil
}

func (ui *WebUI) closeLogger() {
	if ui.logFile != nil {
		ui.logFile.Close()
	}
}

// -------------------- 配置 --------------------
type Config struct {
	APIKeys     []string `json:"api_keys"`
	TLSCertFile string   `json:"tls_cert_file"`
	TLSKeyFile  string   `json:"tls_key_file"`
	RateLimit   int      `json:"rate_limit"`
	RateWindow  string   `json:"rate_window"`
}

func loadConfig() Config {
	var config Config
	config.APIKeys = strings.Split(os.Getenv("API_KEYS"), ",")
	config.TLSCertFile = os.Getenv("TLS_CERT_FILE")
	config.TLSKeyFile = os.Getenv("TLS_KEY_FILE")
	config.RateLimit, _ = strconv.Atoi(os.Getenv("RATE_LIMIT"))
	config.RateWindow = os.Getenv("RATE_WINDOW")

	if config.RateLimit <= 0 {
		config.RateLimit = 100
	}
	if config.RateWindow == "" {
		config.RateWindow = "1m"
	}
	return config
}

// -------------------- 速率限制器 --------------------
type RateLimiter struct {
	visits map[string][]time.Time
	mu     sync.Mutex
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{visits: make(map[string][]time.Time)}
}

func (rl *RateLimiter) Allow(ip string, limit int, window time.Duration) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for k, times := range rl.visits {
		var valid []time.Time
		for _, t := range times {
			if now.Sub(t) <= window {
				valid = append(valid, t)
			}
		}
		if len(valid) > 0 {
			rl.visits[k] = valid
		} else {
			delete(rl.visits, k)
		}
	}
	if len(rl.visits[ip]) >= limit {
		return false
	}
	rl.visits[ip] = append(rl.visits[ip], now)
	return true
}

func initAPIKeys() map[string]bool {
	keys := make(map[string]bool)
	if key := os.Getenv("API_KEY"); key != "" {
		keys[key] = true
	}
	if os.Getenv("ENV") == "dev" {
		keys["testkey"] = true
	}
	return keys
}

func (ui *WebUI) validateAPIKey(r *http.Request) bool {
	key := r.Header.Get("X-API-Key")
	if key == "" {
		key = r.URL.Query().Get("api_key")
	}
	ui.apiMutex.RLock()
	defer ui.apiMutex.RUnlock()
	return ui.apiKeys[key]
}

// -------------------- Server --------------------
func StartWebUI(addr string, chain *ChainStore, mempool *Mempool, pm *PeerManager, miner *Miner) error {
	ui := &WebUI{
		Chain:       chain,
		Mempool:     mempool,
		PM:          pm,
		Miner:       miner,
		apiKeys:     initAPIKeys(),
		rateLimiter: NewRateLimiter(),
		stopChan:    make(chan struct{}),
	}

	if err := ui.initLogger(); err != nil {
		return fmt.Errorf("failed to init logger: %v", err)
	}
	defer ui.closeLogger()

	// 启动配置热加载
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if ui.configPath != "" {
					file, err := os.Open(ui.configPath)
					if err != nil {
						ui.logger.Printf("open config error: %v", err)
						continue
					}
					var newConfig Config
					if err := json.NewDecoder(file).Decode(&newConfig); err != nil {
						file.Close()
						ui.logger.Printf("parse config error: %v", err)
						continue
					}
					file.Close()

					ui.apiMutex.Lock()
					ui.apiKeys = make(map[string]bool)
					for _, key := range newConfig.APIKeys {
						ui.apiKeys[key] = true
					}
					ui.config = newConfig
					ui.apiMutex.Unlock()
				}
			case <-ui.stopChan:
				return
			}
		}
	}()
	defer close(ui.stopChan)

	// 中间件
	tracingMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			requestID := uuid.New().String()
			ctx := context.WithValue(r.Context(), "requestID", requestID)
			r = r.WithContext(ctx)
			w.Header().Set("X-Request-ID", requestID)
			next(w, r)
		}
	}
	loggingMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			requestID, _ := r.Context().Value("requestID").(string)
			ww := &responseWriterWrapper{ResponseWriter: w, status: http.StatusOK}
			next(ww, r)
			logEntry := fmt.Sprintf("[%s] %s %s %d %s %s %v",
				requestID, r.RemoteAddr, r.Method, ww.status,
				r.URL.String(), r.UserAgent(), time.Since(start),
			)
			if ui.logger != nil {
				ui.logger.Println(logEntry)
			}
		}
	}
	rateLimitMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ip := strings.Split(r.RemoteAddr, ":")[0]
			if !ui.rateLimiter.Allow(ip, 100, time.Minute) {
				http.Error(w, "Too many requests", http.StatusTooManyRequests)
				return
			}
			next(w, r)
		}
	}
	apiAuthMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !ui.validateAPIKey(r) {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			next(w, r)
		}
	}
	csrfMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
					http.Error(w, "CSRF protection", http.StatusForbidden)
					return
				}
			}
			next(w, r)
		}
	}

	// 路由
	router := http.NewServeMux()
	router.HandleFunc("/", ui.handleIndex)
	router.HandleFunc("/health", ui.handleHealthCheck)
	router.HandleFunc("/metrics", ui.handleMetrics)
	router.HandleFunc("/api-docs", ui.handleAPIDocs)
	router.HandleFunc("/api/chain", apiAuthMiddleware(ui.handleChain))
	router.HandleFunc("/api/mempool", apiAuthMiddleware(ui.handleMempool))
	router.HandleFunc("/api/peers", apiAuthMiddleware(ui.handlePeers))
	router.HandleFunc("/api/mine", apiAuthMiddleware(csrfMiddleware(ui.handleMine)))
	router.HandleFunc("/api/send", apiAuthMiddleware(csrfMiddleware(ui.handleSendTx)))

	// 适配器
	adaptHandler := func(mux *http.ServeMux) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			mux.ServeHTTP(w, r)
		}
	}

	server := &http.Server{
		Addr:    addr,
		Handler: loggingMiddleware(tracingMiddleware(rateLimitMiddleware(adaptHandler(router)))),
	}

	// 捕获终端中断信号
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		certFile := os.Getenv("TLS_CERT_FILE")
		keyFile := os.Getenv("TLS_KEY_FILE")
		var err error
		if certFile != "" && keyFile != "" {
			err = server.ListenAndServeTLS(certFile, keyFile)
		} else {
			err = server.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			LogError("Web UI server error: %v", err)
			fmt.Print("> ")
		}
	}()

	// 阻塞直到接收到终端中断信号
	sig := <-stop
	ui.logger.Printf("Received signal %v, shutting down server...", sig)

	// 创建上下文，允许最多 30 秒优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		ui.logger.Printf("Error during server shutdown: %v", err)
	} else {
		ui.logger.Println("Server stopped gracefully")
	}

	return nil
}

// -------------------- Handlers --------------------
// 保留第一个定义，删除重复定义

func (ui *WebUI) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	status := struct {
		Status    string `json:"status"`
		Timestamp int64  `json:"timestamp"`
		Version   string `json:"version"`
	}{
		Status:    "healthy",
		Timestamp: time.Now().Unix(),
		Version:   "v1.0.0",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

func (ui *WebUI) handleIndex(w http.ResponseWriter, r *http.Request) {
	tpl := `
<html>
<head><title>AmosChain V1 Web UI</title></head>
<body>
<h1>AmosChain V1 Web UI</h1>
<div>
<button onclick="mine('start')">Start Mining</button>
<button onclick="mine('stop')">Stop Mining</button>
</div>
<h2>Chain</h2>
<div id="chain"></div>
<h2>Mempool</h2>
<div id="mempool"></div>
<h2>Peers</h2>
<div id="peers"></div>
<h2>Send Tx</h2>
From Keyfile: <input id="fromfile"><br>
Passphrase: <input id="pass" type="password"><br>
To Addr: <input id="toaddr"><br>
Amount: <input id="amt"><br>
<button onclick="sendTx()">Send</button>
<script>
function fetchData() {
  fetch('/api/chain').then(r=>r.json()).then(d=>{document.getElementById('chain').innerText=JSON.stringify(d,null,2)});
  fetch('/api/mempool').then(r=>r.json()).then(d=>{document.getElementById('mempool').innerText=JSON.stringify(d,null,2)});
  fetch('/api/peers').then(r=>r.json()).then(d=>{document.getElementById('peers').innerText=JSON.stringify(d,null,2)});
}
function mine(act) { fetch('/api/mine?action='+act) }
function sendTx() {
  const data = {
    keyfile: document.getElementById('fromfile').value,
    pass: document.getElementById('pass').value,
    to: document.getElementById('toaddr').value,
    amount: parseInt(document.getElementById('amt').value)
  };
  fetch('/api/send',{method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(data)}).then(r=>r.text()).then(alert)
}
setInterval(fetchData,2000)
fetchData()
</script>
</body>
</html>`
	tmpl, _ := template.New("index").Parse(tpl)
	tmpl.Execute(w, nil)
}

func (ui *WebUI) handleChain(w http.ResponseWriter, r *http.Request) {
	blocks, _ := ui.Chain.ExportAll()
	json.NewEncoder(w).Encode(blocks)
}

func (ui *WebUI) handleMempool(w http.ResponseWriter, r *http.Request) {
	txs := ui.Mempool.Snapshot()
	json.NewEncoder(w).Encode(txs)
}

func (ui *WebUI) handlePeers(w http.ResponseWriter, r *http.Request) {
	peers := ui.PM.ListPeers()
	json.NewEncoder(w).Encode(peers)
}

func (ui *WebUI) handleMine(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("action")
	if action == "start" {
		fmt.Fprint(w, "miner start requires reward address (not implemented)")
		return
	} else if action == "stop" {
		ui.Miner.Stop()
		fmt.Fprint(w, "miner stopped")
	} else {
		fmt.Fprint(w, "unknown action")
	}
}

type SendTxReq struct {
	Keyfile string `json:"keyfile"`
	Pass    string `json:"pass"`
	To      string `json:"to"`
	Amount  uint64 `json:"amount"`
}

func (ui *WebUI) handleSendTx(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "only POST", http.StatusMethodNotAllowed)
		return
	}
	var req SendTxReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	priv, err := LoadPrivKeyFromFile(req.Keyfile, req.Pass)
	if err != nil {
		http.Error(w, "load key error: "+err.Error(), http.StatusBadRequest)
		return
	}

	fromAddr := crypto.PubkeyToAddress(priv.PublicKey).Hex()
	var foundTxid string
	var foundIdx int
	var foundVal uint64
	db := ui.Chain.db
	if err := db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("utxo"))
		if b == nil {
			return fmt.Errorf("utxo bucket not found")
		}
		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var o TxOutput
			if err := json.Unmarshal(v, &o); err != nil {
				continue
			}
			if o.To == fromAddr {
				parts := strings.Split(string(k), ":")
				foundTxid = parts[0]
				idx, _ := strconv.Atoi(parts[1])
				foundIdx = idx
				foundVal = o.Value
				break
			}
		}
		return nil
	}); err != nil {
		http.Error(w, "database error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if foundTxid == "" {
		http.Error(w, "no utxo", 400)
		return
	}
	if foundVal < req.Amount {
		http.Error(w, "insufficient funds", 400)
		return
	}
	tx := &Tx{
		Inputs: []TxInput{{Txid: foundTxid, Idx: foundIdx}},
		Outs:   []TxOutput{{Value: req.Amount, To: req.To}},
		Fee:    0,
	}
	SignTx(tx, priv) // 假设SignTx没有返回值
	if tx.Txid == "" {
		http.Error(w, "sign error: empty txid", 400)
		return
	}
	if !VerifyTx(tx, OpenUTXO(db), ui.Mempool) {
		http.Error(w, "verify failed", 400)
		return
	}
	if ui.Mempool.Add(tx, func(t *Tx) bool { return VerifyTx(t, OpenUTXO(db), ui.Mempool) }) {
		fmt.Fprint(w, "tx added: "+tx.Txid)
		msg := Message{Type: "tx", ID: sha256Hex([]byte(tx.Txid + time.Now().String())), Data: mustMarshal(tx)}
		broadcastToPeers(ui.PM, msg)
		return
	}
	http.Error(w, "failed to add tx", 400)
}
