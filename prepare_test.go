package logsdk

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

type recordingLogger struct {
	calls atomic.Int64
}

func (l *recordingLogger) record(context.Context, string, ...Fields) {
	l.calls.Add(1)
}

func (l *recordingLogger) Debug(ctx context.Context, message string, fields ...Fields) {
	l.record(ctx, message, fields...)
}

func (l *recordingLogger) Error(ctx context.Context, message string, fields ...Fields) {
	l.record(ctx, message, fields...)
}

func (l *recordingLogger) Info(ctx context.Context, message string, fields ...Fields) {
	l.record(ctx, message, fields...)
}

func (l *recordingLogger) Warn(ctx context.Context, message string, fields ...Fields) {
	l.record(ctx, message, fields...)
}

func (l *recordingLogger) Fatal(ctx context.Context, message string, fields ...Fields) {
	l.record(ctx, message, fields...)
}

func (l *recordingLogger) Panic(ctx context.Context, message string, fields ...Fields) {
	l.record(ctx, message, fields...)
}

func TestSetLoggerNilKeepsCurrentLogger(t *testing.T) {
	logger := &recordingLogger{}
	SetLogger(logger)

	SetLogger(nil)
	Info(context.Background(), "still available")

	if got := logger.calls.Load(); got != 1 {
		t.Fatalf("current logger calls = %d, want 1", got)
	}
}

func TestSetLoggerConcurrentWithLogging(t *testing.T) {
	first := &recordingLogger{}
	second := &recordingLogger{}
	SetLogger(first)

	const iterations = 1000
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < iterations; i++ {
			if i%2 == 0 {
				SetLogger(first)
			} else {
				SetLogger(second)
			}
		}
	}()

	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < iterations; i++ {
			Info(context.Background(), "concurrent")
		}
	}()

	close(start)
	wg.Wait()

	if got := first.calls.Load() + second.calls.Load(); got != iterations {
		t.Fatalf("total logger calls = %d, want %d", got, iterations)
	}
}
