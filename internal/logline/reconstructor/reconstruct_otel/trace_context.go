package reconstruct_otel

import "strings"

// The JSON log fields a service writes to tie a log line to its trace: the
// W3C trace id and span id as lowercase hex, at the top level of the line.
const (
	traceIDAttribute = "trace_id"
	spanIDAttribute  = "span_id"
)

// traceContext returns the trace and span id a log record should carry, from
// the values of the trace_id and span_id fields. OTLP/JSON writes them as hex
// (32 and 16 characters); anything else, or an all-zero id, which OTLP treats
// as no id, leaves the record without one. A span id without a valid trace id
// is dropped too. The fields stay on the record as attributes either way.
func traceContext(traceID string, spanID string) (string, string) {
	traceID = strings.ToLower(traceID)
	spanID = strings.ToLower(spanID)

	if !isHexID(traceID, 32) {
		return "", ""
	}

	if !isHexID(spanID, 16) {
		return traceID, ""
	}

	return traceID, spanID
}

func isHexID(value string, length int) bool {
	if len(value) != length {
		return false
	}

	nonZero := false
	for _, c := range value {
		switch {
		case c == '0':
		case c >= '1' && c <= '9', c >= 'a' && c <= 'f':
			nonZero = true
		default:
			return false
		}
	}

	return nonZero
}
