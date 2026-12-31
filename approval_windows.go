package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

// Only the approval child needs elevation. Never relay paths, commands or
// application arguments to it. The original process keeps its own profile.
const approvalArg = "--verify-startup-approval"

func elevated() (bool, error) {
	proc, err := syscall.GetCurrentProcess()
	if err != nil {
		return false, err
	}
	var token syscall.Token
	if err = syscall.OpenProcessToken(proc, syscall.TOKEN_QUERY, &token); err != nil {
		return false, err
	}
	defer token.Close()
	var flag, size uint32
	err = syscall.GetTokenInformation(token, syscall.TokenElevation, (*byte)(unsafe.Pointer(&flag)), 4, &size)
	return flag != 0, err
}

type shellExecuteInfo struct {
	Size, Mask                        uint32
	Window                            uintptr
	Verb, File, Parameters, Directory *uint16
	Show                              int32
	Instance, IDList, Class, ClassKey uintptr
	HotKey                            uint32
	Icon                              uintptr
	Process                           syscall.Handle
}

func approveLaunch() error {
	admin, err := elevated()
	if len(os.Args) == 2 && os.Args[1] == approvalArg {
		if err == nil && admin {
			os.Exit(0)
		}
		os.Exit(1)
	}
	if err != nil || admin {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	var info shellExecuteInfo
	info.Size = uint32(unsafe.Sizeof(info))
	info.Mask = 0x40 | 0x100 | 0x400 // NOCLOSEPROCESS, NOASYNC, FLAG_NO_UI
	info.Verb, _ = syscall.UTF16PtrFromString("runas")
	info.File, err = syscall.UTF16PtrFromString(self)
	if err != nil {
		return err
	}
	info.Parameters, _ = syscall.UTF16PtrFromString(approvalArg)
	shell := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteExW")
	ok, _, callErr := shell.Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(info)
	if ok == 0 {
		return callErr
	}
	if info.Process == 0 {
		return fmt.Errorf("Windows did not return an approval process")
	}
	defer syscall.CloseHandle(info.Process)
	if _, err = syscall.WaitForSingleObject(info.Process, syscall.INFINITE); err != nil {
		return err
	}
	var status uint32
	if err = syscall.GetExitCodeProcess(info.Process, &status); err != nil {
		return err
	}
	if status != 0 {
		return fmt.Errorf("Administrator approval was not granted")
	}
	return nil
}
