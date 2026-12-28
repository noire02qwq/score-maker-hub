//go:build windows

package edge

import "testing"

func TestFocusNilControllerDoesNotPanicOrExit(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Focus panicked: %v", r)
		}
	}()

	e := &Chromium{
		globalErrorCallback: func(error) {},
	}
	e.Focus()
}
