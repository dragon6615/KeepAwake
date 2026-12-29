//go:build windows

package main

import "testing"

func TestAutostartCommandQuotesPath(t *testing.T) {
	got := autostartCommand(`C:\Program Files\KeepAwake\KeepAwake.exe`)
	want := `"C:\Program Files\KeepAwake\KeepAwake.exe"`
	if got != want {
		t.Fatalf("autostartCommand() = %q, want %q", got, want)
	}
}

func TestClassifyAutostart(t *testing.T) {
	exePath := `C:\Tools\KeepAwake.exe`
	tests := []struct {
		name  string
		value string
		want  autostartState
	}{
		{name: "quoted current path", value: `"C:\Tools\KeepAwake.exe"`, want: autostartCurrent},
		{name: "legacy unquoted path", value: `C:\Tools\KeepAwake.exe`, want: autostartCurrent},
		{name: "case insensitive", value: `"c:\tools\keepawake.EXE"`, want: autostartCurrent},
		{name: "different path", value: `"D:\Apps\KeepAwake.exe"`, want: autostartOther},
		{name: "empty value", value: "", want: autostartDisabled},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := classifyAutostart(test.value, exePath); got != test.want {
				t.Fatalf("classifyAutostart(%q, %q) = %d, want %d", test.value, exePath, got, test.want)
			}
		})
	}
}
