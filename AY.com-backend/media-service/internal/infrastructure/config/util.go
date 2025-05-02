package config

import (
	"log"
	"os"

	"github.com/RyeT7/WEB-RU-242/media-service/internal/errorhandler"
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

func Getenverr(value string) string {
	val, ok := os.LookupEnv(value)

	if !ok {
		return val
	} else {
		log.Fatal(errorhandler.ErrValueNotFoundInEnv)
		return val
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
