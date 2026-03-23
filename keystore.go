package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/google/uuid"
	"golang.org/x/crypto/scrypt"
)

const (
	KEYSTORE_DIR = "keystore"
	SCRYPT_N     = 262144
	SCRYPT_R     = 8
	SCRYPT_P     = 1
	SCRYPT_DKLEN = 32
)

// JSON keystore structure
type CryptoJSON struct {
	Cipher       string `json:"cipher"`
	CipherText   string `json:"ciphertext"`
	CipherParams struct {
		IV string `json:"iv"`
	} `json:"cipherparams"`
	KDF       string `json:"kdf"`
	KDFParams struct {
		N     int    `json:"n"`
		R     int    `json:"r"`
		P     int    `json:"p"`
		DkLen int    `json:"dklen"`
		Salt  string `json:"salt"`
	} `json:"kdfparams"`
	MAC string `json:"mac"`
}

type KeyFileJSON struct {
	Address string     `json:"address"`
	ID      string     `json:"id"`
	Version int        `json:"version"`
	Crypto  CryptoJSON `json:"crypto"`
}

// ---------------- Utility ----------------
func randBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

func ensureKeystoreDir() error {
	return os.MkdirAll(KEYSTORE_DIR, 0700)
}

// 密码复杂度检查
func isPasswordComplex(pass string) bool {
	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	for _, c := range pass {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasNumber = true
		case strings.ContainsRune("!@#$%^&*.-+/", c):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasNumber && hasSpecial
}

// ---------------- Encrypt / Decrypt ----------------
func encryptPrivKey(priv []byte, pass string) (*CryptoJSON, error) {
	if len(pass) < 8 {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}
	if !isPasswordComplex(pass) {
		return nil, fmt.Errorf("password must contain uppercase, lowercase, number and special character")
	}

	salt := randBytes(32)
	iv := randBytes(16)

	// 密钥派生（加密和解密保持一致）
	dk, err := scrypt.Key([]byte(pass), salt, SCRYPT_N, SCRYPT_R, SCRYPT_P, SCRYPT_DKLEN)
	if err != nil {
		return nil, fmt.Errorf("key derivation failed: %v", err)
	}

	block, err := aes.NewCipher(dk[:32])
	if err != nil {
		return nil, fmt.Errorf("cipher creation failed: %v", err)
	}

	aesgcm, err := cipher.NewGCMWithNonceSize(block, 16)
	if err != nil {
		return nil, fmt.Errorf("GCM mode failed: %v", err)
	}

	cipherText := aesgcm.Seal(nil, iv, priv, nil)

	macBytes := sha256.Sum256(append(dk[16:32], cipherText...))

	cj := &CryptoJSON{
		Cipher:     "aes-256-gcm",
		CipherText: hex.EncodeToString(cipherText),
		MAC:        hex.EncodeToString(macBytes[:]),
		KDF:        "scrypt",
	}
	cj.CipherParams.IV = hex.EncodeToString(iv)
	cj.KDFParams.N = SCRYPT_N
	cj.KDFParams.R = SCRYPT_R
	cj.KDFParams.P = SCRYPT_P
	cj.KDFParams.DkLen = SCRYPT_DKLEN
	cj.KDFParams.Salt = hex.EncodeToString(salt)

	return cj, nil
}

func decryptPrivKey(cj *CryptoJSON, pass string) ([]byte, error) {
	salt, err := hex.DecodeString(cj.KDFParams.Salt)
	if err != nil || len(salt) != 32 {
		return nil, errors.New("invalid salt format")
	}

	iv, err := hex.DecodeString(cj.CipherParams.IV)
	if err != nil || len(iv) != 16 {
		return nil, errors.New("invalid IV format")
	}

	ct, err := hex.DecodeString(cj.CipherText)
	if err != nil {
		return nil, errors.New("invalid ciphertext format")
	}

	dk, err := scrypt.Key([]byte(pass), salt, cj.KDFParams.N, cj.KDFParams.R, cj.KDFParams.P, cj.KDFParams.DkLen)
	if err != nil {
		return nil, fmt.Errorf("key derivation failed: %v", err)
	}

	expectedMAC := sha256.Sum256(append(dk[16:32], ct...))
	macBytes, _ := hex.DecodeString(cj.MAC)
	if !bytes.Equal(expectedMAC[:], macBytes) {
		return nil, errors.New("invalid password or file corrupted (MAC mismatch)")
	}

	block, err := aes.NewCipher(dk[:32])
	if err != nil {
		return nil, fmt.Errorf("cipher initialization failed: %v", err)
	}

	aesgcm, err := cipher.NewGCMWithNonceSize(block, 16)
	if err != nil {
		return nil, fmt.Errorf("GCM mode initialization failed: %v", err)
	}

	priv, err := aesgcm.Open(nil, iv, ct, nil)
	if err != nil {
		return nil, fmt.Errorf("decryption failed: %v", err)
	}

	if len(priv) != 32 {
		return nil, errors.New("invalid private key length")
	}

	return priv, nil
}


// ---------------- Public Functions ----------------
func ImportRawKey(rawFile, pass string) (string, error) {
	data, err := os.ReadFile(rawFile)
	if err != nil {
		return "", err
	}
	priv, err := crypto.HexToECDSA(string(bytes.TrimSpace(data)))
	if err != nil {
		return "", err
	}
	privBytes := crypto.FromECDSA(priv)
	addr := crypto.PubkeyToAddress(priv.PublicKey).Hex()
	id := uuid.New().String()

	cj, err := encryptPrivKey(privBytes, pass)
	if err != nil {
		return "", err
	}

	kf := KeyFileJSON{
		Address: addr,
		ID:      id,
		Version: 3,
		Crypto:  *cj,
	}

	filename := filepath.Join(KEYSTORE_DIR, fmt.Sprintf("UTC--%s--%s.json", time.Now().UTC().Format("2006-01-02T15-04-05"), addr[2:10]))
	data, _ = json.MarshalIndent(kf, "", "  ")
	if err := os.WriteFile(filename, data, 0600); err != nil {
		return "", err
	}
	return filename, nil
}

func GenAndStoreKey(pass string) (string, *ecdsa.PrivateKey, error) {
    if err := ensureKeystoreDir(); err != nil {
        return "", nil, err
    }

    priv, err := crypto.GenerateKey()
    if err != nil {
        return "", nil, err
    }

    privBytes := crypto.FromECDSA(priv)
    addr := crypto.PubkeyToAddress(priv.PublicKey).Hex()
    id := uuid.New().String()

    cj, err := encryptPrivKey(privBytes, pass)
    if err != nil {
        return "", nil, err
    }

    kf := KeyFileJSON{
        Address: addr,
        ID:      id,
        Version: 3,
        Crypto:  *cj,
    }

    filename := filepath.Join(KEYSTORE_DIR, fmt.Sprintf("UTC--%s--%s.json",
        time.Now().UTC().Format("2006-01-02T15-04-05"), addr[2:10]))
    data, _ := json.MarshalIndent(kf, "", "  ")
    if err := os.WriteFile(filename, data, 0600); err != nil {
        return "", nil, err
    }

    return filename, priv, nil
}


func LoadPrivKeyFromFile(file, pass string) (*ecdsa.PrivateKey, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var kf KeyFileJSON
	if err := json.Unmarshal(data, &kf); err != nil {
		return nil, err
	}
	privBytes, err := decryptPrivKey(&kf.Crypto, pass)
	if err != nil {
		return nil, err
	}
	priv, err := crypto.ToECDSA(privBytes)
	if err != nil {
		return nil, err
	}
	return priv, nil
}

func ListKeys() ([]string, error) {
	if err := ensureKeystoreDir(); err != nil {
		return nil, err
	}
	files, err := os.ReadDir(KEYSTORE_DIR)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, f := range files {
		names = append(names, f.Name())
	}
	return names, nil
}

func ExportKey(fname, pass string) (string, error) {
	priv, err := LoadPrivKeyFromFile(fname, pass)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(crypto.FromECDSA(priv)), nil
}

func DeleteKey(fname string) error {
	return os.Remove(filepath.Join(KEYSTORE_DIR, fname))
}

func ChangePassword(fname, oldPass, newPass string) error {
	priv, err := LoadPrivKeyFromFile(fname, oldPass)
	if err != nil {
		return err
	}
	privBytes := crypto.FromECDSA(priv)
	cj, err := encryptPrivKey(privBytes, newPass)
	if err != nil {
		return err
	}

	data := KeyFileJSON{
		Version: 3,
		Crypto:  *cj,
		Address: crypto.PubkeyToAddress(priv.PublicKey).Hex(),
		ID:      uuid.New().String(),
	}
	content, _ := json.MarshalIndent(data, "", "  ")
	return os.WriteFile(fname, content, 0600)
}
