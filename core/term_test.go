package core

import (
	"os"
	"testing"
)

func TestNullDeviceIsNotATerminal(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Skip("no null device:", err)
	}
	defer f.Close()
	if IsTerminal(f) {
		t.Fatal("the null device must not count as a terminal")
	}
}
