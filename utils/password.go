package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword menghasilkan hash dari plain password menggunakan bcrypt
func HashPassword(password string) (string, error) {
	// bcrypt.DefaultCost = 10 (cukup aman untuk kebanyakan kasus)
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword membandingkan plain password dengan hashed password
func CheckPassword(password, hashed string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password))
	return err == nil
}
