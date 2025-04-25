package util

import (
	"os"

	"com.AY.com/internal/errorhandler"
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
