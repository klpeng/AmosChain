// chain.go
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"sort"
    "strconv"
	"strings"

	"go.etcd.io/bbolt"
)

// encodeHeightKey 把区块高度编码成 8 字节大端序
func encodeHeightKey(h int) []byte {
    buf := make([]byte, 8)
    binary.BigEndian.PutUint64(buf, uint64(h))
    return buf
}

// decodeHeightKey 把 key 解码成 int
func decodeHeightKey(k []byte) int {
    return int(binary.BigEndian.Uint64(k))
}

// decodeKeyToHeight: 兼容二进制 key(8 bytes big-endian) 和旧的 ascii decimal key
func decodeKeyToHeight(k []byte) (int, error) {
    if len(k) == 8 {
        return decodeHeightKey(k), nil
    }
    // 尝试 ascii decimal
    if len(k) == 0 {
        return 0, fmt.Errorf("empty key")
    }
    // 直接用 strconv.Atoi 避免 fmt.Sscanf 的二义性
    if h, err := strconv.Atoi(string(k)); err == nil {
        return h, nil
    }
    return 0, fmt.Errorf("unknown key format")
}



// Block and ChainStore types are now defined in types.go

// OpenChainStore: 确保所有需要的 bucket 都创建
func OpenChainStore(db *bbolt.DB) *ChainStore {
    // 在一次 Update 中创建所有 bucket，保证一致性
    err := db.Update(func(tx *bbolt.Tx) error {
        if _, e := tx.CreateBucketIfNotExists([]byte("blocks")); e != nil {
            return e
        }
        if _, e := tx.CreateBucketIfNotExists([]byte("utxo")); e != nil {
            return e
        }
        if _, e := tx.CreateBucketIfNotExists([]byte("stats")); e != nil {
            return e
        }
        return nil
    })
    if err != nil {
        log.Fatalf("OpenChainStore: create buckets failed: %v", err)
    }
    return &ChainStore{db: db}
}

// 辅助：在给定 tx（事务）内获取最后一个区块（返回 height, *Block, error）
// 注意：这个函数必须在已经拿到 tx 的上下文里使用（不单独建立事务）
func (c *ChainStore) getLastBlockInTx(tx *bbolt.Tx) (int, *Block, error) {
    b := tx.Bucket([]byte("blocks"))
    if b == nil {
        return 0, nil, fmt.Errorf("blocks bucket missing")
    }
    cur := b.Cursor()
    k, v := cur.Last()
    if k == nil {
        return 0, nil, nil // no blocks
    }

    // 尝试解析 key（支持混合格式）；若解析失败则往前回溯直到找到可解析的 key 或结束
    height, err := decodeKeyToHeight(k)
    for err != nil {
        k, v = cur.Prev()
        if k == nil {
            return 0, nil, nil
        }
        height, err = decodeKeyToHeight(k)
    }

    blk := &Block{}
    if err := json.Unmarshal(v, blk); err != nil {
        return 0, nil, fmt.Errorf("unmarshal last block: %v", err)
    }
    return height, blk, nil
}



// InitGenesis: 在单个事务中确保所有 bucket 已存在并写入创世块
func (c *ChainStore) InitGenesis() error {
    // 先检查是否已有高度（用 View 快速检查）
    h, _ := c.GetHeight()
    if h != 0 {
        return nil
    }

    coinbase := &Tx{
        Txid:   "0000000000000000000000000000000000000000",
        Inputs: []TxInput{},
        Outs: []TxOutput{
            {
                To:    "AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF",
                Value: INITIAL_REWARD,
            },
        },
        Fee: 0,
    }

    genesis := &Block{
        Index:     1,
        Timestamp: nowUnix(),
        PrevHash:  strings.Repeat("0", 64),
        Txs:       []*Tx{coinbase},
        Nonce:     0,
    }
    genesis.Hash = genesis.ComputeBlockHash()

    return c.db.Update(func(tx *bbolt.Tx) error {
        // 确保所有 bucket 存在
        blocksBucket, err := tx.CreateBucketIfNotExists([]byte("blocks"))
        if err != nil {
            return err
        }
        if _, err := tx.CreateBucketIfNotExists([]byte("utxo")); err != nil {
            return err
        }
        statsBucket, err := tx.CreateBucketIfNotExists([]byte("stats"))
        if err != nil {
            return err
        }

        // 存 block
        data, err := json.Marshal(genesis)
        if err != nil {
            return err
        }
        if err := blocksBucket.Put(encodeHeightKey(genesis.Index), data); err != nil {
            return err
        }

        // utxo: 将 coinbase 输出写入，txid 作为 key
        utxoBucket := tx.Bucket([]byte("utxo"))
        for _, out := range coinbase.Outs {
            od, _ := json.Marshal(out)
            if err := utxoBucket.Put([]byte(coinbase.Txid), od); err != nil {
                return err
            }
        }

        // stats: totalIssued
        buf := make([]byte, 8)
        binary.BigEndian.PutUint64(buf, coinbase.Outs[0].Value)
        if err := statsBucket.Put([]byte("totalIssued"), buf); err != nil {
            return err
        }

        return nil
    })
}

