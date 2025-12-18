package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Why Uber Zap?
// - Super fast structured logging (JSON format)
// - Better than fmt.Println for production apps
// - Can add context fields (requestId, userId, etc.)

var Log *zap.Logger

// InitLogger initializes the Zap logger
// Call this once at application startup
func InitLogger() error {
	// Create a production-ready logger configuration
	config := zap.NewProductionConfig()
	
	// Make logs easier to read in development
	config.Encoding = "console" // Use "json" in production
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

	// Build the logger
	logger, err := config.Build()
	if err != nil {
		return err
	}

	Log = logger
	return nil
}

// Info logs an informational message
// Example: logger.Info("User created", "userId", 123)
func Info(msg string, fields ...interface{}) {
	Log.Sugar().Infow(msg, fields...)
}

// Error logs an error message
// Example: logger.Error("Database error", "error", err)
func Error(msg string, fields ...interface{}) {
	Log.Sugar().Errorw(msg, fields...)
}

// Debug logs a debug message (for development)
func Debug(msg string, fields ...interface{}) {
	Log.Sugar().Debugw(msg, fields...)
}

// Warn logs a warning message
func Warn(msg string, fields ...interface{}) {
	Log.Sugar().Warnw(msg, fields...)
}

// Sync flushes any buffered log entries
// Call this before app shutdown
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
