// Package logger provides simple leveled logging used across the project.
package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	otellog "go.opentelemetry.io/otel/log"
)

// debugMode controls whether Debug messages are emitted.
var debugMode bool
var jsonWriteMu sync.Mutex
var otelLoggerMu sync.RWMutex
var otelLogger otellog.Logger

// SetDebug enables or disables verbose debug logging.
func SetDebug(enabled bool) {
	debugMode = enabled
}

// SetOTelLogger configures optional direct OpenTelemetry log emission.
func SetOTelLogger(l otellog.Logger) {
	otelLoggerMu.Lock()
	otelLogger = l
	otelLoggerMu.Unlock()
}

// Debug logs a message only when debug mode is enabled.
func Debug(format string, args ...interface{}) {
	if debugMode {
		writeJSON("debug", fmt.Sprintf(format, args...), nil)
	}
}

// DebugJSON emits one structured JSON log line when debug mode is enabled.
func DebugJSON(message string, fields map[string]interface{}) {
	if !debugMode {
		return
	}

	writeJSON("debug", message, fields)
}

func writeJSON(level, message string, fields map[string]interface{}) {
	now := time.Now()
	entry := make(map[string]interface{}, len(fields)+3)
	for key, value := range fields {
		entry[key] = value
	}
	entry["time"] = now.UnixMilli()
	entry["level"] = level
	entry["message"] = message

	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(entry); err != nil {
		log.Printf("failed to encode structured log: %v", err)
		return
	}

	jsonWriteMu.Lock()
	_, _ = log.Writer().Write(encoded.Bytes())
	jsonWriteMu.Unlock()

	emitOTel(now, level, message, fields)
}

func emitOTel(timestamp time.Time, level, message string, fields map[string]interface{}) {
	otelLoggerMu.RLock()
	l := otelLogger
	otelLoggerMu.RUnlock()
	if l == nil {
		return
	}

	var record otellog.Record
	record.SetTimestamp(timestamp)
	record.SetObservedTimestamp(timestamp)
	record.SetBody(otellog.StringValue(message))
	record.SetSeverityText(level)
	if level == "debug" {
		record.SetSeverity(otellog.SeverityDebug)
	} else {
		record.SetSeverity(otellog.SeverityInfo)
	}

	attributes := make([]otellog.KeyValue, 0, len(fields))
	for key, value := range fields {
		attributes = append(attributes, otelAttribute(key, value))
	}
	record.AddAttributes(attributes...)
	l.Emit(context.Background(), record)
}

func otelAttribute(key string, value interface{}) otellog.KeyValue {
	switch v := value.(type) {
	case string:
		return otellog.String(key, v)
	case bool:
		return otellog.Bool(key, v)
	case int:
		return otellog.Int64(key, int64(v))
	case int64:
		return otellog.Int64(key, v)
	case float64:
		return otellog.Float64(key, v)
	default:
		return otellog.String(key, fmt.Sprint(v))
	}
}

// Info logs an informational message; always shown.
func Info(format string, args ...interface{}) {
	writeJSON("info", fmt.Sprintf(format, args...), nil)
}

// InfoJSON emits one structured JSON log line at info level.
func InfoJSON(message string, fields map[string]interface{}) {
	writeJSON("info", message, fields)
}
