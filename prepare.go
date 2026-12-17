package logsdk

import (
	"context"
	"runtime/debug"
	"sync/atomic"

	errorsdk "github.com/PycMono/go-error-sdk"
)

type loggerHolder struct {
	logger Logger
}

// 默认logger
var defaultLogger atomic.Pointer[loggerHolder]

func init() {
	defaultLogger.Store(&loggerHolder{logger: NewLogrus(Options{
		Module:       "demo",
		ToFieldsFunc: DefaultToFieldsFunc,
	})})
}

// SetLogger 设置logger
func SetLogger(logger Logger) {
	if logger == nil {
		return
	}
	defaultLogger.Store(&loggerHolder{logger: logger})
}

// Debug logs a message at level Debug on the standard logger
func Debug(ctx context.Context, message string, fields ...Fields) {
	logger := defaultLogger.Load().logger
	logger.Debug(ctx, message, fields...)
}

// Error logs a message at level Error on the standard logger
func Error(ctx context.Context, message string, fields ...Fields) {
	logger := defaultLogger.Load().logger
	logger.Error(ctx, message, fields...)
}

// Info logs a message at level Info on the standard logger
func Info(ctx context.Context, message string, fields ...Fields) {
	logger := defaultLogger.Load().logger
	logger.Info(ctx, message, fields...)
}

// Warn logs a message at level Warning on the standard logger
func Warn(ctx context.Context, message string, fields ...Fields) {
	logger := defaultLogger.Load().logger
	logger.Warn(ctx, message, fields...)
}

// Fatal logs a message at level Fatal on the standard logger then the process will exit with status set to 1
func Fatal(ctx context.Context, message string, fields ...Fields) {
	logger := defaultLogger.Load().logger
	logger.Fatal(ctx, message, fields...)
}

// Panic panic 日志，调用此方法后会触发panic捕获并且打印日志，外部无需再次捕获Panic 若未触发Panic不会打印日志
func Panic(ctx context.Context) {
	if err := recover(); err != nil {
		er := errorsdk.NewSysError(errorsdk.CodeUnknown, "应用触发Panic: %+v").Params(err)
		logger := defaultLogger.Load().logger
		logger.Panic(ctx, "应用触发Panic", Err(er), Any("stack", debug.Stack()))
	}
}
