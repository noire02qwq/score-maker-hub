//go:build !windows

package main

func AddDirsToUserPath(dirs []string) error {
	return nil
}

func RemoveDirsFromUserPath(dirs []string) error {
	return nil
}
