package config

import (
	"fmt"
	"log"
	"os"

	"github.com/RyeT7/WEB-RU-242/internal/errorhandler"
	"github.com/joho/godotenv"
)

func Getenv(value string) (string, error) {
	val, ok := os.LookupEnv(value)

	if !ok {
		return val, fmt.Errorf("%s %v", value, errorhandler.ErrValueNotFoundInEnv)
	} else {
		return val, nil
	}
}

func Getenverr(value string) string {
	val, ok := os.LookupEnv(value)

	if !ok {
		log.Fatalf("%s %v", value, errorhandler.ErrValueNotFoundInEnv)
		return val
	} else {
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
