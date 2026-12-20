package config

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// TestParseLogLevel covers every case of parseLogLevel's switch. The match
// is case-insensitive, and "warning" is accepted as well as "warn", so an
// operator's TB_LOG_LEVEL=WARNING starts the service rather than failing
// it. Anything else is an error, not a silent fall back to info: a typo
// such as "verbose" must not quietly change what the service logs.
func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		raw     string
		want    slog.Level
		wantErr bool
	}{
		{raw: "debug", want: slog.LevelDebug},
		{raw: "DEBUG", want: slog.LevelDebug},
		{raw: "info", want: slog.LevelInfo},
		{raw: "Info", want: slog.LevelInfo},
		{raw: "warn", want: slog.LevelWarn},
		{raw: "warning", want: slog.LevelWarn},
		{raw: "WARNING", want: slog.LevelWarn},
		{raw: "error", want: slog.LevelError},
		{raw: "ERROR", want: slog.LevelError},

		// LoadEnv only calls parseLogLevel for a non-empty value, but the
		// function itself must still reject an empty string rather than
		// return slog.Level(0), which happens to be info.
		{raw: "", wantErr: true},
		{raw: "verbose", wantErr: true},
		{raw: "trace", wantErr: true},
		{raw: "fatal", wantErr: true},
		// No trimming: a stray space from a hand-edited .env is reported,
		// not accepted.
		{raw: " info", wantErr: true},
		{raw: "warn ", wantErr: true},
		// A numeric slog level is not one of the four names.
		{raw: "-4", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q", tt.raw), func(t *testing.T) {
			got, err := parseLogLevel(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseLogLevel(%q) = %v, want an error", tt.raw, got)
				}
				if got != 0 {
					t.Errorf("parseLogLevel(%q) level = %v alongside an error, want the zero level", tt.raw, got)
				}
				// The message names the accepted values and quotes the
				// rejected one, so the operator can see a stray space.
				for _, want := range []string{"debug, info, warn, error", fmt.Sprintf("%q", tt.raw)} {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("parseLogLevel(%q) error = %q, want it to contain %q", tt.raw, err, want)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("parseLogLevel(%q) returned unexpected error: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("parseLogLevel(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}
