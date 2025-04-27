package config

import (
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
