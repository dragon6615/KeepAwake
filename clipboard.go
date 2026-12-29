//go:build windows

package main

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")

	clipboardKernel32 = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalAlloc   = clipboardKernel32.NewProc("GlobalAlloc")
	procGlobalFree    = clipboardKernel32.NewProc("GlobalFree")
	procGlobalLock    = clipboardKernel32.NewProc("GlobalLock")
	procGlobalUnlock  = clipboardKernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory = clipboardKernel32.NewProc("RtlMoveMemory")
)

// copyTextToClipboard 以 Unicode 格式寫入剪貼簿，避免受系統字碼頁影響。
func copyTextToClipboard(text string) error {
	data, err := windows.UTF16FromString(text)
	if err != nil {
		return fmt.Errorf("轉換剪貼簿文字失敗: %w", err)
	}

	// 剪貼簿的開啟與關閉必須在同一個 OS thread。
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	size := uintptr(len(data)) * unsafe.Sizeof(data[0])
	handle, _, callErr := procGlobalAlloc.Call(gmemMoveable, size)
	if handle == 0 {
		return fmt.Errorf("配置剪貼簿記憶體失敗: %w", callErr)
	}
	owned := true
	defer func() {
		if owned {
			procGlobalFree.Call(handle)
		}
	}()

	target, _, callErr := procGlobalLock.Call(handle)
	if target == 0 {
		return fmt.Errorf("鎖定剪貼簿記憶體失敗: %w", callErr)
	}
	procRtlMoveMemory.Call(target, uintptr(unsafe.Pointer(&data[0])), size)
	procGlobalUnlock.Call(handle)

	if err := openClipboard(); err != nil {
		return err
	}
	defer procCloseClipboard.Call()

	if ret, _, callErr := procEmptyClipboard.Call(); ret == 0 {
		return fmt.Errorf("清空剪貼簿失敗: %w", callErr)
	}
	if ret, _, callErr := procSetClipboardData.Call(cfUnicodeText, handle); ret == 0 {
		return fmt.Errorf("寫入剪貼簿失敗: %w", callErr)
	}
	owned = false // 成功後記憶體由系統接管
	return nil
}

// openClipboard 在剪貼簿被其他程式短暫占用時重試。
func openClipboard() error {
	var lastErr error
	for attempt := 0; attempt < 10; attempt++ {
		ret, _, callErr := procOpenClipboard.Call(0)
		if ret != 0 {
			return nil
		}
		lastErr = callErr
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("開啟剪貼簿失敗: %w", lastErr)
}
