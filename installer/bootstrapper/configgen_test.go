package main

import (
	"os"
	"strings"
	"testing"
)

func TestWriteDesktopConfig(t *testing.T) {
	tmp := t.TempDir()
	layout := ResolveLayout("windows", tmp, "", tmp, "")
	if err := WriteDesktopConfig(layout, "global"); err != nil {
		t.Fatalf("WriteDesktopConfig: %v", err)
	}
	raw, err := os.ReadFile(layout.ConfigPath)
	if err != nil {
		t.Fatalf("read generated config.yaml: %v", err)
	}
	text := string(raw)
	if !strings.Contains(text, `mode: "sqlite"`) {
		t.Fatalf("expected sqlite mode in config.yaml, got:\n%s", text)
	}
	if !strings.Contains(text, "https://huggingface.co") {
		t.Fatalf("expected global HF endpoint, got:\n%s", text)
	}
}
