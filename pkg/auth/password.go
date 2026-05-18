package auth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmptyPassword    = errors.New("password cannot be empty")
	ErrPasswordTooShort = errors.New("password is too short")
)

func HashPassword(password string) (string, error) {

	if password == "" {
		return "", ErrEmptyPassword
	}

	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(password, hash string) bool {

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return false
	}

	return true
}

func ValidatePasswordStrength(password string) error {

	if len(password) < 6 {
		return ErrPasswordTooShort
	}

	passDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	if !passDigit {
		return fmt.Errorf("The password must contain at least one digit.")
	}

	passUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	if !passUpper {
		return fmt.Errorf("The password must contain at least one uppercase letter.")
	}

	passSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password)
	if !passSpecial {
		return fmt.Errorf("The password must contain at least one special characters.")
	}

	return nil
}

func GenerateRandomPassword(length int) (string, error) {

	if length <= 0 {
		return "", nil
	}

	var chars strings.Builder

	if chars.Len() == 0 {
		chars.WriteString("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	}

	charset := chars.String()
	charsetLen := big.NewInt(int64(len(charset)))

	password := make([]byte, length)
	for i := 0; i < length; i++ {
		random, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		password[i] = charset[random.Int64()]
	}

	return string(password), nil
}
