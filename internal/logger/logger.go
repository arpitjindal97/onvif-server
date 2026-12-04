// Package logger provides simple leveled logging used across the project.
package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
)

// debugMode controls whether Debug messages are emitted.
var debugMode bool
var jsonWriteMu sync.Mutex

// SetDebug enables or disables verbose debug logging.
func SetDebug(enabled bool) {
	debugMode = enabled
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
	entry := make(map[string]interface{}, len(fields)+3)
	for key, value := range fields {
		entry[key] = value
	}
	entry["time"] = time.Now().UnixMilli()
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
	defer jsonWriteMu.Unlock()
	_, _ = log.Writer().Write(encoded.Bytes())
}

// Info logs an informational message; always shown.
func Info(format string, args ...interface{}) {
	writeJSON("info", fmt.Sprintf(format, args...), nil)
}

// InfoJSON emits one structured JSON log line at info level.
func InfoJSON(message string, fields map[string]interface{}) {
	writeJSON("info", message, fields)
}
