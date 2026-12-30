package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"syscall"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var last, busy uint64
var cpu string

func stats() string {
	var i, k, j uint64
	ok, _, _ := kernel.NewProc("GetSystemTimes").Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&j)))
	if ok != 0 && k+j > last {
		cpu = fmt.Sprintf("CPU %.0f%%", 100*float64(k+j-i-busy)/float64(k+j-last))
		last = k + j
		busy = k + j - i
	}
	m := [16]uint32{64}
	kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m[0])))
	return fmt.Sprintf("%s   ·   内存 %d%%", cpu, m[1])
}
func launch(link string)   { exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link).Start() }
func val(s string) uintptr { v, _ := strconv.Atoi(s); return uintptr(int32(max(-2000, min(2000, v)))) }
func control(a, x, y string) {
	if a == "lock" {
		u.NewProc("LockWorkStation").Call()
		appControl = false
		return
	}
	if v := map[string]uintptr{"prev": 177, "next": 176, "play": 179, "plus": 175, "minus": 174, "mute": 173}[a]; v > 0 {
		p := u.NewProc("keybd_event")
		p.Call(v, 0, 0, 0)
		p.Call(v, 0, 2, 0)
		return
	}
	p := u.NewProc("mouse_event")
	switch a {
	case "move":
		p.Call(1, val(x), val(y), 0, 0)
	case "scroll":
		p.Call(2048, 0, 0, val(y), 0)
	case "left":
		p.Call(2, 0, 0, 0, 0)
		p.Call(4, 0, 0, 0, 0)
	case "right":
		p.Call(8, 0, 0, 0, 0)
		p.Call(16, 0, 0, 0, 0)
	}
}
