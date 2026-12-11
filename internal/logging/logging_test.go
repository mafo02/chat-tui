package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewWritesStructuredTextToConfiguredOutput(t *testing.T) {
	var output bytes.Buffer
	logger, err := New("debug", &output)
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug("startup", "component", "bootstrap")
	if !strings.Contains(output.String(), "component=bootstrap") {
		t.Fatalf("unexpected log output %q", output.String())
	}
}

func TestNewRejectsUnknownLogLevel(t *testing.T) {
	if _, err := New("verbose", &bytes.Buffer{}); err == nil {
		t.Fatal("expected invalid log level error")
	}
}
