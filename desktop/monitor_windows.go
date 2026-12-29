package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

func monitor() map[string]string {
	d := map[string]string{}
	systemExtra(d)
	samplePM(d)
	nvFrames.sample(fvPath(), foreground(), d, time.Now())
	if d["fps"] == "" {
		if fps := foregroundFPS(); fps != "" {
			d["fps"] = fps
			d["fpsSource"] = "RTSS"
		}
	}
	paths := []string{filepath.Join(os.Getenv("SystemRoot"), "System32", "nvml.dll"), filepath.Join(os.Getenv("ProgramFiles"), "NVIDIA Corporation", "NVSMI", "nvml.dll")}
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			continue
		}
		lib, err := syscall.LoadDLL(path)
		if err != nil {
			continue
		}
		defer lib.Release()
		if !call(lib, "Init_v2") {
			continue
		}
		defer call(lib, "Shutdown")
		var dev uintptr
		if !call(lib, "DeviceGetHandleByIndex_v2", 0, uintptr(unsafe.Pointer(&dev))) {
			continue
		}
		var name [128]byte
		if call(lib, "DeviceGetName", dev, uintptr(unsafe.Pointer(&name)), 128) {
			d["gpu"] = string(bytes.TrimRight(name[:], "\x00"))
		}
		var util [2]uint32
		var temp, power uint32
		var mem [3]uint64
		var v uint32
		for i, key := range []string{"gpuMHz", "smMHz", "vramMHz"} {
			if call(lib, "DeviceGetClockInfo", dev, uintptr(i), uintptr(unsafe.Pointer(&v))) {
				d[key] = strconv.Itoa(int(v))
			}
		}
		for key, fn := range map[string]string{"fan": "DeviceGetFanSpeed", "limit": "DeviceGetEnforcedPowerLimit", "pcie": "DeviceGetCurrPcieLinkGeneration", "lanes": "DeviceGetCurrPcieLinkWidth"} {
			if call(lib, fn, dev, uintptr(unsafe.Pointer(&v))) {
				if key == "limit" {
					v /= 1000
				}
				d[key] = strconv.Itoa(int(v))
			}
		}
		fanInfo := [3]uint32{1<<24 | 12, 0, 0}
		if call(lib, "DeviceGetFanSpeedRPM", dev, uintptr(unsafe.Pointer(&fanInfo[0]))) {
			d["rpm"] = strconv.Itoa(int(fanInfo[2]))
		}
		var period uint32
		for key, fn := range map[string]string{"enc": "DeviceGetEncoderUtilization", "dec": "DeviceGetDecoderUtilization"} {
			if call(lib, fn, dev, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&period))) {
				d[key] = strconv.Itoa(int(v))
			}
		}

		if call(lib, "DeviceGetUtilizationRates", dev, uintptr(unsafe.Pointer(&util))) {
			d["bus"] = strconv.Itoa(int(util[1]))
			d["load"] = strconv.Itoa(int(util[0]))
		}
		if call(lib, "DeviceGetTemperature", dev, 0, uintptr(unsafe.Pointer(&temp))) {
			d["temp"] = strconv.Itoa(int(temp))
		}
		if call(lib, "DeviceGetPowerUsage", dev, uintptr(unsafe.Pointer(&power))) {
			d["watts"] = strconv.FormatFloat(float64(power)/1000, 'f', 2, 64)
		}
		if call(lib, "DeviceGetMemoryInfo", dev, uintptr(unsafe.Pointer(&mem))) {
			d["used"] = strconv.FormatFloat(float64(mem[2])/(1<<30), 'f', 1, 64)
			d["total"] = strconv.FormatFloat(float64(mem[0])/(1<<30), 'f', 1, 64)
		}
		break
	}
	return d
}
func foregroundFPS() string {
	hwnd, _, _ := u.NewProc("GetForegroundWindow").Call()
	var pid uint32
	u.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return ""
	}
	name, _ := syscall.UTF16PtrFromString("RTSSSharedMemoryV2")
	h, _, _ := kernel.NewProc("OpenFileMappingW").Call(4, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return ""
	}
	defer syscall.CloseHandle(syscall.Handle(h))
	view, e := syscall.MapViewOfFile(syscall.Handle(h), 4, 0, 0, 20)
	if e != nil {
		return ""
	}
	hdr := *(*[5]uint32)(unsafe.Pointer(view))
	syscall.UnmapViewOfFile(view)
	stride, off, n := uintptr(hdr[2]), uintptr(hdr[3]), uintptr(hdr[4])
	if hdr[0] != 0x52545353 || hdr[1]>>16 != 2 || stride < 280 || off < 20 || n > 4096 || off+n*stride > 128<<20 {
		return ""
	}
	view, e = syscall.MapViewOfFile(syscall.Handle(h), 4, 0, 0, off+n*stride)
	if e != nil {
		return ""
	}
	defer syscall.UnmapViewOfFile(view)
	tick, _, _ := kernel.NewProc("GetTickCount").Call()
	for i := uintptr(0); i < n; i++ {
		p := view + off + i*stride
		if *(*uint32)(unsafe.Pointer(p)) != pid {
			continue
		}
		t := *(*[3]uint32)(unsafe.Pointer(p + 268))
		dt := t[1] - t[0]
		if dt > 0 && dt < 10000 && uint32(tick)-t[1] < uint32(5*time.Second/time.Millisecond) {
			return strconv.Itoa(int((uint64(t[2])*1000 + uint64(dt)/2) / uint64(dt)))
		}
	}
	return ""
}

//go:uintptrescapes
func call(lib *syscall.DLL, name string, args ...uintptr) bool {
	p, e := lib.FindProc("nvml" + name)
	if e != nil {
		return false
	}
	r, _, _ := p.Call(args...)
	return r == 0
}
