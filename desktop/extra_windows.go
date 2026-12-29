package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"unsafe"
)

func systemExtra(d map[string]string) {
	m := [8]uint64{64}
	if ok, _, _ := kernel.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m[0]))); ok != 0 {
		d["ramGB"] = strconv.FormatFloat(float64(m[1]-m[2])/(1<<30), 'f', 1, 64)
		d["ramTotal"] = strconv.FormatFloat(float64(m[1])/(1<<30), 'f', 1, 64)
	}
	n := runtime.NumCPU()
	d["threads"] = strconv.Itoa(n)
	buf := make([][6]uint32, n)
	lib, e := syscall.LoadDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "powrprof.dll"))
	if e != nil {
		return
	}
	defer lib.Release()
	p, e := lib.FindProc("CallNtPowerInformation")
	if e != nil {
		return
	}
	status, _, _ := p.Call(11, 0, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(n*24))
	if status == 0 {
		var sum uint64
		count := 0
		for _, v := range buf {
			if v[2] > 0 {
				sum += uint64(v[2])
				count++
			}
		}
		if count > 0 {
			d["cpuMHz"] = strconv.Itoa(int(sum) / count)
		}
	}
}
