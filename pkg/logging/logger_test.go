package logging

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name        string
		cfg         Config
		wantLevel   zerolog.Level
		wantContain string
	}{
		{
			name: "development mode",
			cfg: Config{
				Level:       "debug",
				Environment: "development",
			},
			wantLevel: zerolog.DebugLevel,
		},
		{
			name: "production mode",
			cfg: Config{
				Level:       "info",
				Environment: "production",
			},
			wantLevel: zerolog.InfoLevel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			tt.cfg.Output = buf

			logger := New(tt.cfg)
			if logger == nil {
				t.Fatal("New() returned nil")
			}

			// Verify the logger can log
			logger.Info("test message")
			if buf.Len() == 0 {
				t.Error("Logger did not write any output")
			}
		})
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		name  string
		level string
		want  zerolog.Level
	}{
		{"debug", "debug", zerolog.DebugLevel},
		{"info", "info", zerolog.InfoLevel},
		{"warn", "warn", zerolog.WarnLevel},
		{"warning", "warning", zerolog.WarnLevel},
		{"error", "error", zerolog.ErrorLevel},
		{"fatal", "fatal", zerolog.FatalLevel},
		{"panic", "panic", zerolog.PanicLevel},
		{"uppercase", "DEBUG", zerolog.DebugLevel},
		{"invalid", "invalid", zerolog.InfoLevel},
		{"empty", "", zerolog.InfoLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseLogLevel(tt.level)
			if got != tt.want {
				t.Errorf("parseLogLevel(%q) = %v, want %v", tt.level, got, tt.want)
			}
		})
	}
}

func TestLoggerWithRequestID(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(Config{
		Level:       "info",
		Environment: "production",
		Output:      buf,
	})

	requestID := "test-request-123"
	loggerWithID := logger.WithRequestID(requestID)
	loggerWithID.Info("test message")

	output := buf.String()
	if !strings.Contains(output, requestID) {
		t.Errorf("Log output does not contain request ID: %s", output)
	}
	if !strings.Contains(output, "request_id") {
		t.Errorf("Log output does not contain request_id field: %s", output)
	}
}

func TestLoggerWithUserID(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(Config{
		Level:       "info",
		Environment: "production",
		Output:      buf,
	})

	userID := "user-456"
	loggerWithUser := logger.WithUserID(userID)
	loggerWithUser.Info("test message")

	output := buf.String()
	if !strings.Contains(output, userID) {
		t.Errorf("Log output does not contain user ID: %s", output)
	}
	if !strings.Contains(output, "user_id") {
		t.Errorf("Log output does not contain user_id field: %s", output)
	}
}

func TestLoggerWithFields(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(Config{
		Level:       "info",
		Environment: "production",
		Output:      buf,
	})

	fields := map[string]interface{}{
		"method": "GET",
		"path":   "/api/test",
		"status": 200,
	}

	loggerWithFields := logger.WithFields(fields)
	loggerWithFields.Info("test message")

	// Parse JSON to verify fields
	var logEntry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &logEntry); err != nil {
		t.Fatalf("Failed to parse log output as JSON: %v", err)
	}

	if logEntry["method"] != "GET" {
		t.Errorf("method field = %v, want GET", logEntry["method"])
	}
	if logEntry["path"] != "/api/test" {
		t.Errorf("path field = %v, want /api/test", logEntry["path"])
	}
	if logEntry["status"] != float64(200) {
		t.Errorf("status field = %v, want 200", logEntry["status"])
	}
}

func TestLoggerLevels(t *testing.T) {
	tests := []struct {
		name    string
		logFunc func(*Logger)
		level   string
	}{
		{"debug", func(l *Logger) { l.Debug("test") }, "debug"},
		{"info", func(l *Logger) { l.Info("test") }, "info"},
		{"warn", func(l *Logger) { l.Warn("test") }, "warn"},
		{"error", func(l *Logger) { l.Error("test") }, "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			logger := New(Config{
				Level:       "debug",
				Environment: "production",
				Output:      buf,
			})

			tt.logFunc(logger)

			if buf.Len() == 0 {
				t.Error("Logger did not write any output")
			}

			output := buf.String()
			if !strings.Contains(output, tt.level) {
				t.Errorf("Log output does not contain level %s: %s", tt.level, output)
			}
		})
	}
}

func TestLoggerFormatted(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(Config{
		Level:       "info",
		Environment: "production",
		Output:      buf,
	})

	logger.Infof("formatted message: %s, number: %d", "test", 42)

	if !strings.Contains(buf.String(), "formatted message: test, number: 42") {
		t.Errorf("Formatted log output incorrect: %s", buf.String())
	}
}
