// main.go
package main

import (
	"bufio"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"flag"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"go.etcd.io/bbolt"
	//"golang.org/x/term"
)

// ---------------- 配置与日志 ----------------
var (
	DB_FILE         = getEnv("AMOSCHAIN_DB_FILE", "datamoschain.db")
	LISTEN_ADDR     = getEnv("AMOSCHAIN_LISTEN_ADDR", ":10000")
	WORKERS			= getEnvInt("AMOSCHAIN_WORKERS", 4)
	DEFAULT_DIFF    = 1280000
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		var i int
		_, err := fmt.Sscanf(v, "%d", &i)
		if err == nil {
			return i
		}
	}
	return def
}

// ---------------- 密码输入 ----------------
func promptPassword(prompt string) string {
	fmt.Print(prompt)

	reader := bufio.NewReader(os.Stdin)
	pass, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("读取密码失败，请重试")
		return ""
	}
	pass = strings.TrimSpace(pass)
	if pass == "" {
		fmt.Println("密码不能为空")
		return ""
	}
	return pass
}

// ---------------- Utilities ----------------
func nowUnix() int64 { return time.Now().Unix() }
func mustMarshal(v interface{}) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// ASAddress returns an address string with "AS" prefix
func ASAddress(pubKey ecdsa.PublicKey) string {
	addr := crypto.PubkeyToAddress(pubKey).Hex() // 原始 0x开头
	return "AS" + addr[2:]
}

// ASTxid returns a txid string with "AS" prefix
func ASTxid(txid string) string {
	if len(txid) > 2 && txid[:2] == "0x" {
		return "AS" + txid[2:]
	}
	return txid
}

// ASHash returns a hex string with "AS" prefix from raw bytes
func ASHash(b []byte) string {
	return "AS" + hex.EncodeToString(b)
}

// HashBytes returns bytes from a hash string
func HashBytes(hashStr string) []byte {
	if strings.HasPrefix(hashStr, "AS") {
		b, _ := hex.DecodeString(hashStr[2:])
		return b
	}
	b, _ := hex.DecodeString(hashStr)
	return b
}

// loadSeeds 从多种来源读取 seed 列表，优先级：flag > env > config file > defaults
func loadSeeds() []string {
    // 1) 命令行 flag
    seedsFlag := flag.String("seeds", "", "comma-separated bootstrap peers (host:port)")
    flag.Parse()
    if *seedsFlag != "" {
        return normalizeAndFilterSeeds(strings.Split(*seedsFlag, ","), "10000")
    }

    // 2) 环境变量 AMOSCHAIN_SEEDS
    if v := os.Getenv("AMOSCHAIN_SEEDS"); v != "" {
        return normalizeAndFilterSeeds(strings.Split(v, ","), "10000")
    }

    // 3) 配置文件 (优先用户配置目录，再 /etc)
    // 尝试 ~/.config/amoschain/config.json 然后 /etc/amoschain/config.json
    paths := []string{
        filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "amoschain", "config.json"),
        filepath.Join(os.Getenv("HOME"), ".config", "amoschain", "config.json"),
        "/etc/amoschain/config.json",
    }
    for _, p := range paths {
        if p == "" {
            continue
        }
        if seeds := readSeedsFromConfigFile(p); len(seeds) > 0 {
            return normalizeAndFilterSeeds(seeds, "10000")
        }
    }

    // 4) 内置默认（最后兜底）
    return []string{"192.168.31.101：10000"}
}

// readSeedsFromConfigFile 读取一个简单的 JSON 配置文件，格式如:
// {"seeds": ["seed1:10000","seed2:10000"]}
func readSeedsFromConfigFile(path string) []string {
    b, err := os.ReadFile(path)
    if err != nil {
        return nil
    }
    var cfg struct {
        Seeds []string `json:"seeds"`
    }
    if err := json.Unmarshal(b, &cfg); err != nil {
        return nil
    }
    return cfg.Seeds
}

