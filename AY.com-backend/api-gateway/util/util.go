package util

import (
	"errors"
	"os"
)

func Getenv(value string) (string, error) {
	val, ok := os.LookupEnv(value)

	if !ok {
		return val, errors.New("env value not found")
	} else {
		return val, nil
	}
}
