package logger

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func withCapturedLog(t *testing.T, fn func()) string {
	t.Helper()

	prevWriter := generalWriter
	prevLevel := currentLogLevel
	prevCaller := currentUseCaller

	var buf bytes.Buffer
	generalWriter = &buf
	currentLogLevel = DEBUG
	currentUseCaller = false

	defer func() {
		generalWriter = prevWriter
		currentLogLevel = prevLevel
		currentUseCaller = prevCaller
	}()

	fn()
	return buf.String()
}

func TestInfoCtxIncludesTraceIDs(t *testing.T) {
	traceID, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	if err != nil {
		t.Fatalf("trace id: %v", err)
	}
	spanID, err := trace.SpanIDFromHex("0102030405060708")
	if err != nil {
		t.Fatalf("span id: %v", err)
	}
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)

	out := withCapturedLog(t, func() {
		InfoCtx(ctx, "hello %d", 1)
	})

	want := "[trace=0102030405060708090a0b0c0d0e0f10 span=0102030405060708]"
	if !strings.Contains(out, want) {
		t.Fatalf("log does not contain %q:\n%s", want, out)
	}
}

func TestInfoCtxWithoutSpan(t *testing.T) {
	out := withCapturedLog(t, func() {
		InfoCtx(context.Background(), "no span")
	})
	if strings.Contains(out, "[trace=") {
		t.Fatalf("unexpected trace prefix:\n%s", out)
	}
}

func TestFormattedUint64NotTreatedAsUserID(t *testing.T) {
	out := withCapturedLog(t, func() {
		Info("model_id=%d", uint64(41))
	})
	if strings.Contains(out, "[USER:") {
		t.Fatalf("uint64 format arg must not become userID:\n%s", out)
	}
	if !strings.Contains(out, "model_id=41") {
		t.Fatalf("uint64 format arg lost:\n%s", out)
	}
}

func TestTrailingUserIDStillExtracted(t *testing.T) {
	out := withCapturedLog(t, func() {
		Info("provider=%s", "mistral", uint64(777))
	})
	if !strings.Contains(out, "[USER:777]") {
		t.Fatalf("explicit trailing userID not extracted:\n%s", out)
	}
	if !strings.Contains(out, "provider=mistral") {
		t.Fatalf("format arg lost:\n%s", out)
	}
}
