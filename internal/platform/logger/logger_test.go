package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/config"
)

func TestRequestIDHandlerStampsRecords(t *testing.T) {
	var output bytes.Buffer
	handler, err := newHandler(&output, "production", "info")
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(handler).With("component", "test")

	ctx := context.WithValue(context.Background(), config.ContextKeyRequestID, "req-123")
	logger.InfoContext(ctx, "with request")

	var record map[string]any
	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatalf("decode %q: %v", output.String(), err)
	}
	if record["request_id"] != "req-123" {
		t.Fatalf("request_id = %v, want req-123 (derived logger must keep the stamp)", record["request_id"])
	}

	output.Reset()
	logger.Info("no request")
	if bytes.Contains(output.Bytes(), []byte("request_id")) {
		t.Fatalf("record without a request context carries request_id: %s", output.String())
	}
}

func TestNewHandlerWritesOneJSONRecordPerLine(t *testing.T) {
	var output bytes.Buffer
	handler, err := newHandler(&output, "production", "info")
	if err != nil {
		t.Fatal(err)
	}

	slog.New(handler).Info("hello", "k", "v")

	if lines := strings.Count(strings.TrimRight(output.String(), "\n"), "\n"); lines != 0 {
		t.Fatalf("production record spans %d extra lines; a log agent would split it: %s", lines, output.String())
	}
	var record map[string]any
	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatalf("decode %q: %v", output.String(), err)
	}
	if record["msg"] != "hello" || record["k"] != "v" {
		t.Fatalf("record = %v, want msg=hello k=v", record)
	}
}

func TestNewHandlerIndentsInDevelopment(t *testing.T) {
	var output bytes.Buffer
	handler, err := newHandler(&output, envDevelopment, "info")
	if err != nil {
		t.Fatal(err)
	}

	slog.New(handler).Info("hello")

	if !strings.Contains(output.String(), "\n  \"msg\": \"hello\"") {
		t.Fatalf("development record is not indented: %q", output.String())
	}
}

func TestNewHandlerLevel(t *testing.T) {
	tests := []struct {
		name      string
		level     string
		wantErr   bool
		wantDebug bool
	}{
		{name: "empty defaults to info", level: "", wantDebug: false},
		{name: "debug enables debug", level: "debug", wantDebug: true},
		{name: "unknown falls back to info with an error", level: "loud", wantErr: true, wantDebug: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			handler, err := newHandler(&output, "production", test.level)
			if (err != nil) != test.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, test.wantErr)
			}

			slog.New(handler).Debug("probe")

			if got := output.Len() > 0; got != test.wantDebug {
				t.Fatalf("debug record written = %v, want %v", got, test.wantDebug)
			}
		})
	}
}
