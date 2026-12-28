package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"
)

// setupCrashLogging redirects the standard logger and fatal Go crash output (panics in any goroutine,
// including non-recoverable runtime errors) into <DataRoot>/logs/desktop.log so GUI-mode crashes
// (no console on Windows) leave diagnosable evidence. It returns the log file path and a closer.
func setupCrashLogging(paths DesktopPaths) (string, func()) {
	logDir := filepath.Join(paths.DataRoot, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return "", func() {}
	}
	logPath := filepath.Join(logDir, "desktop.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return "", func() {}
	}
	log.SetOutput(f)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	_ = debug.SetCrashOutput(f, debug.CrashOptions{})
	log.Printf("==== Score Maker Hub desktop v%s started at %s (install=%s data=%s) ====",
		AppVersion, time.Now().Format(time.RFC3339), paths.InstallDir, paths.DataRoot)
	return logPath, func() { _ = f.Close() }
}

// recoverAndLog logs a panic from the current goroutine instead of letting it terminate the process.
func recoverAndLog(where string) {
	if r := recover(); r != nil {
		log.Printf("[desktop] PANIC recovered in %s: %v\n%s", where, r, debug.Stack())
	}
}

func logFileLogger(logPath string) string {
	if logPath == "" {
		return filepath.Join(os.TempDir(), fmt.Sprintf("smh-wails-%d.log", os.Getpid()))
	}
	return filepath.Join(filepath.Dir(logPath), "wails.log")
}
