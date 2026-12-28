# Local patch: go-webview2 v1.0.22

Score Maker Hub vendors this module to keep Wails v2.11.0 while surviving a
Windows WebView2 159+ focus bug.

## Why

Wails forwards `WM_SETFOCUS` to `Chromium.Focus()`. A native file or directory
dialog disables the host window, and WebView2 can then reject `MoveFocus` with
`E_INVALIDARG`. Upstream `Focus()` sends that error to `errorCallback`, which
calls `os.Exit(1)`. The desktop app then disappears immediately after the user
opens the audio upload picker.

## Change

`Chromium.Focus()` now:

- returns when the controller is not ready
- skips `MoveFocus` while the host window is disabled
- logs a refused focus request instead of terminating the process
