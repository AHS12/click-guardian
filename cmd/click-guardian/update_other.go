//go:build !darwin

package main

// runUpdateHelper is for macOS. On Windows the setup program installs an update.
func runUpdateHelper([]string) bool { return false }
