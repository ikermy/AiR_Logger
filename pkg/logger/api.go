package logger

import (
	"context"
	"os"
)

// --- публичные методы ---
func Infoln(args ...interface{}) {
	if currentLogLevel <= INFO {
		logMessage("[INFO]", 2, args...)
	}
}

func Info(format string, args ...interface{}) {
	if currentLogLevel <= INFO {
		logMessagef(format, "[INFO]", 2, args...)
	}
}

func Error(format string, args ...interface{}) {
	if currentLogLevel <= ERROR {
		logMessagef(format, "[ERROR]", 2, args...)
	}
}

func Warn(format string, args ...interface{}) {
	if currentLogLevel <= WARNING {
		logMessagef(format, "[WARNING]", 2, args...)
	}
}

func Debug(format string, args ...interface{}) {
	if currentLogLevel <= DEBUG {
		logMessagef(format, "[DEBUG]", 2, args...)
	}
}

// --- методы с корреляцией трассировки ---
//
// InfoCtx/WarnCtx/ErrorCtx/DebugCtx добавляют trace_id/span_id активного
// OTel-спана из ctx. Без активного спана вывод не меняется.

func InfoCtx(ctx context.Context, format string, args ...interface{}) {
	if currentLogLevel <= INFO {
		logMessagefCtx(ctx, format, "[INFO]", 2, args...)
	}
}

func ErrorCtx(ctx context.Context, format string, args ...interface{}) {
	if currentLogLevel <= ERROR {
		logMessagefCtx(ctx, format, "[ERROR]", 2, args...)
	}
}

func WarnCtx(ctx context.Context, format string, args ...interface{}) {
	if currentLogLevel <= WARNING {
		logMessagefCtx(ctx, format, "[WARNING]", 2, args...)
	}
}

func DebugCtx(ctx context.Context, format string, args ...interface{}) {
	if currentLogLevel <= DEBUG {
		logMessagefCtx(ctx, format, "[DEBUG]", 2, args...)
	}
}

func Fatal(args ...interface{}) {
	logMessage("[FATAL]", 2, args...)
	os.Exit(1)
}

func Fatalf(format string, args ...interface{}) {
	logMessagef(format, "[FATAL]", 2, args...)
	os.Exit(1)
}
