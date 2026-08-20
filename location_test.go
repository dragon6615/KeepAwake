//go:build windows

package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCompactPathKeepsShortPath(t *testing.T) {
	path := `C:\Tools\KeepAwake.exe`
	if got := compactPath(path, 52); got != path {
		t.Fatalf("compactPath() = %q, want %q", got, path)
	}
}

func TestCompactPathShortensMiddle(t *testing.T) {
	path := `C:\Users\dragonhuang\Downloads\PortableTools\KeepAwake\KeepAwake.exe`
	got := compactPath(path, 52)

	if utf8.RuneCountInString(got) > 52 {
		t.Fatalf("compactPath() length = %d, want at most 52: %q", utf8.RuneCountInString(got), got)
	}
	if !strings.HasPrefix(got, "C:\\...\\") {
		t.Fatalf("compactPath() = %q, want drive prefix and ellipsis", got)
	}
	if !strings.HasSuffix(got, `KeepAwake\KeepAwake.exe`) {
		t.Fatalf("compactPath() = %q, want trailing folders and file name", got)
	}
}
