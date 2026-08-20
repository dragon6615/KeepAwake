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

func TestAutostartTargetsExecutable(t *testing.T) {
	exePath := `C:\Tools\KeepAwake.exe`
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "quoted current path", value: `"C:\Tools\KeepAwake.exe"`, want: true},
		{name: "legacy unquoted path", value: `C:\Tools\KeepAwake.exe`, want: true},
		{name: "case insensitive", value: `"c:\tools\keepawake.EXE"`, want: true},
		{name: "different path", value: `"D:\Apps\KeepAwake.exe"`, want: false},
		{name: "empty value", value: "", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := autostartTargetsExecutable(test.value, exePath); got != test.want {
				t.Fatalf("autostartTargetsExecutable(%q, %q) = %v, want %v", test.value, exePath, got, test.want)
			}
		})
	}
}
