//go:build windows

package main

import (
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32DLL      = windows.NewLazySystemDLL("user32.dll")
	procFindWindow = user32DLL.NewProc("FindWindowW")
	procLoadImageW = user32DLL.NewProc("LoadImageW")
	procSendMsgW   = user32DLL.NewProc("SendMessageW")
)

const (
	wmSetIcon       = 0x0080
	iconSmall       = 0
	iconBig         = 1
	imageIcon       = 1
	lrLoadFromFile  = 0x00000010
	lrDefaultSize   = 0x00000040
)

func applyWindowsTaskbarIcon(windowTitle string) {
	if len(embeddedWindowsTrayIconICO) == 0 {
		return
	}
	icoPath := filepath.Join(os.TempDir(), "khmer-reel-studio-app.ico")
	if err := os.WriteFile(icoPath, embeddedWindowsTrayIconICO, 0o600); err != nil {
		return
	}
	icoPathPtr, err := windows.UTF16PtrFromString(icoPath)
	if err != nil {
		return
	}
	titlePtr, err := windows.UTF16PtrFromString(windowTitle)
	if err != nil {
		return
	}

	hIconBig, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(icoPathPtr)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
	hIconSmall, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(icoPathPtr)), imageIcon, 16, 16, lrLoadFromFile)
	if hIconBig == 0 && hIconSmall == 0 {
		return
	}

	go func() {
		for i := 0; i < 40; i++ {
			hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(titlePtr)))
			if hwnd != 0 {
				if hIconBig != 0 {
					procSendMsgW.Call(hwnd, wmSetIcon, iconBig, hIconBig)
				}
				if hIconSmall != 0 {
					procSendMsgW.Call(hwnd, wmSetIcon, iconSmall, hIconSmall)
				}
				return
			}
			time.Sleep(150 * time.Millisecond)
		}
	}()
}
