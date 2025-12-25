package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes password using bcrypt
// bcrypt is a one-way hashing algorithm, secure for storing passwords
// Cost factor (10) determines hash complexity (higher = more secure but slower)
func HashPassword(password string) (string, error) {
	// bcrypt.GenerateFromPassword automatically generates salt
	// Salt helps prevent rainbow table attacks
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// CheckPassword compares password with hash
// bcrypt.CompareHashAndPassword automatically extracts salt from hash and compares
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
