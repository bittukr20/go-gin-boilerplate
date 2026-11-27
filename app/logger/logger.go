// logger/logger.go
package logger

import (
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

func InitLogger() {
	// Get log level from environment variable
	logLevel := os.Getenv("LOG_LEVEL")

	// Default log level is Info
	atomicLevel := zap.NewAtomicLevelAt(zap.InfoLevel)

	// Parse log level from environment variable
	if logLevel != "" {
		if strings.ToLower(logLevel) == "debug" {
			atomicLevel = zap.NewAtomicLevelAt(zap.DebugLevel)
		} else if strings.ToLower(logLevel) == "info" {
			atomicLevel = zap.NewAtomicLevelAt(zap.InfoLevel)
		} else if strings.ToLower(logLevel) == "warn" {
			atomicLevel = zap.NewAtomicLevelAt(zap.WarnLevel)
		} else if strings.ToLower(logLevel) == "error" {
			atomicLevel = zap.NewAtomicLevelAt(zap.ErrorLevel)
		} else if strings.ToLower(logLevel) == "fatal" {
			atomicLevel = zap.NewAtomicLevelAt(zap.FatalLevel)
		} else if strings.ToLower(logLevel) == "panic" {
			atomicLevel = zap.NewAtomicLevelAt(zap.PanicLevel)
		}
	}

	jsonEcoderConfig := zap.NewProductionEncoderConfig()

	jsonEcoderConfig.MessageKey = "message"

	jsonEncoder := zapcore.NewJSONEncoder(jsonEcoderConfig)

	// Configuring zapcore with both encoders
	core := zapcore.NewTee(
		zapcore.NewCore(jsonEncoder, zapcore.AddSync(zapcore.Lock(os.Stdout)), atomicLevel),
		// zapcore.NewCore(consoleEncoder, zapcore.AddSync(zapcore.Lock(os.Stdout)), zap.DebugLevel),
	)

	// Creating the logger
	Log = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
}
