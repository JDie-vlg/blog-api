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

// HashPassword хеширует пароль используя bcrypt
func HashPassword(password string) (string, error) {
	// TODO: Реализовать хеширование пароля
	// Шаги:
	// 1. Проверить что пароль не пустой
	// 2. Использовать bcrypt для хеширования
	// 3. Выбрать подходящий cost factor (например, 10-12)
	// 4. Вернуть хешированный пароль как строку
	//
	// Подсказка: используйте golang.org/x/crypto/bcrypt

	if password == "" {
		return "", ErrEmptyPassword
	}

	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword проверяет соответствие пароля и его хеша
func CheckPassword(password, hash string) bool {
	// TODO: Реализовать проверку пароля
	// Шаги:
	// 1. Сравнить пароль с хешом используя bcrypt
	// 2. Вернуть true если пароль совпадает, false если нет
	// 3. При ошибке вернуть false
	//
	// Подсказка: bcrypt.CompareHashAndPassword
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return false
	}

	return true
}

// ValidatePasswordStrength проверяет надежность пароля
func ValidatePasswordStrength(password string) error {
	// TODO: Реализовать проверку надежности пароля
	// Требования:
	// - Минимум 6 символов
	// - Опционально: содержит буквы и цифры
	// - Опционально: содержит заглавные и строчные буквы
	//
	// Вернуть соответствующую ошибку или nil

	if len(password) < 6 {
		return ErrPasswordTooShort
	}

	passDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	if !passDigit {
		return fmt.Errorf("The password must contain at least one digit.")
	}

	passUpper := regexp.MustCompile(`[A-Za-z0-9]`).MatchString(password)
	if !passUpper {
		return fmt.Errorf("The password must contain at least one uppercase letter.")
	}

	passSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password)
	if !passSpecial {
		return fmt.Errorf("The password must contain at least one special characters.")
	}

	return nil
}

// GenerateRandomPassword генерирует случайный пароль (опциональное задание)
func GenerateRandomPassword(length int) (string, error) {
	// TODO: Реализовать генерацию случайного пароля
	// Шаги:
	// 1. Создать набор допустимых символов
	// 2. Сгенерировать случайную последовательность заданной длины
	// 3. Вернуть пароль как строку
	//
	// Подсказка: используйте crypto/rand для криптографически стойкой генерации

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
