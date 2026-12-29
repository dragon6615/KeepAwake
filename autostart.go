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

// autostartState 描述登錄檔中的開機自動啟動狀態。
type autostartState int

const (
	autostartDisabled autostartState = iota
	autostartCurrent                 // 指向目前執行檔
	autostartOther                   // 指向其他位置的執行檔
)

// getAutostartState 讀取登錄檔中的開機自動啟動狀態。
func getAutostartState() autostartState {
	key, err := registry.OpenKey(registry.CURRENT_USER, registryPath, registry.QUERY_VALUE)
	if err != nil {
		return autostartDisabled
	}
	defer key.Close()

	value, _, err := key.GetStringValue(appName)
	if err != nil {
		return autostartDisabled
	}

	exePath, err := os.Executable()
	if err != nil {
		log.Printf("[警告] 取得執行檔路徑失敗: %v", err)
	}
	return classifyAutostart(value, exePath)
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

func classifyAutostart(value, exePath string) autostartState {
	value = strings.TrimSpace(value)
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		value = value[1 : len(value)-1]
	}
	if value == "" {
		return autostartDisabled
	}
	if strings.EqualFold(filepath.Clean(value), filepath.Clean(exePath)) {
		return autostartCurrent
	}
	return autostartOther
}
