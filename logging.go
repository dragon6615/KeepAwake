//go:build windows

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func setupLogging() (*os.File, string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return nil, "", fmt.Errorf("取得使用者記錄目錄失敗: %w", err)
	}

	logDir := filepath.Join(cacheDir, appName)
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, "", fmt.Errorf("建立記錄目錄失敗: %w", err)
	}

	logPath := filepath.Join(logDir, "KeepAwake.log")
	file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, "", fmt.Errorf("開啟記錄檔失敗: %w", err)
	}
	log.SetOutput(file)
	return file, logPath, nil
}
