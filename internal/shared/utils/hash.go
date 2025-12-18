package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword gera um hash bcrypt da senha
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword verifica se a senha corresponde ao hash
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// HashPIN gera um hash bcrypt do PIN (6 dígitos)
func HashPIN(pin string) (string, error) {
	return HashPassword(pin)
}

// CheckPIN verifica se o PIN corresponde ao hash
func CheckPIN(pin, hash string) bool {
	return CheckPassword(pin, hash)
}