// GetHash 获取指定高度区块的哈希
func (c *ChainStore) GetHash(height int) string {
    var hash string
    c.db.View(func(tx *bbolt.Tx) error {
        b := tx.Bucket([]byte("blocks"))
        if b == nil {
            return nil
        }

        // 优先二进制 key
        v := b.Get(encodeHeightKey(height))
        if v == nil {
            // 回退尝试旧的 string key
            v = b.Get([]byte(strconv.Itoa(height)))
        }
        if v != nil {
            var blk Block
            json.Unmarshal(v, &blk)
            hash = blk.Hash
        }
        return nil
    })
    return hash
}


// AddBlockAtomic: 在单个写事务内完成所有读取/校验/写入（避免在 tx 内调用外部的 GetHeight/GetHash）
func (c *ChainStore) AddBlockAtomic(block *Block) error {
    maxRetries := 3
    var lastErr error

    for i := 0; i < maxRetries; i++ {
        err := c.db.Update(func(tx *bbolt.Tx) error {
            // 准备 buckets（CreateBucketIfNotExists 保证存在）
            blocksBucket, err := tx.CreateBucketIfNotExists([]byte("blocks"))
            if err != nil {
                return fmt.Errorf("create blocks bucket failed: %v", err)
            }
            statsBucket, err := tx.CreateBucketIfNotExists([]byte("stats"))
            if err != nil {
                return fmt.Errorf("create stats bucket failed: %v", err)
            }
            utxoBucket, err := tx.CreateBucketIfNotExists([]byte("utxo"))
            if err != nil {
                return fmt.Errorf("create utxo bucket failed: %v", err)
            }

            // 在同一 tx 内获取当前高度和最后块
            currentHeight, lastBlk, err := c.getLastBlockInTx(tx)
            if err != nil {
                return err
            }
            // 如果链为空（只可能在创世之前），currentHeight==0, lastBlk==nil
            var currentHash string
            if lastBlk != nil {
                currentHash = lastBlk.Hash
            } else {
                currentHash = strings.Repeat("0", 64)
            }

            // Validate block index
            if block.Index != currentHeight+1 {
                return fmt.Errorf("block index mismatch: expected %d, got %d", currentHeight+1, block.Index)
            }

            // Validate prev hash
            prevHashBytes, err := HexToHash(block.PrevHash)
            currentHashBytes, err2 := HexToHash(currentHash)
            if err != nil || err2 != nil || !bytes.Equal(prevHashBytes, currentHashBytes) {
                return fmt.Errorf("previous hash mismatch")
            }

            // Basic tx checks (coinbase must exist)
            if len(block.Txs) == 0 {
                return fmt.Errorf("block must contain at least one transaction")
            }
            coinbase := block.Txs[0]
            if len(coinbase.Inputs) != 1 ||
                coinbase.Inputs[0].Txid != "00000000000000000000000000000000" ||
                coinbase.Inputs[0].Idx != -1 ||
                len(coinbase.Inputs[0].Signature) != 0 {
                return fmt.Errorf("first transaction must be coinbase")
            }

            // Validate and apply non-coinbase txs to utxoBucket
            for _, txObj := range block.Txs[1:] {
                for _, input := range txObj.Inputs {
                    if utxoBucket.Get([]byte(input.Txid)) == nil {
                        return fmt.Errorf("input %s not found in UTXO", input.Txid)
                    }
                }
                // delete spent inputs
                for _, input := range txObj.Inputs {
                    if err := utxoBucket.Delete([]byte(input.Txid)); err != nil {
                        return err
                    }
                }
                // add outputs
                for _, output := range txObj.Outs {
                    od, _ := json.Marshal(output)
                    if err := utxoBucket.Put([]byte(txObj.Txid), od); err != nil {
                        return err
                    }
                }
            }

            // add coinbase outputs to utxo
            for _, out := range coinbase.Outs {
                od, _ := json.Marshal(out)
                if err := utxoBucket.Put([]byte(coinbase.Txid), od); err != nil {
                    return err
                }
            }

            // store block
            data, err := json.Marshal(block)
            if err != nil {
                return err
            }
            
            if err := blocksBucket.Put(encodeHeightKey(block.Index), data); err != nil {
                return err
            }

            // update stats.totalIssued (注意：如果你把 totalIssued 放到 miner 层维护，也可以在这里跳过)
            currentTotal := uint64(0)
            if v := statsBucket.Get([]byte("totalIssued")); v != nil {
                currentTotal = binary.BigEndian.Uint64(v)
            }
            currentTotal += coinbase.Outs[0].Value
            buf := make([]byte, 8)
            binary.BigEndian.PutUint64(buf, currentTotal)
            if err := statsBucket.Put([]byte("totalIssued"), buf); err != nil {
                return err
            }

            return nil
        })

        if err == nil {
            // 成功提交
            LogMiner("AddBlockAtomic: committed block #%d", block.Index)
            return nil
        }
        lastErr = err
    }

    return fmt.Errorf("AddBlockAtomic failed after retries: %v", lastErr)
}