// normalizeAndFilterSeeds 标准化、校验、去重、限制数量
func normalizeAndFilterSeeds(raw []string, defaultPort string) []string {
    m := make(map[string]struct{})
    out := make([]string, 0, len(raw))
    const maxSeeds = 50

    for _, s := range raw {
        s = strings.TrimSpace(s)
        if s == "" {
            continue
        }
        // 如果没有端口，补默认端口
        if _, _, err := net.SplitHostPort(s); err != nil {
            // 可能是 "host"（无端口）或者 IPv6 without brackets，简单处理：
            // 如果包含 ':' 且看起来是 IPv6，则需要用 [ipv6]:port 形式 — 我们这里略作简单处理：
            if strings.Count(s, ":") >= 2 {
                // 假设是 IPv6 without port -> 不处理端口，跳过（用户应填写带端口）
                // 也可以包裹: s = "["+s+"]:"+defaultPort
                s = "[" + s + "]:" + defaultPort
            } else {
                s = net.JoinHostPort(s, defaultPort)
            }
        }

        // 再次校验
        host, port, err := net.SplitHostPort(s)
        if err != nil || host == "" || port == "" {
            continue
        }

        // 基本去重
        if _, ok := m[s]; ok {
            continue
        }
        m[s] = struct{}{}
        out = append(out, s)

        if len(out) >= maxSeeds {
            break
        }
    }
    return out
}

// ---------------- Global variables ----------------
var (
	db      *bbolt.DB
	chain   *ChainStore
	utxo    *UTXOSet
	mempool *Mempool
	pm      *PeerManager
	miner   *Miner
)

// ...existing code...

