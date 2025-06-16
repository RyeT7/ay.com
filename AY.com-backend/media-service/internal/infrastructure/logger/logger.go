package logger

import (
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.Logger

func InitLogger() error {
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "development"
	}

	var config zap.Config

	if strings.ToLower(env) == "production" {
		config = zap.NewProductionConfig()
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
		config.Encoding = "json"
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		config = zap.NewDevelopmentConfig()
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		config.Encoding = "console"
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel != "" {
		switch strings.ToLower(logLevel) {
		case "debug":
			config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		case "info":
			config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
		case "warn":
			config.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
		case "error":
			config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
		case "fatal":
			config.Level = zap.NewAtomicLevelAt(zap.FatalLevel)
		}
	}

	var err error
	Logger, err = config.Build()
	if err != nil {
		return err
	}

	Logger = Logger.With(
		zap.String("service", "media-service"),
		zap.String("version", "1.0.0"),
	)

	return nil
}

func GetLogger() *zap.Logger {
	if Logger == nil {
		err := InitLogger()
		if err != nil {
			Logger = zap.NewNop()
		}
	}
	return Logger
}

func Sync() {
	if Logger != nil {
		Logger.Sync()
	}
}

func Debug(msg string, fields ...zap.Field) {
	GetLogger().Debug(msg, fields...)
}

func Info(msg string, fields ...zap.Field) {
	GetLogger().Info(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	GetLogger().Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	GetLogger().Error(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	GetLogger().Fatal(msg, fields...)
}

func LogGRPCRequest(method string, userID string, fields ...zap.Field) {
	baseFields := []zap.Field{
		zap.String("grpc_method", method),
		zap.String("user_id", userID),
		zap.String("type", "grpc_request"),
	}
	allFields := append(baseFields, fields...)
	Info("gRPC request received", allFields...)
}

func LogGRPCResponse(method string, userID string, success bool, fields ...zap.Field) {
	baseFields := []zap.Field{
		zap.String("grpc_method", method),
		zap.String("user_id", userID),
		zap.Bool("success", success),
		zap.String("type", "grpc_response"),
	}
	allFields := append(baseFields, fields...)
	if success {
		Info("gRPC request completed successfully", allFields...)
	} else {
		Error("gRPC request failed", allFields...)
	}
}

func LogGRPCError(method string, userID string, err error, fields ...zap.Field) {
	baseFields := []zap.Field{
		zap.String("grpc_method", method),
		zap.String("user_id", userID),
		zap.Error(err),
		zap.String("type", "grpc_error"),
	}
	allFields := append(baseFields, fields...)
	Error("gRPC operation error", allFields...)
}
