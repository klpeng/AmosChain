package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

// TestGenAndStoreKey 测试生成并存储密钥
func TestGenAndStoreKey(t *testing.T) {
	// 确保密钥目录存在
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	pass := "TestP@ssw0rd123!"
	
	// 生成密钥
	filename, priv, err := GenAndStoreKey(pass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	
	// 验证文件名
	if filename == "" {
		t.Error("Filename should not be empty")
	}
	
	// 验证文件存在
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		t.Error("Key file should exist")
	}
	
	// 验证私钥有效
	if priv == nil {
		t.Error("Private key should not be nil")
	}
	
	// 验证地址格式
	addr := ASAddress(priv.PublicKey)
	if len(addr) != 42 {
		t.Errorf("Expected address length 42, got %d", len(addr))
	}
	if addr[:2] != "AS" {
		t.Errorf("Address should start with AS, got %s", addr[:2])
	}
	
	// 清理
	os.Remove(filename)
}

// TestGenAndStoreKey_WeakPassword 测试弱密码拒绝
func TestGenAndStoreKey_WeakPassword(t *testing.T) {
	weakPasswords := []string{
		"short",           // 太短
		"alllowercase123!", // 无大写
		"ALLUPPERCASE123!", // 无小写
		"NoSpecial123",     // 无特殊字符
		"NoNumbers!",       // 无数字
	}
	
	for _, pass := range weakPasswords {
		_, _, err := GenAndStoreKey(pass)
		if err == nil {
			t.Errorf("Expected error for weak password: %s", pass)
			// 清理可能生成的文件
			os.Remove(filepath.Join(KEYSTORE_DIR, "*.json"))
		}
	}
}

