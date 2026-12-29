package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

func openFolder(path string) error {
	return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), path).Start()
}
func pickFolder() string { return pickFolderFor("选择 LinkDesk 文件保存位置") }
func pickFolderFor(prompt string) string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		return ""
	}
	defer ole.NewProc("CoUninitialize").Call()
	shell := syscall.NewLazyDLL("shell32.dll")
	title, _ := syscall.UTF16PtrFromString(prompt)
	var buf [260]uint16
	info := struct {
		owner, root     uintptr
		display, title  *uint16
		flags           uint32
		callback, param uintptr
		image           int32
	}{display: &buf[0], title: title, flags: 0x51}
	id, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(title)
	if id == 0 {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(id)
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(id, uintptr(unsafe.Pointer(&buf[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}
func hasSpace(path string, n uint64) bool {
	p, _ := syscall.UTF16PtrFromString(path)
	var free uint64
	ok, _, _ := kernel.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), 0, 0)
	return ok != 0 && free > n+(32<<20)
}
