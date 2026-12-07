//go:build !darwin && !linux

package main

import (
	"errors"
	"os"
)

const replEditableTerminal = false

func isREPLTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}
func startREPLTerminal(*os.File) (func(), error) {
	return nil, errors.New("interactive terminal editing is unavailable on this platform")
}
