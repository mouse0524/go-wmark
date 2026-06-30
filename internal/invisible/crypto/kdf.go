package crypto

import (
	"crypto/sha256"

	"golang.org/x/crypto/pbkdf2"
)

const (
	PBKDF2Iterations = 100000
)

// DeriveKey 用 PBKDF2-HMAC-SHA256 从密码派生密钥
func DeriveKey(password string, salt []byte, keyLen int) ([]byte, error) {
	key := pbkdf2.Key([]byte(password), salt, PBKDF2Iterations, keyLen, sha256.New)
	return key, nil
}
