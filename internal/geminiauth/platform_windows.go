//go:build windows

package geminiauth

import (
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32DLL                = syscall.NewLazyDLL("user32.dll")
	procEnumWindows          = user32DLL.NewProc("EnumWindows")
	procGetWindowThreadPID   = user32DLL.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible      = user32DLL.NewProc("IsWindowVisible")
	procGetWindowTextW       = user32DLL.NewProc("GetWindowTextW")
	procShowWindow           = user32DLL.NewProc("ShowWindow")
	procSetForegroundWindow  = user32DLL.NewProc("SetForegroundWindow")
	procBringWindowToTop     = user32DLL.NewProc("BringWindowToTop")
	procAllowSetForeground   = user32DLL.NewProc("AllowSetForegroundWindow")
	kernel32DLL              = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snap = kernel32DLL.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW      = kernel32DLL.NewProc("Process32FirstW")
	procProcess32NextW       = kernel32DLL.NewProc("Process32NextW")
)

const (
	swRestore          = 9
	asfwAny            = ^uintptr(0)
	th32csSnapProcess  = 0x00000002
	maxPathUTF16       = 260
)

type processEntry32W struct {
	Size              uint32
	CntUsage          uint32
	ProcessID         uint32
	DefaultHeapID     uintptr
	ModuleID          uint32
	CntThreads        uint32
	ParentProcessID   uint32
	PriClassBase      int32
	Flags             uint32
	ExeFile           [maxPathUTF16]uint16
}

func bringProcessWindowToFront(pid int, titleHint string) {
	_, _, _ = procAllowSetForeground.Call(asfwAny)
	hint := strings.ToLower(strings.TrimSpace(titleHint))
	var matched uintptr

	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		if visible == 0 {
			return 1
		}
		var winPID uint32
		_, _, _ = procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&winPID)))

		if pid > 0 && int(winPID) == pid {
			matched = hwnd
			return 0
		}
		if hint != "" {
			buf := make([]uint16, 256)
			n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			if n > 0 {
				title := strings.ToLower(syscall.UTF16ToString(buf[:n]))
				if strings.Contains(title, hint) {
					matched = hwnd
					return 0
				}
			}
		}
		return 1
	})

	_, _, _ = procEnumWindows.Call(cb, 0)
	if matched != 0 {
		_, _, _ = procShowWindow.Call(matched, swRestore)
		_, _, _ = procBringWindowToTop.Call(matched)
		_, _, _ = procSetForegroundWindow.Call(matched)
	}
}

func isGeminiDesktopAppRunning() bool {
	snap, _, _ := procCreateToolhelp32Snap.Call(th32csSnapProcess, 0)
	if snap == 0 || snap == ^uintptr(0) {
		return false
	}
	defer syscall.CloseHandle(syscall.Handle(snap))

	var entry processEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))
	r, _, _ := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&entry)))
	for r != 0 {
		exe := strings.ToLower(syscall.UTF16ToString(entry.ExeFile[:]))
		if exe == "gemini.exe" || exe == "google gemini.exe" {
			return true
		}
		r, _, _ = procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&entry)))
	}
	return false
}

func openDefaultBrowserURL(rawURL string) error {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", rawURL)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}

func openOSPrivacySettings() error {
	return nil
}
