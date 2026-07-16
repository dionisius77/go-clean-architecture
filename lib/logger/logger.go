package logger

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func logWithTrace(ctx context.Context, extraFields ...logrus.Fields) *logrus.Entry {
	spanCtx := trace.SpanContextFromContext(ctx)

	fields := mergeFields(extraFields...)
	if spanCtx.HasTraceID() {
		fields["trace_id"] = spanCtx.TraceID().String()
	}
	if spanCtx.HasSpanID() {
		fields["span_id"] = spanCtx.SpanID().String()
	}

	return logrus.WithFields(fields)
}

func Info(ctx context.Context, msg string, extraFields ...logrus.Fields) {
	log(ctx, logrus.InfoLevel, msg, nil, extraFields...)
}

func Error(ctx context.Context, err error, extraFields ...logrus.Fields) {
	log(ctx, logrus.ErrorLevel, "", err, extraFields...)
}

func Warn(ctx context.Context, msg string, extraFields ...logrus.Fields) {
	log(ctx, logrus.WarnLevel, msg, nil, extraFields...)
}

func Fatal(ctx context.Context, err error, extraFields ...logrus.Fields) {
	log(ctx, logrus.FatalLevel, "", err, extraFields...)
}

func log(ctx context.Context, level logrus.Level, msg string, err error, extraFields ...logrus.Fields) {
	entry := logWithTrace(ctx, extraFields...)
	if err != nil {
		entry = entry.WithError(err)
	}

	if msg == "" {
		msg = messageForLog(err)
	}

	switch level {
	case logrus.WarnLevel:
		entry.Warn(msg)
		addLogEvent(ctx, "log.warn", "WARN", msg, err)
	case logrus.ErrorLevel:
		entry.Error(msg)
		addLogEvent(ctx, "log.error", "ERROR", msg, err)
		recordError(ctx, err)
	case logrus.FatalLevel:
		entry.Fatal(msg)
	default:
		entry.Info(msg)
	}
}

func addLogEvent(ctx context.Context, name, severity, msg string, err error) {
	attrs := []attribute.KeyValue{
		attribute.String("log.severity", severity),
		attribute.String("log.message", msg),
	}
	if err != nil {
		attrs = append(
			attrs,
			attribute.String("error.type", fmt.Sprintf("%T", err)),
			attribute.String("error.message", err.Error()),
		)
	}

	trace.SpanFromContext(ctx).AddEvent(name, trace.WithAttributes(attrs...))
}

func recordError(ctx context.Context, err error) {
	if err != nil {
		trace.SpanFromContext(ctx).RecordError(err)
	}
}

func mergeFields(extraFields ...logrus.Fields) logrus.Fields {
	fields := logrus.Fields{}
	for _, extra := range extraFields {
		for key, value := range extra {
			fields[key] = value
		}
	}

	return fields
}

func messageForLog(err error) string {
	if err != nil {
		return err.Error()
	}

	return "<nil>"
}
