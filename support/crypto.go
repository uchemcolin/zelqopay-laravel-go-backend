// OTP and token helpers hash secrets before they touch the database.
package support

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
)

// SHA256Hex returns the hex SHA-256 of value. Used to store OTP codes and API tokens hashed.
func SHA256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// RandomToken returns a 32-byte hex token. Callers store only the hash.
func RandomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// RandomOTP returns a six-digit code. Callers store only the hash.
func RandomOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// Reference returns a unique public reference with the given prefix.
func Reference(prefix string) (string, error) {
	token, err := RandomToken()
	if err != nil {
		return "", err
	}
	return prefix + "_" + token[:16], nil
}