// GetTotalIssued returns the total coins issued
func (c *ChainStore) GetTotalIssued() uint64 {
	var total uint64
	c.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("stats"))
		if b == nil {
			return nil
		}
		if v := b.Get([]byte("totalIssued")); v != nil {
			total = binary.BigEndian.Uint64(v)
		}
		return nil
	})
	return total
}

// Get current height
func (c *ChainStore) GetHeight() (int, error) {
    var h int
    err := c.db.View(func(tx *bbolt.Tx) error {
        b := tx.Bucket([]byte("blocks"))
        if b == nil {
            h = 0
            return nil
        }
        cur := b.Cursor()
        k, _ := cur.Last()
        if k == nil {
            h = 0
            return nil
        }
        // 先尝试直接解析最后一个 key
        if hh, err := decodeKeyToHeight(k); err == nil {
            h = hh
            return nil
        }
        // 否则回溯查找第一个可解析的 key（向前找）
        for k, _ = cur.Prev(); k != nil; k, _ = cur.Prev() {
            if hh, err := decodeKeyToHeight(k); err == nil {
                h = hh
                return nil
            }
        }
        // 没找到任何可解析 key，认为空链
        h = 0
        return nil
    })
    if err != nil {
        return 0, fmt.Errorf("failed to get height: %v", err)
    }
    return h, nil
}


// Export all blocks
func (c *ChainStore) ExportAll() ([]*Block, error) {
    blocksMap := make(map[int]*Block)
    err := c.db.View(func(tx *bbolt.Tx) error {
        b := tx.Bucket([]byte("blocks"))
        if b == nil {
            return nil
        }
        cur := b.Cursor()
        for k, v := cur.First(); k != nil; k, v = cur.Next() {
            h, err := decodeKeyToHeight(k)
            if err != nil {
                // 非数值 key（或未知格式）跳过
                continue
            }
            var blk Block
            if err := json.Unmarshal(v, &blk); err != nil {
                continue
            }
            blocksMap[h] = &blk
        }
        return nil
    })
    if err != nil {
        return nil, err
    }

    if len(blocksMap) == 0 {
        return []*Block{}, nil
    }

    heights := make([]int, 0, len(blocksMap))
    for hh := range blocksMap {
        heights = append(heights, hh)
    }
    sort.Ints(heights)
    res := make([]*Block, 0, len(heights))
    for _, hh := range heights {
        res = append(res, blocksMap[hh])
    }
    return res, nil
}


// Get transaction by ID
func (c *ChainStore) GetTx(txid string) (*Tx, error) {
	var foundTx *Tx
	err := c.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("blocks"))
		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var blk Block
			if err := json.Unmarshal(v, &blk); err != nil {
				return err
			}
			for _, t := range blk.Txs {
				if t.Txid == txid {
					foundTx = t
					return nil
				}
			}
		}
		return nil
	})
	return foundTx, err
}

// Get block by height
func (c *ChainStore) GetBlockByHeight(height int) (*Block, error) {
    var block *Block
    err := c.db.View(func(tx *bbolt.Tx) error {
        b := tx.Bucket([]byte("blocks"))
        if b == nil {
            ErrorLogger.Println("blocks bucket not found")
            return fmt.Errorf("blocks bucket not found")
        }
        // 先二进制 key
        v := b.Get(encodeHeightKey(height))
        if v == nil {
            // 回退旧 string key
            v = b.Get([]byte(strconv.Itoa(height)))
        }
        if v == nil {
            ErrorLogger.Printf("block %d not found in bucket", height)
            return nil
        }
        block = &Block{}
        if err := json.Unmarshal(v, block); err != nil {
            ErrorLogger.Printf("failed to unmarshal block %d: %v", height, err)
            return err
        }
        return nil
    })
    return block, err
}


// Get block by hash
func (c *ChainStore) GetBlockByHash(hash string) (*Block, error) {
	var block *Block
	err := c.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("blocks"))
		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var blk Block
			if err := json.Unmarshal(v, &blk); err != nil {
				return err
			}
			if blk.Hash == hash {
				block = &blk
				return nil
			}
		}
		return nil
	})
	return block, err
}

// Get transactions by address
func (c *ChainStore) GetTxsByAddress(addr string) ([]*Tx, error) {
	var txs []*Tx
	err := c.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte("blocks"))
		c := b.Cursor()
		for k, v := c.First(); k != nil; k, v = c.Next() {
			var blk Block
			json.Unmarshal(v, &blk)
			for _, t := range blk.Txs {
				for _, in := range t.Inputs {
					if in.Txid == addr {
						txs = append(txs, t)
						break
					}
				}
				for _, out := range t.Outs {
					if out.To == addr {
						txs = append(txs, t)
						break
					}
				}
			}
		}
		return nil
	})
	return txs, err
}

// Import blocks
func (c *ChainStore) ImportFrom(blocks []*Block) error {
	for _, blk := range blocks {
		if err := c.AddBlockAtomic(blk); err != nil {
			log.Println("import block error:", err)
			return err
		}
	}
	return nil
}
