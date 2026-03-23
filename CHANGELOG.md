# Changelog

All notable changes to AmosChain will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

### Added (2026-03-09)
- **Test Suite** - 67 unit tests covering core modules
  - `chain_test.go` - Blockchain storage tests (12 tests)
  - `tx_test.go` - Transaction handling tests (13 tests)
  - `utxo_test.go` - UTXO management tests (15 tests)
  - `keystore_test.go` - Key management tests (20 tests)
  - `consensus_test.go` - Consensus validation tests (12 tests)
- **Test Documentation** - `docs/TESTING.md` testing guide
- **Test Scripts** - `run_tests.bat` for Windows test execution

### Planned
- Implement transaction fee mechanism
- Add JSON-RPC API (Ethereum-compatible)
- Implement SPV client support
- Add more Prometheus metrics
- Implement Bloom Filter for light clients
- Add block size limits
- Create desktop wallet application
- Add P2P module tests
- Add miner module tests
- Integration tests for full mining cycle

### Under Consideration
- Smart contract support (EVM)
- Cross-chain bridge
- Layer 2 scaling (state channels)
- Privacy transactions (zero-knowledge proofs)
- Governance mechanism (DAO)

---

## [1.0.0] - 2025-09-29

### Added
- **Core Blockchain**
  - Block storage with bbolt database
  - Genesis block initialization
  - Atomic block addition with retry logic
  - Block export/import functionality
  - Height-based and hash-based block queries

- **Consensus Mechanism**
  - PoW (Proof of Work) using Keccak256
  - Dynamic difficulty adjustment every 32 blocks
  - Smooth difficulty adjustment with 0.45 factor
  - Maximum 3x difficulty adjustment per cycle
  - Target block time: 120 seconds

- **Mining Engine**
  - Multi-worker CPU mining (1-128 threads)
  - Coordinator pattern for block candidate management
  - Dynamic speed limiting based on queue usage
  - Block reward halving every 100,000 blocks
  - Initial reward: 128 AMOS
  - Maximum supply: 100,000,000 AMOS

- **UTXO Management**
  - In-memory UTXO cache with persistence
  - Clone support for transaction validation
  - Balance queries by address
  - UTXO rebuild from blockchain

- **Transaction System**
  - ECDSA secp256k1 signatures
  - Transaction verification (signature, double-spend, UTXO existence)
  - Coinbase transaction support
  - Transaction pool (mempool) management

- **P2P Network**
  - TCP-based peer-to-peer communication
  - Peer discovery via seed nodes
  - Message types: ping/pong, getpeers/peers, getblocks/block, tx
  - Connection pooling for persistent connections
  - Heartbeat monitoring (30s interval)
  - Message deduplication with 10-minute TTL
  - Block synchronization from specified height

- **Key Management**
  - AES-256-GCM encryption
  - scrypt KDF (N=262144, R=8, P=1)
  - Password complexity requirements
  - Ethereum keystore v3 compatible format
  - Key import/export/change-password/delete operations

- **Web UI**
  - HTTP server on port 8080
  - RESTful API with authentication
  - Real-time dashboard (chain, mempool, peers)
  - Transaction sending interface
  - Mining control (start/stop)
  - Rate limiting (100 req/min/IP)
  - Prometheus metrics endpoint
  - TLS support (optional)
  - Request tracing and logging

- **CLI Interface**
  - Interactive command-line interface
  - Key management commands
  - Blockchain operations
  - Transaction operations
  - Network operations
  - Built-in help system

- **Logging**
  - Separate loggers for info, error, and miner
  - Console output for info/error
  - File output for miner logs (miner.log)
  - Web UI logging (webui.log)

- **Configuration**
  - Environment variable support
  - Command-line flags
  - Config file support (~/.config/amoschain/config.json)
  - Seed node configuration from multiple sources

### Technical Details

#### Dependencies
- `github.com/ethereum/go-ethereum v1.13.12` - Crypto (Keccak256, ECDSA)
- `github.com/google/uuid v1.3.0` - UUID generation
- `go.etcd.io/bbolt v1.3.7` - Embedded database
- `golang.org/x/crypto v0.17.0` - scrypt KDF
- `golang.org/x/term v0.35.0` - Terminal input

#### Database Schema
```
blocks bucket:
  key: 8-byte big-endian height
  value: Block JSON

utxo bucket:
  key: txid
  value: TxOutput JSON

stats bucket:
  key: "totalIssued"
  value: 8-byte big-endian uint64
```

#### Network Ports
- P2P: TCP 10000 (configurable)
- Web UI: TCP 8080

#### Address Format
```
AmosChain Address = "AS" + EthereumAddress[2:]
Example: AS4b3E40b400Ef2d0a58A1B7ecF01993B49A3Db3fF
```

### Known Issues
- Transaction fee mechanism not implemented (Fee field exists but unused)
- No unit tests
- P2P security needs hardening (rate limiting, blacklisting)
- Seed node hardcoded to local network address
- Some error handling inconsistent
- No SPV client support
- Limited monitoring metrics

---

## Version History

| Version | Date | Status |
|---------|------|--------|
| 1.0.0 | 2025-09-29 | Initial Release |

---

## Contributing

We welcome contributions! Please see our [Developer Guide](docs/DEVELOPER_GUIDE.md) for details.

### Reporting Issues
- Use GitHub Issues
- Include steps to reproduce
- Provide logs when applicable

### Submitting PRs
- Follow Go style guidelines
- Add tests for new features
- Update documentation
- Ensure all tests pass

---

## License

MIT License - see [LICENSE](LICENSE) file for details.

---

*Last updated: 2026-03-08*
