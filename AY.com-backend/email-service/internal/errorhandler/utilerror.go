package errorhandler

import "errors"

var (
	ErrEnvNotFound        = errors.New("env file not found")
	ErrValueNotFoundInEnv = errors.New("value not in env")
	ErrDBConnection       = errors.New("db can not connect")
	ErrInvalidCredentials = errors.New("credentials invalid")
)
