package logger

import (
	"bytes"
	"encoding/json"
	"log"
	"strings"
	"testing"
)

// captureLog redirects the standard logger output to a buffer for assertions.
func captureLog(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()
	var buf bytes.Buffer
	prevOut := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	return &buf, func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	}
}

func TestInfo_AlwaysLogs(t *testing.T) {
	buf, restore := captureLog(t)
	defer restore()

	SetDebug(false)
	Info("hello %s", "world")

	var entry map[string]interface{}
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("info log is not JSON: %v\n%s", err, buf.String())
	}
	if entry["level"] != "info" || entry["message"] != "hello world" {
		t.Errorf("unexpected entry: %#v", entry)
	}
}

func TestInfoJSONIncludesStructuredFields(t *testing.T) {
	buf, restore := captureLog(t)
	defer restore()

	InfoJSON("HTTP transaction", map[string]interface{}{
		"http_api":     "/onvif/device_service",
		"http_port":    8081,
		"request_body": "<GetDeviceInformation/>",
	})
	if strings.Contains(buf.String(), `\u003c`) || !strings.Contains(buf.String(), `<GetDeviceInformation/>`) {
		t.Fatalf("XML was HTML-escaped in JSON log: %s", buf.String())
	}

	var entry map[string]interface{}
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("info log is not JSON: %v\n%s", err, buf.String())
	}
	if entry["level"] != "info" || entry["message"] != "HTTP transaction" {
		t.Errorf("unexpected entry: %#v", entry)
	}
	if entry["http_api"] != "/onvif/device_service" || entry["http_port"] != float64(8081) {
		t.Errorf("structured fields missing: %#v", entry)
	}
}

func TestDebug_OnlyWhenEnabled(t *testing.T) {
	buf, restore := captureLog(t)
	defer restore()

	SetDebug(false)
	Debug("hidden %d", 1)
	if buf.Len() != 0 {
		t.Errorf("debug logged while disabled: %q", buf.String())
	}

	SetDebug(true)
	defer SetDebug(false)
	Debug("visible %d\nsecond line", 2)

	if strings.Count(strings.TrimSpace(buf.String()), "\n") != 0 {
		t.Fatalf("debug log spans multiple lines: %q", buf.String())
	}
	var entry map[string]interface{}
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("debug log is not JSON: %v\n%s", err, buf.String())
	}
	if entry["level"] != "debug" || entry["message"] != "visible 2\nsecond line" {
		t.Errorf("unexpected entry: %#v", entry)
	}
}
