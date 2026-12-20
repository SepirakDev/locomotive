package reconstruct_otel

import (
	"strconv"
	"testing"
	"time"

	"github.com/brody192/locomotive/internal/railway/gql/subscriptions"
	"github.com/brody192/locomotive/internal/railway/subscribe/environment_logs"
	"github.com/tidwall/gjson"
)

func TestEnvironmentLogsOtel_shouldDecodeJSONEncodedAttributeValues(t *testing.T) {
	tests := []struct {
		name     string
		rawValue string
		want     string
	}{
		{"quoted string", `"hello"`, "hello"},
		{"escaped slash", `"http:\/\/x"`, "http://x"},
		{"unquoted number", "42", "42"},
		{"Go single-quoted rune", `'a'`, `'a'`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := []environment_logs.EnvironmentLogWithMetadata{{
				Log: subscriptions.EnvironmentLog{
					Timestamp:  time.Date(2026, 11, 11, 0, 0, 0, 0, time.UTC),
					Message:    "hello",
					Severity:   "info",
					Attributes: []subscriptions.EnvironmentLogAttributes{{Key: "field", Value: tt.rawValue}},
				},
			}}

			out, err := EnvironmentLogsOtel(logs)
			if err != nil {
				t.Fatalf("EnvironmentLogsOtel returned error: %v", err)
			}

			path := `resourceLogs.0.scopeLogs.0.logRecords.0.attributes.#(key=="field").value.stringValue`
			if got := gjson.GetBytes(out, path).String(); got != tt.want {
				t.Fatalf("attribute = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEnvironmentLogsOtel_shouldCopyTraceContextFromJSONFields(t *testing.T) {
	const traceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	const spanID = "00f067aa0ba902b7"

	tests := []struct {
		name       string
		attributes []subscriptions.EnvironmentLogAttributes
		wantTrace  string
		wantSpan   string
	}{
		{
			name: "both ids",
			attributes: []subscriptions.EnvironmentLogAttributes{
				{Key: "trace_id", Value: `"` + traceID + `"`},
				{Key: "span_id", Value: `"` + spanID + `"`},
			},
			wantTrace: traceID,
			wantSpan:  spanID,
		},
		{
			name: "uppercase hex",
			attributes: []subscriptions.EnvironmentLogAttributes{
				{Key: "trace_id", Value: `"4BF92F3577B34DA6A3CE929D0E0E4736"`},
				{Key: "span_id", Value: `"00F067AA0BA902B7"`},
			},
			wantTrace: traceID,
			wantSpan:  spanID,
		},
		{
			name: "trace id only",
			attributes: []subscriptions.EnvironmentLogAttributes{
				{Key: "trace_id", Value: `"` + traceID + `"`},
			},
			wantTrace: traceID,
		},
		{
			name: "span id without a trace id",
			attributes: []subscriptions.EnvironmentLogAttributes{
				{Key: "span_id", Value: `"` + spanID + `"`},
			},
		},
		{
			name: "not hex",
			attributes: []subscriptions.EnvironmentLogAttributes{
				{Key: "trace_id", Value: `"req-4bf92f3577b34da6a3ce929d0e0e47"`},
				{Key: "span_id", Value: `"` + spanID + `"`},
			},
		},
		{
			name: "all zero",
			attributes: []subscriptions.EnvironmentLogAttributes{
				{Key: "trace_id", Value: `"00000000000000000000000000000000"`},
				{Key: "span_id", Value: `"` + spanID + `"`},
			},
		},
		{
			name:       "no ids",
			attributes: []subscriptions.EnvironmentLogAttributes{{Key: "level", Value: `"info"`}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := []environment_logs.EnvironmentLogWithMetadata{{
				Log: subscriptions.EnvironmentLog{
					Timestamp:  time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC),
					Message:    "request completed",
					Severity:   "info",
					Attributes: tt.attributes,
				},
			}}

			out, err := EnvironmentLogsOtel(logs)
			if err != nil {
				t.Fatalf("EnvironmentLogsOtel returned error: %v", err)
			}

			record := gjson.GetBytes(out, "resourceLogs.0.scopeLogs.0.logRecords.0")
			if got := record.Get("traceId"); got.String() != tt.wantTrace || got.Exists() != (tt.wantTrace != "") {
				t.Fatalf("traceId = %q (present %v), want %q", got.String(), got.Exists(), tt.wantTrace)
			}
			if got := record.Get("spanId"); got.String() != tt.wantSpan || got.Exists() != (tt.wantSpan != "") {
				t.Fatalf("spanId = %q (present %v), want %q", got.String(), got.Exists(), tt.wantSpan)
			}

			// The fields stay on the record as they were sent.
			for _, a := range tt.attributes {
				want, _ := strconv.Unquote(a.Value)
				path := `attributes.#(key=="` + a.Key + `").value.stringValue`
				if got := record.Get(path).String(); got != want {
					t.Fatalf("attribute %s = %q, want %q", a.Key, got, want)
				}
			}
		})
	}
}
