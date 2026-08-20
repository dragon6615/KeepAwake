//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"
)

func currentExecutablePath() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("取得執行檔路徑失敗: %w", err)
	}
	return filepath.Clean(exePath), nil
}

// compactPath 只縮短顯示文字，保留磁碟機與盡可能多的尾端路徑。
func compactPath(path string, maxLength int) string {
	cleanPath := filepath.Clean(path)
	if maxLength < 8 || utf8.RuneCountInString(cleanPath) <= maxLength {
		return cleanPath
	}

	volume := filepath.VolumeName(cleanPath)
	separator := string(filepath.Separator)
	prefix := volume
	if prefix != "" && !strings.HasSuffix(prefix, separator) {
		prefix += separator
	}

	remainder := strings.TrimLeft(strings.TrimPrefix(cleanPath, volume), `\/`)
	parts := strings.FieldsFunc(remainder, func(r rune) bool {
		return r == '\\' || r == '/'
	})
	if len(parts) == 0 {
		return middleEllipsis(cleanPath, maxLength)
	}

	start := len(parts) - 1
	for start > 0 {
		candidate := prefix + "..." + separator + strings.Join(parts[start-1:], separator)
		if utf8.RuneCountInString(candidate) > maxLength {
			break
		}
		start--
	}

	shortPath := prefix + "..." + separator + strings.Join(parts[start:], separator)
	if utf8.RuneCountInString(shortPath) > maxLength {
		return middleEllipsis(cleanPath, maxLength)
	}
	return shortPath
}

func middleEllipsis(value string, maxLength int) string {
	runes := []rune(value)
	if maxLength < 4 || len(runes) <= maxLength {
		return value
	}
	prefixLength := (maxLength - 3) / 3
	suffixLength := maxLength - 3 - prefixLength
	return string(runes[:prefixLength]) + "..." + string(runes[len(runes)-suffixLength:])
}

func openExecutableLocation(exePath string) error {
	cmd := exec.Command("explorer.exe", "/select,"+exePath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("啟動檔案總管失敗: %w", err)
	}
	return nil
}

func copyTextToClipboard(text string) error {
	cmd := exec.Command("clip.exe")
	cmd.Stdin = strings.NewReader(text)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("寫入剪貼簿失敗: %w", err)
	}
	return nil
}
