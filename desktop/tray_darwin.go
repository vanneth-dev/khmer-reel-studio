//go:build darwin

package main

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>

extern void krsInitMenuBar(int autoStartEnabled, const char *versionCStr, const void *trayIconBytes, int trayIconLen, const void *appIconBytes, int appIconLen);
*/
import "C"
import (
	"sync"
	"unsafe"

	"khmer-reel-studio/go/pkg/studioapp"
)

var (
	darwinTrayMu        sync.Mutex
	darwinTrayApp       *DesktopApp
	darwinOnShow        func()
	darwinOnCheckUpdate func()
	darwinOnRestart     func()
	darwinOnQuit        func()
)

//export krsTrayAction
func krsTrayAction(actionID C.int) {
	darwinTrayMu.Lock()
	app := darwinTrayApp
	onShow := darwinOnShow
	onCheck := darwinOnCheckUpdate
	onRestart := darwinOnRestart
	onQuit := darwinOnQuit
	darwinTrayMu.Unlock()

	if app == nil {
		return
	}

	switch int(actionID) {
	case 1:
		if onShow != nil {
			go onShow()
		}
	case 2:
		go openExternalURL(app.studioURL)
	case 3:
		go openExternalURL(app.studioURL + "/docs")
	case 4:
		go func() {
			if studioapp.AutoStartEnabled(app.studioRoot) {
				_ = studioapp.DisableAutoStart(app.studioRoot)
			} else {
				_ = studioapp.EnableAutoStart(app.studioRoot)
			}
		}()
	case 5:
		if onCheck != nil {
			go onCheck()
		}
	case 6:
		if onQuit != nil {
			go onQuit()
		}
	case 7:
		if onRestart != nil {
			go onRestart()
		}
	}
}

func (a *DesktopApp) startTray(onShow func(), onCheckUpdate func(), onRestart func(), onQuit func()) {
	darwinTrayMu.Lock()
	darwinTrayApp = a
	darwinOnShow = onShow
	darwinOnCheckUpdate = onCheckUpdate
	darwinOnRestart = onRestart
	darwinOnQuit = onQuit
	darwinTrayMu.Unlock()

	enabled := 0
	if studioapp.AutoStartEnabled(a.studioRoot) {
		enabled = 1
	}
	verC := C.CString(studioapp.AppVersion())
	defer C.free(unsafe.Pointer(verC))

	trayPNG := buildTrayIconPNG()
	var trayPtr unsafe.Pointer
	if len(trayPNG) > 0 {
		trayPtr = C.CBytes(trayPNG)
		defer C.free(trayPtr)
	}

	appPNG := buildAppIconPNG()
	var appPtr unsafe.Pointer
	if len(appPNG) > 0 {
		appPtr = C.CBytes(appPNG)
		defer C.free(appPtr)
	}

	C.krsInitMenuBar(
		C.int(enabled),
		verC,
		trayPtr,
		C.int(len(trayPNG)),
		appPtr,
		C.int(len(appPNG)),
	)
}

func stopTray() {}
