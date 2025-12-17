package logger

import (
	"log"

	"go.uber.org/zap"
)

var Logger *zap.Logger

// InitLogger initializes the zap logger
func InitLogger() {
	var err error
	Logger, err = zap.NewProduction()
	if err != nil {
		log.Fatalf("Failed to initialize zap logger: %v", err)
	}
}

// SyncLogger flushes any buffered log entries
func SyncLogger() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}
