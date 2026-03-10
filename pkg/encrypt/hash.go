package encrypt

import (
	"crypto/md5"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

// Md5 md5加密
func Md5(str []byte) string {
	h := md5.New()
	h.Write(str)
	return hex.EncodeToString(h.Sum(nil))
}

// GenPasswordHash hash加密
func GenPasswordHash(password []byte) ([]byte, error) {
	return bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
}

// ValidatePasswordHash 验证hash
func ValidatePasswordHash(Password, hashed string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(Password)); err != nil {
		return false
	}
	return true
}