// TestLoadPrivKeyFromFile 测试从文件加载私钥
func TestLoadPrivKeyFromFile(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	pass := "TestP@ssw0rd123!"
	filename, originalPriv, err := GenAndStoreKey(pass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	defer os.Remove(filename)
	
	// 加载私钥
	loadedPriv, err := LoadPrivKeyFromFile(filename, pass)
	if err != nil {
		t.Fatalf("LoadPrivKeyFromFile failed: %v", err)
	}
	
	// 验证私钥匹配
	if loadedPriv.D.Cmp(originalPriv.D) != 0 {
		t.Error("Loaded private key should match original")
	}
}

// TestLoadPrivKeyFromFile_WrongPassword 测试错误密码
func TestLoadPrivKeyFromFile_WrongPassword(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	pass := "TestP@ssw0rd123!"
	filename, _, err := GenAndStoreKey(pass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	defer os.Remove(filename)
	
	// 使用错误密码加载
	_, err = LoadPrivKeyFromFile(filename, "WrongPassword123!")
	if err == nil {
		t.Error("LoadPrivKeyFromFile should fail with wrong password")
	}
}

// TestListKeys 测试列出密钥
func TestListKeys(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	// 获取初始列表
	initialKeys, err := ListKeys()
	if err != nil {
		t.Fatalf("ListKeys failed: %v", err)
	}
	
	// 生成新密钥
	pass := "TestP@ssw0rd123!"
	filename, _, err := GenAndStoreKey(pass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	defer os.Remove(filename)
	
	// 再次列出
	keys, err := ListKeys()
	if err != nil {
		t.Fatalf("ListKeys failed: %v", err)
	}
	
	// 验证数量增加
	if len(keys) != len(initialKeys)+1 {
		t.Errorf("Expected %d keys, got %d", len(initialKeys)+1, len(keys))
	}
}

// TestExportKey 测试导出私钥
func TestExportKey(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	pass := "TestP@ssw0rd123!"
	filename, originalPriv, err := GenAndStoreKey(pass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	defer os.Remove(filename)
	
	// 导出私钥
	exportedHex, err := ExportKey(filename, pass)
	if err != nil {
		t.Fatalf("ExportKey failed: %v", err)
	}
	
	// 验证导出格式
	if exportedHex == "" {
		t.Error("Exported key should not be empty")
	}
	
	// 验证可以解析
	exportedPriv, err := crypto.HexToECDSA(exportedHex)
	if err != nil {
		t.Fatalf("Failed to parse exported key: %v", err)
	}
	
	// 验证私钥匹配
	if exportedPriv.D.Cmp(originalPriv.D) != 0 {
		t.Error("Exported private key should match original")
	}
}

// TestExportKey_WrongPassword 测试导出时错误密码
func TestExportKey_WrongPassword(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	pass := "TestP@ssw0rd123!"
	filename, _, err := GenAndStoreKey(pass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	defer os.Remove(filename)
	
	// 使用错误密码导出
	_, err = ExportKey(filename, "WrongPassword123!")
	if err == nil {
		t.Error("ExportKey should fail with wrong password")
	}
}

// TestDeleteKey 测试删除密钥
func TestDeleteKey(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	pass := "TestP@ssw0rd123!"
	filename, _, err := GenAndStoreKey(pass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	
	// 验证文件存在
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		t.Fatal("Key file should exist before deletion")
	}
	
	// 删除
	err = DeleteKey(filename)
	if err != nil {
		t.Fatalf("DeleteKey failed: %v", err)
	}
	
	// 验证文件不存在
	if _, err := os.Stat(filename); !os.IsNotExist(err) {
		t.Error("Key file should be deleted")
	}
}

// TestDeleteKey_NonExistent 测试删除不存在的密钥
func TestDeleteKey_NonExistent(t *testing.T) {
	err := DeleteKey("non_existent_file.json")
	if err == nil {
		t.Error("DeleteKey should fail for non-existent file")
	}
}

// TestChangePassword 测试修改密码
func TestChangePassword(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	oldPass := "OldP@ssw0rd123!"
	newPass := "NewP@ssw0rd456!"
	
	filename, originalPriv, err := GenAndStoreKey(oldPass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	defer os.Remove(filename)
	
	// 修改密码
	err = ChangePassword(filename, oldPass, newPass)
	if err != nil {
		t.Fatalf("ChangePassword failed: %v", err)
	}
	
	// 验证旧密码失效
	_, err = LoadPrivKeyFromFile(filename, oldPass)
	if err == nil {
		t.Error("Old password should not work after change")
	}
	
	// 验证新密码有效
	loadedPriv, err := LoadPrivKeyFromFile(filename, newPass)
	if err != nil {
		t.Fatalf("LoadPrivKeyFromFile with new password failed: %v", err)
	}
	
	// 验证私钥不变
	if loadedPriv.D.Cmp(originalPriv.D) != 0 {
		t.Error("Private key should not change after password change")
	}
}

// TestChangePassword_WrongOldPassword 测试错误的旧密码
func TestChangePassword_WrongOldPassword(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	pass := "TestP@ssw0rd123!"
	filename, _, err := GenAndStoreKey(pass)
	if err != nil {
		t.Fatalf("GenAndStoreKey failed: %v", err)
	}
	defer os.Remove(filename)
	
	// 使用错误旧密码修改
	err = ChangePassword(filename, "WrongOldPassword123!", "NewP@ssw0rd456!")
	if err == nil {
		t.Error("ChangePassword should fail with wrong old password")
	}
}

// TestImportRawKey 测试导入原始私钥
func TestImportRawKey(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	// 生成原始私钥文件
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}
	
	rawFile := filepath.Join(KEYSTORE_DIR, "raw_test_key.hex")
	privHex := crypto.FromECDSA(priv)
	if err := os.WriteFile(rawFile, privHex, 0600); err != nil {
		t.Fatalf("Failed to write raw key file: %v", err)
	}
	defer os.Remove(rawFile)
	
	// 导入
	pass := "TestP@ssw0rd123!"
	filename, err := ImportRawKey(rawFile, pass)
	if err != nil {
		t.Fatalf("ImportRawKey failed: %v", err)
	}
	defer os.Remove(filename)
	
	// 验证导入成功
	loadedPriv, err := LoadPrivKeyFromFile(filename, pass)
	if err != nil {
		t.Fatalf("LoadPrivKeyFromFile failed: %v", err)
	}
	
	// 验证私钥匹配
	if loadedPriv.D.Cmp(priv.D) != 0 {
		t.Error("Imported private key should match original")
	}
}

// TestImportRawKey_InvalidFile 测试导入无效文件
func TestImportRawKey_InvalidFile(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	// 创建无效的十六进制文件
	rawFile := filepath.Join(KEYSTORE_DIR, "invalid.hex")
	if err := os.WriteFile(rawFile, []byte("invalid_hex_data"), 0600); err != nil {
		t.Fatalf("Failed to write invalid file: %v", err)
	}
	defer os.Remove(rawFile)
	
	// 导入应失败
	_, err := ImportRawKey(rawFile, "TestP@ssw0rd123!")
	if err == nil {
		t.Error("ImportRawKey should fail for invalid hex data")
	}
}

// TestImportRawKey_NonExistentFile 测试导入不存在的文件
func TestImportRawKey_NonExistentFile(t *testing.T) {
	if err := ensureKeystoreDir(); err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	_, err := ImportRawKey("non_existent_file.hex", "TestP@ssw0rd123!")
	if err == nil {
		t.Error("ImportRawKey should fail for non-existent file")
	}
}

// TestEncryptPrivKey 测试私钥加密
func TestEncryptPrivKey(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}
	
	privBytes := crypto.FromECDSA(priv)
	pass := "TestP@ssw0rd123!"
	
	// 加密
	cryptoJSON, err := encryptPrivKey(privBytes, pass)
	if err != nil {
		t.Fatalf("encryptPrivKey failed: %v", err)
	}
	
	// 验证加密结果
	if cryptoJSON.Cipher != "aes-256-gcm" {
		t.Errorf("Expected cipher aes-256-gcm, got %s", cryptoJSON.Cipher)
	}
	if cryptoJSON.KDF != "scrypt" {
		t.Errorf("Expected KDF scrypt, got %s", cryptoJSON.KDF)
	}
	if cryptoJSON.CipherText == "" {
		t.Error("Ciphertext should not be empty")
	}
	if cryptoJSON.MAC == "" {
		t.Error("MAC should not be empty")
	}
}

// TestDecryptPrivKey 测试私钥解密
func TestDecryptPrivKey(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}
	
	privBytes := crypto.FromECDSA(priv)
	pass := "TestP@ssw0rd123!"
	
	// 加密
	cryptoJSON, err := encryptPrivKey(privBytes, pass)
	if err != nil {
		t.Fatalf("encryptPrivKey failed: %v", err)
	}
	
	// 解密
	decryptedBytes, err := decryptPrivKey(cryptoJSON, pass)
	if err != nil {
		t.Fatalf("decryptPrivKey failed: %v", err)
	}
	
	// 验证解密结果
	if !bytes.Equal(privBytes, decryptedBytes) {
		t.Error("Decrypted bytes should match original")
	}
}

// TestDecryptPrivKey_WrongPassword 测试错误密码解密
func TestDecryptPrivKey_WrongPassword(t *testing.T) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate key: %v", err)
	}
	
	privBytes := crypto.FromECDSA(priv)
	pass := "TestP@ssw0rd123!"
	
	// 加密
	cryptoJSON, err := encryptPrivKey(privBytes, pass)
	if err != nil {
		t.Fatalf("encryptPrivKey failed: %v", err)
	}
	
	// 使用错误密码解密
	_, err = decryptPrivKey(cryptoJSON, "WrongPassword123!")
	if err == nil {
		t.Error("decryptPrivKey should fail with wrong password")
	}
}

// TestIsPasswordComplex 测试密码复杂度检查
func TestIsPasswordComplex(t *testing.T) {
	validPasswords := []string{
		"TestP@ss123",
		"Str0ng!Pass",
		"Abc123!@#",
	}
	
	invalidPasswords := []string{
		"short",
		"alllowercase1!",
		"ALLUPPERCASE1!",
		"NoSpecial123",
		"NoNumbers!@#",
		"",
	}
	
	for _, pass := range validPasswords {
		if !isPasswordComplex(pass) {
			t.Errorf("Expected valid password: %s", pass)
		}
	}
	
	for _, pass := range invalidPasswords {
		if isPasswordComplex(pass) {
			t.Errorf("Expected invalid password: %s", pass)
		}
	}
}

// TestRandBytes 测试随机字节生成
func TestRandBytes(t *testing.T) {
	// 生成随机字节
	bytes1 := randBytes(32)
	bytes2 := randBytes(32)
	
	// 验证长度
	if len(bytes1) != 32 {
		t.Errorf("Expected 32 bytes, got %d", len(bytes1))
	}
	if len(bytes2) != 32 {
		t.Errorf("Expected 32 bytes, got %d", len(bytes2))
	}
	
	// 验证随机性 (几乎不可能相同)
	if bytes.Equal(bytes1, bytes2) {
		t.Error("Random bytes should be different")
	}
}

// TestEnsureKeystoreDir 测试确保密钥目录存在
func TestEnsureKeystoreDir(t *testing.T) {
	// 首次调用应成功
	err := ensureKeystoreDir()
	if err != nil {
		t.Fatalf("ensureKeystoreDir failed: %v", err)
	}
	
	// 验证目录存在
	info, err := os.Stat(KEYSTORE_DIR)
	if err != nil {
		t.Fatalf("Keystore directory should exist: %v", err)
	}
	if !info.IsDir() {
		t.Error("Keystore should be a directory")
	}
	
	// 再次调用应成功 (目录已存在)
	err = ensureKeystoreDir()
	if err != nil {
		t.Fatalf("ensureKeystoreDir should succeed for existing directory: %v", err)
	}
}
