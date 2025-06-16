package util

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"

	"github.com/RyeT7/WEB-RU-242/internal/errorhandler"
	"github.com/joho/godotenv"
)

func Getenv(value string) (string, error) {
	val, ok := os.LookupEnv(value)

	if !ok {
		return val, errorhandler.ErrValueNotFoundInEnv
	} else {
		return val, nil
	}
}

func CheckEnvFile() error {
	dr := "../.env"

	err := godotenv.Load(dr)
	if err != nil {
		return errorhandler.ErrEnvNotFound
	}
	return nil
}

// Encryption utilities for sensitive data

func EncryptData(plaintext string, key string) (string, error) {
	if len(key) != 32 {
		return "", errors.New("key must be 32 characters long")
	}

	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func DecryptData(ciphertext string, key string) (string, error) {
	if len(key) != 32 {
		return "", errors.New("key must be 32 characters long")
	}

	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
