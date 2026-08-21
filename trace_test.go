package logsdk

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func testTraceContext() (context.Context, trace.SpanContext) {
	tid := trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	sid := trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8}
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    tid,
		SpanID:     sid,
		TraceFlags: trace.FlagsSampled,
	})
	return trace.ContextWithSpanContext(context.Background(), sc), sc
}

func TestTraceFieldsInjectsValidSpanContext(t *testing.T) {
	ctx, sc := testTraceContext()

	got := TraceFields(ctx, Fields{"key": "value"})

	if got[TraceIDKey] != sc.TraceID().String() {
		t.Fatalf("trace_id = %v, want %s", got[TraceIDKey], sc.TraceID())
	}
	if got[SpanIDKey] != sc.SpanID().String() {
		t.Fatalf("span_id = %v, want %s", got[SpanIDKey], sc.SpanID())
	}
	if got["key"] != "value" {
		t.Fatalf("existing field changed: %#v", got)
	}
}

func TestTraceFieldsLeavesInvalidContextUnchanged(t *testing.T) {
	fields := Fields{"key": "value"}

	got := TraceFields(context.Background(), fields)

	if _, ok := got[TraceIDKey]; ok {
		t.Fatalf("invalid context injected trace_id: %#v", got)
	}
	if _, ok := got[SpanIDKey]; ok {
		t.Fatalf("invalid context injected span_id: %#v", got)
	}
}

func TestTraceFieldsAllocatesNilFields(t *testing.T) {
	ctx, sc := testTraceContext()

	got := TraceFields(ctx, nil)

	if got == nil {
		t.Fatal("TraceFields returned nil for a valid SpanContext")
	}
	if got[TraceIDKey] != sc.TraceID().String() || got[SpanIDKey] != sc.SpanID().String() {
		t.Fatalf("unexpected fields: %#v", got)
	}
}