// ---------------- Main ----------------
func main() {
	initLoggers()
	var err error
	
	// 命令行参数
	envWorkers := getEnvInt("AMOSCHAIN_WORKERS", 4)
	workersFlag := flag.Int("workers", envWorkers, "number of mining threads")
	flag.Parse()
	WORKERS = *workersFlag
	if WORKERS < 1 {
		WORKERS = 1
	} else if WORKERS > 128 {
		WORKERS = 128
	}
	LogInfo("Using %d mining threads", WORKERS)
	
	db, err = bbolt.Open(DB_FILE, 0600, &bbolt.Options{Timeout: 30 * time.Second})
	if err != nil {
		LogError("Failed to open database: %s", err)
		panic(err)
	}
	LogInfo("Database opened successfully")
	defer db.Close()

	// Initialize chain & UTXO with detailed logging
	chain = OpenChainStore(db)
	LogInfo("Attempting genesis block initialization...")

	// Initialize genesis block with detailed logging
	h, err := chain.GetHeight()
	if err != nil {
		LogError("Failed to get blockchain height: %v", err)
		return
	}
	LogInfo("Current blockchain height: %d", h)
	if h == 0 {
		LogInfo("Initializing genesis block...")
		genErr := chain.InitGenesis()
		if genErr != nil {
			LogError("Genesis block initialization failed: %v", genErr)
		} else {
			LogInfo("Genesis block initialized successfully")
		}
	} else {
		LogInfo("Blockchain already initialized (height: %d)", h)
	}

	utxo = OpenUTXO(db)

	// Initialize mempool
	mempool = NewMempool()
	defer mempool.Stop()

	// Initialize peer manager
	pm := GetPeerManager()
	LogInfo("P2P server started successfully on %s", LISTEN_ADDR)
	go func() {
		if err := startP2P(LISTEN_ADDR, pm, nil /* 或传入你自定义的 onMsg 回调 */); err != nil {
			LogError("startP2P failed:", err)
		}
	}()

	// Start P2P 加载种子节点,生产环境开启
	//seeds := loadSeeds()
	//for _, s := range seeds {
	//	go connectPeerLoop(s, pm)
	//}

	// Initialize miner (workers + difficulty)
	miner = NewMiner(chain, utxo, mempool, WORKERS, DEFAULT_DIFF)

	// Ensure keystore dir exists
	if err := ensureKeystoreDir(); err != nil {
		LogError("keystore dir error: %s", err)
		os.Exit(1)
	}

	// Start Web UI
	LogInfo("Starting Web UI Server on :8080 ...")
	fmt.Print("> ")
	go func() {
		if err := StartWebUI(":8080", chain, mempool, pm, miner); err != nil {
			LogError("Web UI failed: %s", err)
		}
	}()

	reader := bufio.NewReader(os.Stdin)
	first := true
	for {
		if !first {
			fmt.Print("> ")
		}
		first = false
		line, err := reader.ReadString('\n')
		if err != nil {
			LogError("读取命令失败: %s", err)
			fmt.Println("读取命令失败，请重试")
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		switch parts[0] {
		case "help":
			fmt.Println("=== Key Management ===")
			fmt.Println("genkey                      - Generate new keypair")
			fmt.Println("importkey <file>            - Import raw private key")
			fmt.Println("change-pass <keyfile>       - Change key password")
			fmt.Println("listkeys                    - List all keys")
			fmt.Println("exportkey <keyfile>         - Export private key")
			fmt.Println("deletekey <keyfile>         - Delete key")
			fmt.Println("getpubkey <keyfile>         - Show public key and address")

			fmt.Println("\n=== Blockchain Operations ===")
			fmt.Println("mine <start/stop> <keyfile> - Start/stop mining")
			fmt.Println("chain                       - Show blockchain height")
			fmt.Println("getblock <height|hash>      - Get block info")
			fmt.Println("exportchain <file>          - Export blockchain")
			fmt.Println("importchain <file>          - Import blockchain")
			fmt.Println("rebuild-utxo                - Rebuild UTXO set")

			fmt.Println("\n=== Transaction Operations ===")
			fmt.Println("send <keyfile> <to> <amount> - Send transaction")
			fmt.Println("gettx <txid>                - Get transaction info")
			fmt.Println("listtxs <address>           - List transactions for address")
			fmt.Println("balance <address>           - Check address balance")
			fmt.Println("mempool                     - Show mempool transactions")

			fmt.Println("\n=== Network Operations ===")
			fmt.Println("peers                       - List connected peers")
			fmt.Println("connect <addr>              - Connect to peer")
			fmt.Println("gossip <tx|block> <file>    - Broadcast file content to network")

			fmt.Println("\n=== System Commands ===")
			fmt.Println("exit                        - Exit program")
			fmt.Println("help                        - Show this help")

		case "genkey":
			pass := promptPassword("pass: ")
			if pass == "" {
				continue
			}
			fname, privKey, err := GenAndStoreKey(pass)
			if err != nil {
				fmt.Println("生成密钥失败:", err)
			} else {
				asAddr := ASAddress(privKey.PublicKey) // 用公钥生成 ASAddress
				fmt.Println("saved:", fname, "addr:", asAddr)
			}

		case "importkey":
			if len(parts) < 2 {
				fmt.Println("usage: importkey <rawfile>")
				continue
			}
			pass := promptPassword("new pass: ")
			if pass == "" {
				continue
			}
			fname, err := ImportRawKey(parts[1], pass)
			if err != nil {
				LogError("导入密钥失败: %s", err)
				fmt.Println("导入密钥失败:", err)
			} else {
				fmt.Println("imported:", fname)
			}

		case "change-pass":
			if len(parts) < 2 {
				fmt.Println("usage: change-pass <keyfile>")
				continue
			}
			oldPass := promptPassword("old: ")
			newPass := promptPassword("new: ")
			if oldPass == "" || newPass == "" {
				continue
			}
			if err := ChangePassword(parts[1], oldPass, newPass); err != nil {
				LogError("修改密码失败: %s", err)
				fmt.Println("修改密码失败:", err)
			} else {
				fmt.Println("password changed")
			}

		case "listkeys":
			keys, err := ListKeys()
			if err != nil {
				fmt.Println("error:", err)
				continue
			}
			for _, k := range keys {
				fmt.Println(k)
			}

		case "exportkey":
			if len(parts) < 2 {
				fmt.Println("usage: exportkey <keyfile>")
				continue
			}
			pass := promptPassword("pass: ")
			if pass == "" {
				continue
			}
			privHex, err := ExportKey(parts[1], pass)
			if err != nil {
				LogError("导出密钥失败: %s", err)
				fmt.Println("导出密钥失败:", err)
			} else {
				fmt.Println("private key:", privHex)
			}

		case "deletekey":
			if len(parts) < 2 {
				fmt.Println("usage: deletekey <keyfile>")
				continue
			}
			if err := DeleteKey(parts[1]); err != nil {
				fmt.Println("error:", err)
			} else {
				fmt.Println("deleted")
			}

		case "send":
			if len(parts) < 4 {
				fmt.Println("usage: send <keyfile> <toaddr> <amount>")
				continue
			}
			keyfile := parts[1]
			toAddr := parts[2]
			amount, err := strconv.ParseUint(parts[3], 10, 64)
			if err != nil {
				LogError("金额解析失败: %s", err)
				fmt.Println("金额格式错误")
				continue
			}
			pass := promptPassword("pass: ")
			if pass == "" {
				continue
			}
			priv, err := LoadPrivKeyFromFile(keyfile, pass)
			if err != nil {
				LogError("加载密钥失败: %s", err)
				fmt.Println("加载密钥失败:", err)
				continue
			}
			fromAddr := ASAddress(priv.PublicKey)
			tx := CreateTx(fromAddr, toAddr, amount, priv, utxo)
			if tx == nil {
				LogError("交易创建失败:余额不足或参数错误")
				fmt.Println("交易创建失败:余额不足或参数错误")
				continue
			}
			if mempool.Add(tx, func(t *Tx) bool { return VerifyTx(t, utxo, mempool) }) {
				fmt.Println("tx added:", ASTxid(tx.Txid))
				broadcastToPeers(pm, Message{Type: "tx", ID: ASTxid(tx.Txid), Data: mustMarshal(tx)})
			}

		case "mine":
			if len(parts) < 3 {
				fmt.Println("usage: mine <start/stop> <reward-keyfile>")
				continue
			}
			action := parts[1]
			rewardFile := parts[2]
			pass := promptPassword("pass: ")
			if pass == "" {
				continue
			}
			priv, err := LoadPrivKeyFromFile(rewardFile, pass)
			if err != nil {
				LogError("加载挖矿密钥失败: %s", err)
				fmt.Println("加载挖矿密钥失败:", err)
				continue
			}
			rewardAddr := ASAddress(priv.PublicKey)
			if action == "start" {
				LogInfo("Starting miner with reward address: %s", rewardAddr)
				miner.Start(rewardAddr)
				LogInfo("Miner started successfully")
			} else {
				miner.Stop()
				LogInfo("Miner stopped")
			}

		case "mempool":
			for _, t := range mempool.Snapshot() {
				fmt.Printf("%s fee=%d\n", ASTxid(t.Txid), t.Fee)
			}

		case "chain":
			h, _ := chain.GetHeight()
			fmt.Println("height", h)

		case "exportchain":
			if len(parts) < 2 {
				fmt.Println("usage: exportchain <file>")
				continue
			}
			blocks, _ := chain.ExportAll()
			data, _ := json.MarshalIndent(blocks, "", "  ")
			os.WriteFile(parts[1], data, 0644)
			fmt.Println("exported")

		case "importchain":
			if len(parts) < 2 {
				fmt.Println("usage: importchain <file>")
				continue
			}
			data, _ := os.ReadFile(parts[1])
			var blocks []*Block
			if err := json.Unmarshal(data, &blocks); err != nil {
				fmt.Println("read error:", err)
				continue
			}
			if err := chain.ImportFrom(blocks); err != nil {
				fmt.Println("import error:", err)
				continue
			}
			if err := RebuildUTXOFromChain(db, chain, utxo); err != nil {
				fmt.Println("rebuild utxo error:", err)
			} else {
				fmt.Println("imported and rebuilt utxo")
			}

		case "rebuild-utxo":
			if err := RebuildUTXOFromChain(db, chain, utxo); err != nil {
				fmt.Println("error:", err)
			} else {
				fmt.Println("ok")
			}

		case "getpubkey":
			if len(parts) < 2 {
				fmt.Println("usage: getpubkey <keyfile>")
				continue
			}
			pass := promptPassword("pass: ")
			if pass == "" {
				continue
			}
			priv, err := LoadPrivKeyFromFile(parts[1], pass)
			if err != nil {
				LogError("获取公钥失败: %s", err)
				fmt.Println("获取公钥失败:", err)
			} else {
				fmt.Println("public key:", hex.EncodeToString(crypto.FromECDSAPub(&priv.PublicKey)))
				fmt.Println("address:", ASAddress(priv.PublicKey))
			}

		case "balance":
			if len(parts) < 2 {
				fmt.Println("usage: balance <address>")
				continue
			}
			balance := utxo.GetBalance(parts[1])
			fmt.Println("balance:", balance)

		case "gettx":
			if len(parts) < 2 {
				fmt.Println("usage: gettx <txid>")
				continue
			}
			tx, err := chain.GetTx(parts[1])
			if err != nil {
				fmt.Println("error:", err)
			} else if tx == nil {
				fmt.Println("tx not found")
			} else {
				data, _ := json.MarshalIndent(tx, "", "  ")
				fmt.Println(string(data))
			}

		case "getblock":
			if len(parts) < 2 {
				fmt.Println("usage: getblock <height|hash>")
				continue
			}
			height, err := strconv.Atoi(parts[1])
			var block *Block
			if err == nil {
				// Search by height
				block, err = chain.GetBlockByHeight(height)
			} else {
				// Search by hash
				block, err = chain.GetBlockByHash(parts[1])
			}
			if err != nil {
				fmt.Println("error:", err)
			} else if block == nil {
				fmt.Println("block not found")
			} else {
				data, _ := json.MarshalIndent(block, "", "  ")
				fmt.Println(string(data))
			}

		case "listtxs":
			if len(parts) < 2 {
				fmt.Println("usage: listtxs <address>")
				continue
			}
			txs, err := chain.GetTxsByAddress(parts[1])
			if err != nil {
				fmt.Println("error:", err)
			} else if len(txs) == 0 {
				fmt.Println("no transactions found")
			} else {
				for _, tx := range txs {
					data, _ := json.MarshalIndent(tx, "", "  ")
					fmt.Println(string(data))
				}
			}
		case "peers":
			ps := pm.ListPeers()
			if len(ps) == 0 {
				fmt.Println("no peers connected")
			} else {
				for _, p := range ps {
					fmt.Println(p)
				}
			}

		case "connect":
			if len(parts) < 2 {
				fmt.Println("usage: connect <addr>")
				continue
			}
			addr := parts[1]
			go connectPeerLoop(addr, pm)
			fmt.Println("connecting to", addr)

		case "gossip":
			if len(parts) < 3 {
				fmt.Println("usage: gossip <tx|block> <file>")
				continue
			}
			fileData, err := os.ReadFile(parts[2])
			if err != nil {
				fmt.Println("read file error:", err)
				continue
			}

			switch parts[1] {
			case "tx":
				var tx Tx
				if err := json.Unmarshal(fileData, &tx); err != nil {
					fmt.Println("parse tx error:", err)
					continue
				}
				msg := Message{
					Type: "tx",
					ID:   tx.Txid,
					Data: fileData,
				}
				broadcastToPeers(pm, msg)
				fmt.Println("tx broadcasted:", tx.Txid)

			case "block":
				var block Block
				if err := json.Unmarshal(fileData, &block); err != nil {
					fmt.Println("parse block error:", err)
					continue
				}
				msg := Message{
					Type: "block",
					ID:   sha256Hex(HashBytes(block.Hash)),
					Data: fileData,
				}
				broadcastToPeers(pm, msg)
				fmt.Println("block broadcasted:", block.Index)

			default:
				fmt.Println("invalid type, use 'tx' or 'block'")
			}

		case "exit":
			miner.Stop()
			mempool.Stop()
			fmt.Println("bye")
			return

		default:
			fmt.Println("unknown command")
		}
	}
}

// ---------------- Helper ----------------
func sha256Hex(data []byte) string {
	h := crypto.Keccak256Hash(data)
	return h.Hex()
}

func CreateTx(from, to string, amount uint64, priv *ecdsa.PrivateKey, utxo *UTXOSet) *Tx {
	utxo.mu.RLock()
	defer utxo.mu.RUnlock()

	var selectedTxid string
	var selectedIdx int
	var selectedVal uint64
	found := false

	// 遍历 UTXO 找到第一个足够的输出
	for txid, outs := range utxo.utxos {
		for idx, out := range outs {
			if out != nil && out.To == from && out.Value >= amount {
				selectedTxid = txid
				selectedIdx = idx
				selectedVal = out.Value
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	if !found {
		LogError("创建交易失败: 余额不足")
		return nil
	}

	input := TxInput{
		Txid:      selectedTxid,
		Idx:       selectedIdx,
		PubKey:    crypto.FromECDSAPub(&priv.PublicKey),
		Signature: nil,
	}

	outs := []TxOutput{
		{To: to, Value: amount},
	}
	// 如果有找零，返回给自己
	if selectedVal > amount {
		outs = append(outs, TxOutput{To: from, Value: selectedVal - amount})
	}

	tx := &Tx{
		Inputs: []TxInput{input},
		Outs:   outs,
		Fee:    0,
	}

	SignTx(tx, priv)
	return tx
}
