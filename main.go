//go:build windows

package main

import (
	"fmt"
	"log"
	"sync"

	"github.com/getlantern/systray"
)

const appVersion = "v1.3"

const defaultTooltip = "KeepAwake - 保持電腦清醒"

// AppState 保存應用程式執行狀態。
type AppState struct {
	mu           sync.Mutex
	running      bool
	powerProfile int // 1 or 2
}

func (s *AppState) isRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

var state = &AppState{powerProfile: 1}
var awake *awakeController
var loggingSetupErr error

func main() {
	logFile, logPath, err := setupLogging()
	if err != nil {
		loggingSetupErr = err
	} else {
		defer logFile.Close()
		log.Printf("[資訊] 記錄檔：%s", logPath)
	}

	awake = newAwakeController(setThreadAwake)
	defer func() {
		if err := awake.Close(); err != nil {
			log.Printf("[警告] 結束防睡眠控制器失敗: %v", err)
		}
	}()

	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetIcon(iconData)
	systray.SetTitle("KeepAwake")
	systray.SetTooltip(defaultTooltip)

	// 版本標題（不可點擊）
	mTitle := systray.AddMenuItem(fmt.Sprintf("保持電腦清醒 %s", appVersion), "")
	mTitle.Disable()

	exePath, locationErr := currentExecutablePath()
	displayPath := "無法取得目前程式位置"
	if locationErr == nil {
		displayPath = compactPath(exePath, 52)
	}
	mLocation := systray.AddMenuItem("程式位置", "")
	mLocationPath := mLocation.AddSubMenuItem(displayPath, "")
	mLocationPath.Disable()
	mOpenLocation := mLocation.AddSubMenuItem("開啟所在資料夾", "")
	mCopyLocation := mLocation.AddSubMenuItem("複製完整路徑", "")
	if locationErr != nil {
		mLocation.SetTitle("程式位置（無法取得）")
		mLocation.Disable()
		log.Printf("[警告] 取得目前程式位置失敗: %v", locationErr)
	}

	systray.AddSeparator()

	// 電源設定檔子選單
	mProfileMenu := systray.AddMenuItem("電源設定檔", "切換電源設定檔")
	mProfile1 := mProfileMenu.AddSubMenuItem(powerProfiles[1].Name, powerProfiles[1].Desc)
	mProfile2 := mProfileMenu.AddSubMenuItem(powerProfiles[2].Name, powerProfiles[2].Desc)
	mProfile1.Check() // 預設選第 1 個

	systray.AddSeparator()

	// 狀態顯示（不可點擊）
	mStatus := systray.AddMenuItem("○ 防睡眠已停止", "")
	mStatus.Disable()
	if loggingSetupErr != nil {
		mLoggingWarning := systray.AddMenuItem("⚠ 記錄功能未啟用", loggingSetupErr.Error())
		mLoggingWarning.Disable()
	}

	// 切換防睡眠
	mToggle := systray.AddMenuItem("切換防睡眠", "啟動或停止防睡眠功能")

	systray.AddSeparator()

	// 開機自動啟動
	mAutostart := systray.AddMenuItem("開機自動啟動", "設定或取消開機自動啟動")
	refreshAutostartItem(mAutostart)

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("退出", "退出程式")

	// 啟動時預設開啟防睡眠
	startNosleep(mStatus)

	// 監聽選單事件
	go func() {
		for {
			select {
			case <-mToggle.ClickedCh:
				if state.isRunning() {
					stopNosleep(mStatus)
				} else {
					startNosleep(mStatus)
				}

			case <-mProfile1.ClickedCh:
				switchProfile(1, mProfile1, mProfile2, mStatus)

			case <-mProfile2.ClickedCh:
				switchProfile(2, mProfile1, mProfile2, mStatus)

			case <-mOpenLocation.ClickedCh:
				if err := openExecutableLocation(exePath); err != nil {
					mOpenLocation.SetTitle("開啟所在資料夾（失敗）")
					log.Printf("[警告] 開啟程式所在資料夾失敗: %v", err)
				} else {
					mOpenLocation.SetTitle("開啟所在資料夾")
				}

			case <-mCopyLocation.ClickedCh:
				if err := copyTextToClipboard(exePath); err != nil {
					mCopyLocation.SetTitle("複製完整路徑（失敗）")
					log.Printf("[警告] 複製程式路徑失敗: %v", err)
				} else {
					mCopyLocation.SetTitle("複製完整路徑（已複製）")
				}

			case <-mAutostart.ClickedCh:
				// 已啟用時（包含指向其他位置）點擊會移除，未啟用時則設為目前執行檔
				err := setAutostart(getAutostartState() == autostartDisabled)
				refreshAutostartItem(mAutostart)
				if err != nil {
					mAutostart.SetTitle("開機自動啟動（設定失敗）")
					log.Printf("[警告] 變更開機自動啟動失敗: %v", err)
				}

			case <-mQuit.ClickedCh:
				stopNosleep(mStatus)
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {
	log.Println("[資訊] 程式退出")
}

// refreshAutostartItem 依登錄檔狀態更新選單的標題與勾選。
func refreshAutostartItem(item *systray.MenuItem) {
	switch getAutostartState() {
	case autostartCurrent:
		item.SetTitle("開機自動啟動")
		item.Check()
	case autostartOther:
		item.SetTitle("開機自動啟動（指向其他位置）")
		item.Check()
	default:
		item.SetTitle("開機自動啟動")
		item.Uncheck()
	}
}

func startNosleep(mStatus *systray.MenuItem) {
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.running {
		return
	}
	profileErr := setPowerSettings(state.powerProfile)
	if err := awake.Set(true); err != nil {
		mStatus.SetTitle("! 防睡眠啟動失敗")
		systray.SetTooltip("KeepAwake - 防睡眠啟動失敗")
		log.Printf("[錯誤] 防睡眠啟動失敗: %v", err)
		return
	}
	state.running = true
	if profileErr != nil {
		mStatus.SetTitle("! 防睡眠運行中（電源設定部分失敗）")
		systray.SetTooltip("KeepAwake - 防睡眠運行中，部分電源設定未套用")
		log.Printf("[警告] 套用電源設定檔失敗: %v", profileErr)
	} else {
		mStatus.SetTitle("● 防睡眠運行中")
		systray.SetTooltip(defaultTooltip)
	}
	log.Println("[資訊] 防睡眠已啟動")
}

func stopNosleep(mStatus *systray.MenuItem) {
	state.mu.Lock()
	defer state.mu.Unlock()
	if !state.running {
		return
	}
	if err := awake.Set(false); err != nil {
		mStatus.SetTitle("! 防睡眠停止失敗")
		systray.SetTooltip("KeepAwake - 防睡眠停止失敗")
		log.Printf("[錯誤] 防睡眠停止失敗: %v", err)
		return
	}
	state.running = false
	mStatus.SetTitle("○ 防睡眠已停止")
	systray.SetTooltip(defaultTooltip)
	log.Println("[資訊] 防睡眠已停止")
}

func switchProfile(id int, m1, m2, mStatus *systray.MenuItem) {
	profile, ok := powerProfiles[id]
	if !ok {
		log.Printf("[警告] 未知電源設定檔 ID: %d", id)
		return
	}

	state.mu.Lock()
	state.powerProfile = id
	running := state.running
	state.mu.Unlock()

	if id == 1 {
		m1.Check()
		m2.Uncheck()
	} else {
		m1.Uncheck()
		m2.Check()
	}

	if running {
		if err := setPowerSettings(id); err != nil {
			mStatus.SetTitle("! 防睡眠運行中（電源設定部分失敗）")
			systray.SetTooltip("KeepAwake - 防睡眠運行中，部分電源設定未套用")
			log.Printf("[警告] 套用電源設定檔失敗: %v", err)
		} else {
			mStatus.SetTitle("● 防睡眠運行中")
			systray.SetTooltip(defaultTooltip)
		}
	}
	log.Printf("[資訊] 已切換電源設定檔至：%s", profile.Name)
}
