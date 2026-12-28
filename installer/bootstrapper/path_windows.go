//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	hkeyCurrentUser     = 0x80000001
	keyQueryValue       = 0x0001
	keySetValue         = 0x0002
	regExpandSZ         = 2
	hwndBroadcast       = 0xFFFF
	wmSettingChange     = 0x001A
	smtoAbortIfHung     = 0x0002
	errorFileNotFound   = 2
	userEnvSubkey       = "Environment"
	userPathValueName   = "Path"
)

var (
	advapi32            = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW   = advapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueEx = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey     = advapi32.NewProc("RegCloseKey")

	user32                  = syscall.NewLazyDLL("user32.dll")
	procSendMessageTimeoutW = user32.NewProc("SendMessageTimeoutW")
)

func readUserPath() (string, error) {
	subkey, err := syscall.UTF16PtrFromString(userEnvSubkey)
	if err != nil {
		return "", err
	}
	valName, err := syscall.UTF16PtrFromString(userPathValueName)
	if err != nil {
		return "", err
	}

	var hKey uintptr
	r1, _, _ := procRegOpenKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subkey)), 0, keyQueryValue, uintptr(unsafe.Pointer(&hKey)))
	if r1 != 0 {
		return "", fmt.Errorf("RegOpenKeyExW failed: %d", r1)
	}
	defer procRegCloseKey.Call(hKey)

	var bufLen uint32
	r1, _, _ = procRegQueryValueEx.Call(hKey, uintptr(unsafe.Pointer(valName)), 0, 0, 0, uintptr(unsafe.Pointer(&bufLen)))
	if r1 == errorFileNotFound || bufLen == 0 {
		return "", nil
	}
	if r1 != 0 {
		return "", fmt.Errorf("RegQueryValueExW size failed: %d", r1)
	}

	buf := make([]uint16, (bufLen+1)/2)
	r1, _, _ = procRegQueryValueEx.Call(hKey, uintptr(unsafe.Pointer(valName)), 0, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bufLen)))
	if r1 != 0 {
		return "", fmt.Errorf("RegQueryValueExW read failed: %d", r1)
	}
	return syscall.UTF16ToString(buf), nil
}

func writeUserPath(nextPath string) error {
	subkey, err := syscall.UTF16PtrFromString(userEnvSubkey)
	if err != nil {
		return err
	}
	valName, err := syscall.UTF16PtrFromString(userPathValueName)
	if err != nil {
		return err
	}
	data, err := syscall.UTF16FromString(nextPath)
	if err != nil {
		return err
	}

	var hKey uintptr
	r1, _, _ := procRegOpenKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subkey)), 0, keySetValue, uintptr(unsafe.Pointer(&hKey)))
	if r1 != 0 {
		return fmt.Errorf("RegOpenKeyExW write failed: %d", r1)
	}
	defer procRegCloseKey.Call(hKey)

	byteLen := uint32(len(data) * 2)
	r1, _, _ = procRegSetValueExW.Call(hKey, uintptr(unsafe.Pointer(valName)), 0, regExpandSZ, uintptr(unsafe.Pointer(&data[0])), uintptr(byteLen))
	if r1 != 0 {
		return fmt.Errorf("RegSetValueExW failed: %d", r1)
	}

	envPtr, _ := syscall.UTF16PtrFromString("Environment")
	var result uintptr
	procSendMessageTimeoutW.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(envPtr)), smtoAbortIfHung, 5000, uintptr(unsafe.Pointer(&result)))
	return nil
}

// AddDirsToUserPath appends missing directories to HKCU\Environment\Path and broadcasts WM_SETTINGCHANGE.
func AddDirsToUserPath(dirs []string) error {
	current, err := readUserPath()
	if err != nil {
		return err
	}
	merged, changed := mergePathEntries(current, dirs)
	if !changed {
		return nil
	}
	return writeUserPath(merged)
}

// RemoveDirsFromUserPath removes matching directories from HKCU\Environment\Path and broadcasts WM_SETTINGCHANGE.
func RemoveDirsFromUserPath(dirs []string) error {
	current, err := readUserPath()
	if err != nil {
		return err
	}
	cleaned, changed := removePathEntries(current, dirs)
	if !changed {
		return nil
	}
	return writeUserPath(cleaned)
}
