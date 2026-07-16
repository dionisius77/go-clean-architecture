package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestInfoWithoutSpanLogsWithoutPanic(t *testing.T) {
	buf, restore := captureStandardLogger()
	defer restore()

	Info(context.Background(), "plain info log")

	entry := decodeLogEntry(t, buf)
	if entry["msg"] != "plain info log" {
		t.Fatalf("unexpected message: %#v", entry["msg"])
	}
	if _, ok := entry["trace_id"]; ok {
		t.Fatalf("trace_id should not be present without an active span")
	}
	if _, ok := entry["span_id"]; ok {
		t.Fatalf("span_id should not be present without an active span")
	}
}

func TestInfoIncludesTraceAndSpanIDs(t *testing.T) {
	buf, restore := captureStandardLogger()
	defer restore()

	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, span := tp.Tracer("test").Start(context.Background(), "info-span")

	Info(ctx, "info with trace")
	span.End()

	entry := decodeLogEntry(t, buf)
	if _, ok := entry["trace_id"]; !ok {
		t.Fatalf("trace_id should be present when span exists")
	}
	if _, ok := entry["span_id"]; !ok {
		t.Fatalf("span_id should be present when span exists")
	}
}

func TestWarnAddsStructuredSpanEvent(t *testing.T) {
	_, restore := captureStandardLogger()
	defer restore()

	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, span := tp.Tracer("test").Start(context.Background(), "warn-span")

	Warn(ctx, "warn message")
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(spans))
	}
	events := spans[0].Events()
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Name != "log.warn" {
		t.Fatalf("unexpected event name: %s", events[0].Name)
	}

	attrs := eventAttributes(events[0].Attributes)
	if attrs["log.severity"] != "WARN" {
		t.Fatalf("unexpected severity: %q", attrs["log.severity"])
	}
	if attrs["log.message"] != "warn message" {
		t.Fatalf("unexpected log message: %q", attrs["log.message"])
	}
}

func TestErrorRecordsErrorAndAddsStructuredSpanEvent(t *testing.T) {
	_, restore := captureStandardLogger()
	defer restore()

	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, span := tp.Tracer("test").Start(context.Background(), "error-span")
	errValue := errors.New("boom")

	Error(ctx, errValue)
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(spans))
	}

	var foundLogError bool
	var foundException bool
	for _, event := range spans[0].Events() {
		switch event.Name {
		case "log.error":
			foundLogError = true
			attrs := eventAttributes(event.Attributes)
			if attrs["log.severity"] != "ERROR" {
				t.Fatalf("unexpected severity: %q", attrs["log.severity"])
			}
			if attrs["log.message"] != "boom" {
				t.Fatalf("unexpected log message: %q", attrs["log.message"])
			}
			if attrs["error.message"] != "boom" {
				t.Fatalf("unexpected error message attribute: %q", attrs["error.message"])
			}
		case "exception":
			foundException = true
		}
	}

	if !foundLogError {
		t.Fatalf("expected log.error event to be recorded")
	}
	if !foundException {
		t.Fatalf("expected exception event from RecordError")
	}
}

func TestInfoDoesNotAddSpanEvent(t *testing.T) {
	_, restore := captureStandardLogger()
	defer restore()

	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, span := tp.Tracer("test").Start(context.Background(), "info-span")

	Info(ctx, "info only")
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(spans))
	}
	if len(spans[0].Events()) != 0 {
		t.Fatalf("info log should not add span events, got %d", len(spans[0].Events()))
	}
}

func TestErrorNilDoesNotPanic(t *testing.T) {
	_, restore := captureStandardLogger()
	defer restore()

	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, span := tp.Tracer("test").Start(context.Background(), "nil-error-span")

	Error(ctx, nil)
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(spans))
	}

	var foundLogError bool
	for _, event := range spans[0].Events() {
		if event.Name == "log.error" {
			foundLogError = true
		}
		if event.Name == "exception" {
			t.Fatalf("nil error should not record exception event")
		}
	}
	if !foundLogError {
		t.Fatalf("expected log.error event even for nil error")
	}
}

func captureStandardLogger() (*bytes.Buffer, func()) {
	logger := logrus.StandardLogger()
	originalOutput := logger.Out
	originalFormatter := logger.Formatter
	originalLevel := logger.Level

	buf := &bytes.Buffer{}
	logger.SetOutput(buf)
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetLevel(logrus.InfoLevel)

	return buf, func() {
		logger.SetOutput(originalOutput)
		logger.SetFormatter(originalFormatter)
		logger.SetLevel(originalLevel)
	}
}

func decodeLogEntry(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("failed to decode log entry: %v", err)
	}

	return entry
}

func eventAttributes(attrs []attribute.KeyValue) map[string]string {
	values := make(map[string]string, len(attrs))
	for _, attr := range attrs {
		values[string(attr.Key)] = attr.Value.AsString()
	}

	return values
}
