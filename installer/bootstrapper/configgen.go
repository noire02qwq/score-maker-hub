package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WriteDesktopConfig creates the platform desktop config.yaml inside DataRoot.
func WriteDesktopConfig(layout Layout, mirror string) error {
	for _, dir := range []string{layout.DataDir, layout.UploadsDir, layout.OutputsDir, layout.ModelsDir, layout.VenvsDir, layout.ToolsDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create dir %s: %w", dir, err)
		}
	}
	endpoint := "https://hf-mirror.com"
	if strings.EqualFold(mirror, "global") {
		endpoint = "https://huggingface.co"
	}
	toSlash := func(p string) string {
		return strings.ReplaceAll(p, `\`, `/`)
	}
	content := fmt.Sprintf(`server:
  http_addr: "127.0.0.1:24000"
storage:
  mode: "sqlite"
  sqlite_path: "%s"
paths:
  data_dir: "%s"
  uploads_dir: "%s"
  outputs_dir: "%s"
  models_dir: "%s"
  default_output_dir: "%s"
  host_output_root: "%s"
  host_models_root: "%s"
hf:
  token: ""
  endpoint: "%s"
runtimes:
  band_url: "http://127.0.0.1:24201"
  piano_url: "http://127.0.0.1:24202"
max_upload_mb: 512
`,
		toSlash(layout.SQLitePath),
		toSlash(layout.DataDir),
		toSlash(layout.UploadsDir),
		toSlash(layout.OutputsDir),
		toSlash(layout.ModelsDir),
		toSlash(layout.OutputsDir),
		toSlash(layout.OutputsDir),
		toSlash(layout.ModelsDir),
		endpoint,
	)
	if err := os.MkdirAll(filepath.Dir(layout.ConfigPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(layout.ConfigPath, []byte(content), 0o644)
}
