package logsdk

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestWarnUsesWarningLevel(t *testing.T) {
	l := NewLogrus(Options{Module: "test"}).(*Loggers)

	buf := bytes.NewBuffer(nil)
	l.logger.Out = buf

	l.Warn(context.Background(), "warn message", Any("k", "v"))

	logLine := buf.String()
	if !strings.Contains(logLine, `"level":"warning"`) {
		t.Fatalf("warn should emit warning level, got log: %s", logLine)
	}
}

func TestPrepareAppliesToFieldsFunc(t *testing.T) {
	l := NewLogrus(Options{
		Module: "test",
		ToFieldsFunc: func(ctx context.Context, fields Fields) Fields {
			fields["request_id"] = "request-1"
			return fields
		},
	}).(*Loggers)

	prepared := l.prepare(context.Background(), Any("k", "v"))

	if prepared["module"] != "test" {
		t.Fatalf("module missing, got: %#v", prepared["module"])
	}
	if prepared["k"] != "v" {
		t.Fatalf("field missing, got: %#v", prepared["k"])
	}
	if prepared["request_id"] != "request-1" {
		t.Fatalf("ToFieldsFunc not applied, got: %#v", prepared["request_id"])
	}
}

func TestPrepareInjectsTraceContextByDefault(t *testing.T) {
	ctx, sc := testTraceContext()
	l := NewLogrus(Options{Module: "test"}).(*Loggers)

	prepared := l.prepare(ctx)

	if prepared[TraceIDKey] != sc.TraceID().String() {
		t.Fatalf("trace_id = %v, want %s", prepared[TraceIDKey], sc.TraceID())
	}
	if prepared[SpanIDKey] != sc.SpanID().String() {
		t.Fatalf("span_id = %v, want %s", prepared[SpanIDKey], sc.SpanID())
	}
}

func TestPrepareTraceContextOverridesCustomFields(t *testing.T) {
	ctx, sc := testTraceContext()
	l := NewLogrus(Options{
		Module: "test",
		ToFieldsFunc: func(ctx context.Context, fields Fields) Fields {
			fields[TraceIDKey] = "custom-trace"
			fields[SpanIDKey] = "custom-span"
			return fields
		},
	}).(*Loggers)

	prepared := l.prepare(ctx)

	if prepared[TraceIDKey] != sc.TraceID().String() {
		t.Fatalf("trace_id = %v, want reserved value %s", prepared[TraceIDKey], sc.TraceID())
	}
	if prepared[SpanIDKey] != sc.SpanID().String() {
		t.Fatalf("span_id = %v, want reserved value %s", prepared[SpanIDKey], sc.SpanID())
	}
}

func TestPrepareDisableTraceContextPreservesCustomFields(t *testing.T) {
	ctx, _ := testTraceContext()
	l := NewLogrus(Options{
		Module:              "test",
		DisableTraceContext: true,
		ToFieldsFunc: func(ctx context.Context, fields Fields) Fields {
			fields[TraceIDKey] = "custom-trace"
			fields[SpanIDKey] = "custom-span"
			return fields
		},
	}).(*Loggers)

	prepared := l.prepare(ctx)

	if prepared[TraceIDKey] != "custom-trace" || prepared[SpanIDKey] != "custom-span" {
		t.Fatalf("custom trace fields changed while disabled: %#v", prepared)
	}
}

func TestPrepareDisableTraceContextOmitsBuiltInFields(t *testing.T) {
	ctx, _ := testTraceContext()
	l := NewLogrus(Options{
		Module:              "test",
		DisableTraceContext: true,
	}).(*Loggers)

	prepared := l.prepare(ctx)

	if _, ok := prepared[TraceIDKey]; ok {
		t.Fatalf("trace_id injected while disabled: %#v", prepared)
	}
	if _, ok := prepared[SpanIDKey]; ok {
		t.Fatalf("span_id injected while disabled: %#v", prepared)
	}
}

func TestPrepareInvalidTraceContextRemovesReservedFields(t *testing.T) {
	l := NewLogrus(Options{
		Module: "test",
		ToFieldsFunc: func(ctx context.Context, fields Fields) Fields {
			fields[SpanIDKey] = "forged-span"
			return fields
		},
	}).(*Loggers)

	prepared := l.prepare(context.Background(), Fields{TraceIDKey: "forged-trace"})

	if _, ok := prepared[TraceIDKey]; ok {
		t.Fatalf("forged trace_id survived without a valid SpanContext: %#v", prepared)
	}
	if _, ok := prepared[SpanIDKey]; ok {
		t.Fatalf("forged span_id survived without a valid SpanContext: %#v", prepared)
	}
}
