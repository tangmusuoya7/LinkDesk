package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

var wmi struct {
	sync.Mutex
	next   time.Time
	values []sensor
}

// LibreHardwareMonitor WMI provider. No remote connections or elevation.
func localSensors(d map[string]string) {
	wmi.Lock()
	defer wmi.Unlock()
	if time.Now().After(wmi.next) {
		wmi.next = time.Now().Add(5 * time.Second)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoLogo", "-NonInteractive", "-NoProfile", "-Command", `$ErrorActionPreference='Stop';$v=@(Get-CimInstance -Namespace root/LibreHardwareMonitor -ClassName Sensor | Select-Object @{n="SensorId";e={$_.Identifier}},@{n="Text";e={$_.Name}},@{n="RawValue";e={$_.Value}});ConvertTo-Json -Compress -InputObject $v`)
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			b, e := cmd.Output()
			var vals []sensor
			if e == nil {
				json.Unmarshal(b, &vals)
			}
			wmi.Lock()
			defer wmi.Unlock()
			wmi.values = vals
			if len(vals) == 0 {
				wmi.next = time.Now().Add(time.Minute)
			}
		}()
	}
	if len(wmi.values) > 0 {
		d["sensorStatus"] = "LibreHardwareMonitor · WMI"
		for _, s := range wmi.values {
			collect(s, d)
		}
	}
}
