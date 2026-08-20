//go:build windows

package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	appName      = "KeepAwake"
	registryPath = `Software\Microsoft\Windows\CurrentVersion\Run`
)

// isAutostartEnabled 檢查登錄檔是否已設定開機自動啟動。
func isAutostartEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, registryPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()

	value, _, err := key.GetStringValue(appName)
	if err != nil {
		return false
	}

	exePath, err := os.Executable()
	if err != nil {
		return false
	}
	return autostartTargetsExecutable(value, exePath)
}

// setAutostart 設定或取消開機自動啟動。
func setAutostart(enable bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, registryPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("開啟登錄檔失敗: %w", err)
	}
	defer key.Close()

	if enable {
		exePath, err := os.Executable()
		if err != nil {
			return fmt.Errorf("取得執行檔路徑失敗: %w", err)
		}
		if strings.ContainsRune(exePath, '"') {
			return errors.New("執行檔路徑包含無法寫入啟動命令的引號")
		}
		if err := key.SetStringValue(appName, autostartCommand(exePath)); err != nil {
			return fmt.Errorf("設定開機啟動失敗: %w", err)
		}
		log.Println("[資訊] 已啟用開機自動啟動")
	} else {
		if err := key.DeleteValue(appName); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("刪除開機啟動失敗: %w", err)
		}
		log.Println("[資訊] 已停用開機自動啟動")
	}
	return nil
}

func autostartCommand(exePath string) string {
	return `"` + filepath.Clean(exePath) + `"`
}

func autostartTargetsExecutable(value, exePath string) bool {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		value = value[1 : len(value)-1]
	}
	if value == "" {
		return false
	}
	return strings.EqualFold(filepath.Clean(value), filepath.Clean(exePath))
}
