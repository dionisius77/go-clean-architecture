package error_handler

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/status"
)

var (
	pgvMessagePattern = regexp.MustCompile(`^invalid (key for )?[A-Za-z0-9_]+\.(\w+): (.+)$`)
	causedByPattern   = regexp.MustCompile(`\| caused by: (.+)$`)
)

func CustomHTTPError(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler,
	w http.ResponseWriter, r *http.Request, err error,
) {
	s := status.Convert(err)

	httpStatus := runtime.HTTPStatusFromCode(s.Code())

	resp := map[string]interface{}{
		"message": normalizeValidationMessage(s.Message()),
		"status":  httpStatus,
	}

	span := trace.SpanFromContext(ctx)
	if span != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(resp)
}

func normalizeValidationMessage(msg string) string {
	parts := strings.Split(msg, "; ")
	changed := false

	for i, part := range parts {
		normalized, ok := normalizeValidationPart(part)
		if ok {
			parts[i] = normalized
			changed = true
		}
	}

	if !changed {
		return msg
	}

	return strings.Join(parts, "; ")
}

func normalizeValidationPart(msg string) (string, bool) {
	matches := pgvMessagePattern.FindStringSubmatch(msg)
	if len(matches) != 4 {
		// Handle nested errors like:
		// "invalid Req.Items[0]: embedded message failed validation | caused by: invalid Item.Field: reason"
		causeMatches := causedByPattern.FindStringSubmatch(msg)
		if len(causeMatches) == 2 {
			return normalizeValidationPart(causeMatches[1])
		}
		return "", false
	}

	keyPrefix := matches[1]
	field := toReadableFieldName(matches[2])
	reason := matches[3]

	return "invalid " + keyPrefix + field + ": " + reason, true
}

func toReadableFieldName(name string) string {
	if name == "" {
		return ""
	}

	var builder strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := runes[i-1]
				var next rune
				hasNext := i+1 < len(runes)
				if hasNext {
					next = runes[i+1]
				}

				if unicode.IsLower(prev) || unicode.IsDigit(prev) || (hasNext && unicode.IsLower(next)) {
					builder.WriteByte('_')
				}
			}
			builder.WriteRune(unicode.ToLower(r))
			continue
		}

		builder.WriteRune(unicode.ToLower(r))
	}

	return builder.String()
}
