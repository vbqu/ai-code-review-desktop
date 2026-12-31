// ForgeDesk by vbqu. The setup executable installs the same portable binary.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func dialog(text string, kind uintptr) uintptr {
	title, _ := syscall.UTF16PtrFromString("ForgeDesk Setup · vbqu")
	body, _ := syscall.UTF16PtrFromString(text)
	result, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), kind)
	return result
}
func init() {
	if err := approveLaunch(); err != nil {
		if err != syscall.Errno(1223) {
			dialog(err.Error(), 16)
		}
		os.Exit(1)
	}
	self, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Base(self), "ForgeDeskSetup.exe") {
		return
	}
	local, roaming := os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA")
	if !filepath.IsAbs(local) || !filepath.IsAbs(roaming) {
		dialog("Cannot locate your Windows profile.", 16)
		os.Exit(1)
	}
	dir := filepath.Join(local, "Programs", "ForgeDesk")
	start := filepath.Join(roaming, "Microsoft", "Windows", "Start Menu", "Programs")
	if dialog("Install ForgeDesk for your Windows account?\n\n"+dir+"\n\nThis adds a Start menu entry and replaces a previous ForgeDesk installation. Close ForgeDesk before continuing.", 0x24) != 6 {
		os.Exit(0)
	}
	if err := install(self, dir, start); err != nil {
		dialog(fmt.Sprintf("Setup could not finish. Close ForgeDesk and retry.\n\n%v", err), 16)
		os.Exit(1)
	}
	dialog("Installed. Open ForgeDesk from the Start menu. Keep the console window open while using the app.", 64)
	os.Exit(0)
}
