//go:build windows

package main

import (
	"errors"
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
)

const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
)

var (
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	setThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
)

// setThreadAwake 呼叫 SetThreadExecutionState 防止系統睡眠。
// 呼叫端必須確保啟用與停止都在同一個 OS thread 執行。
func setThreadAwake(on bool) error {
	var flags uintptr
	if on {
		flags = esContinuous | esSystemRequired
	} else {
		flags = esContinuous
	}
	ret, _, callErr := setThreadExecutionState.Call(flags)
	if ret == 0 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return fmt.Errorf("SetThreadExecutionState 呼叫失敗: %w", callErr)
		}
		return errors.New("SetThreadExecutionState 呼叫失敗")
	}
	return nil
}

type awakeRequest struct {
	on       bool
	shutdown bool
	result   chan error
}

// awakeController 將所有 execution state 呼叫集中在同一個 OS thread。
type awakeController struct {
	requests  chan awakeRequest
	done      chan struct{}
	closeOnce sync.Once
	closeErr  error
}

func newAwakeController(setState func(bool) error) *awakeController {
	c := &awakeController{
		requests: make(chan awakeRequest),
		done:     make(chan struct{}),
	}
	go c.run(setState)
	return c
}

func (c *awakeController) run(setState func(bool) error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(c.done)

	enabled := false
	for {
		request := <-c.requests
		if request.shutdown {
			if enabled {
				request.result <- setState(false)
			} else {
				request.result <- nil
			}
			return
		}

		err := setState(request.on)
		if err == nil {
			enabled = request.on
		}
		request.result <- err
	}
}

func (c *awakeController) Set(on bool) error {
	result := make(chan error, 1)
	select {
	case c.requests <- awakeRequest{on: on, result: result}:
	case <-c.done:
		return errors.New("防睡眠控制器已關閉")
	}
	return <-result
}

func (c *awakeController) Close() error {
	c.closeOnce.Do(func() {
		result := make(chan error, 1)
		select {
		case c.requests <- awakeRequest{shutdown: true, result: result}:
			c.closeErr = <-result
		case <-c.done:
		}
	})
	<-c.done
	return c.closeErr
}

// PowerProfile 描述一個電源設定檔。
type PowerProfile struct {
	Name      string
	ACMonitor string // AC 螢幕逾時（分鐘）
	Desc      string
}

// powerProfiles 兩個電源設定檔。
var powerProfiles = map[int]PowerProfile{
	1: {
		Name:      "AC螢幕15分鐘",
		ACMonitor: "15",
		Desc:      "AC：螢幕15分鐘/永不睡眠/蓋上不動作　DC：螢幕15分鐘/睡眠30分鐘/蓋上睡眠",
	},
	2: {
		Name:      "AC螢幕60分鐘",
		ACMonitor: "60",
		Desc:      "AC：螢幕60分鐘/永不睡眠/蓋上不動作　DC：螢幕15分鐘/睡眠30分鐘/蓋上睡眠",
	},
}

const (
	guidButtonLid = "4f971e89-eebd-4455-a8de-9e59040e7347"
	guidLidAction = "5ca83367-6e45-459f-a27b-476b1d01c936"
)

// setPowerSettings 執行 powercfg 命令套用指定電源設定檔。
func setPowerSettings(profileID int) error {
	profile, ok := powerProfiles[profileID]
	if !ok {
		return fmt.Errorf("未知電源設定檔 ID: %d", profileID)
	}

	cmds := [][]string{
		{"powercfg", "/change", "monitor-timeout-ac", profile.ACMonitor},
		{"powercfg", "/change", "standby-timeout-ac", "0"},
		{"powercfg", "/change", "monitor-timeout-dc", "15"},
		{"powercfg", "/change", "standby-timeout-dc", "30"},
		{"powercfg", "/setacvalueindex", "SCHEME_CURRENT", guidButtonLid, guidLidAction, "0"},
		{"powercfg", "/setdcvalueindex", "SCHEME_CURRENT", guidButtonLid, guidLidAction, "1"},
		{"powercfg", "/setactive", "SCHEME_CURRENT"},
	}

	var failures []error
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Run(); err != nil {
			log.Printf("[警告] 命令失敗 %v: %v", args, err)
			failures = append(failures, fmt.Errorf("%v: %w", args, err))
		}
	}

	if len(failures) > 0 {
		return fmt.Errorf("部分電源設定命令失敗（%d/%d）: %w", len(failures), len(cmds), errors.Join(failures...))
	}

	log.Printf("[資訊] 已套用電源設定檔 [%s]：%s", profile.Name, profile.Desc)
	return nil
}
