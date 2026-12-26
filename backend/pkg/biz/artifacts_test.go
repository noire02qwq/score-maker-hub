package biz

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildArtifactTreeAndResolvePath(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "parts")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(root, "transcription.mid"), []byte("MThd-data"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "score.musicxml"), []byte("<score-partwise/>"), 0o644)
	_ = os.WriteFile(filepath.Join(sub, "piano.pdf"), []byte("%PDF-1.4"), 0o644)

	tree, fileCount, totalBytes, err := BuildArtifactTree(root)
	if err != nil {
		t.Fatalf("BuildArtifactTree failed: %v", err)
	}
	if fileCount != 3 {
		t.Fatalf("expected 3 files, got %d", fileCount)
	}
	if totalBytes <= 0 {
		t.Fatalf("expected totalBytes > 0, got %d", totalBytes)
	}
	// Dirs sorted before files
	if len(tree) != 3 || !tree[0].IsDir || tree[0].Name != "parts" {
		t.Fatalf("expected first node to be dir 'parts', got %+v", tree)
	}
	if len(tree[0].Children) != 1 || tree[0].Children[0].Path != "parts/piano.pdf" || tree[0].Children[0].Kind != "pdf" {
		t.Fatalf("unexpected child node: %+v", tree[0].Children)
	}

	// Valid path resolve
	got, err := ResolveArtifactPath(root, "parts/piano.pdf")
	if err != nil || got != filepath.Join(root, "parts", "piano.pdf") {
		t.Fatalf("ResolveArtifactPath valid failed: %q %v", got, err)
	}

	// Path traversal & invalid paths rejected
	for _, bad := range []string{"", "../secret.txt", "parts/../../evil", filepath.Join(root, "transcription.mid")} {
		if _, err := ResolveArtifactPath(root, bad); !errors.Is(err, ErrInvalidArtifactPath) {
			t.Fatalf("expected ErrInvalidArtifactPath for %q, got %v", bad, err)
		}
	}
}

func TestWriteDirectoryZip(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "nested")
	_ = os.MkdirAll(sub, 0o755)
	_ = os.WriteFile(filepath.Join(root, "report.json"), []byte(`{"ok":true}`), 0o644)
	_ = os.WriteFile(filepath.Join(sub, "piano.pdf"), []byte("%PDF-test"), 0o644)

	var buf bytes.Buffer
	if err := WriteDirectoryZip(root, &buf); err != nil {
		t.Fatalf("WriteDirectoryZip failed: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader failed: %v", err)
	}
	found := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(rc)
		_ = rc.Close()
		found[f.Name] = string(raw)
	}
	if found["report.json"] != `{"ok":true}` {
		t.Fatalf("missing/corrupt report.json in zip: %+v", found)
	}
	if found["nested/piano.pdf"] != "%PDF-test" {
		t.Fatalf("missing/corrupt nested/piano.pdf in zip: %+v", found)
	}
}
