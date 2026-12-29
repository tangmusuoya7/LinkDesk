package main

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var extra atomic.Bool

func prefFile() string { return filepath.Join(filepath.Dir(db), "sensors.enabled") }

var localClient = http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: 400 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type sensor struct {
	SensorId, Text, Value string
	RawValue              any
	Children              []sensor
}

func collect(n sensor, d map[string]string) {
	id := strings.ToLower(n.SensorId)
	k := ""
	if strings.Contains(id, "cpu/") && (strings.EqualFold(n.Text, "CPU Package") || strings.EqualFold(n.Text, "Core (Tctl/Tdie)") || strings.EqualFold(n.Text, "Package")) {
		if strings.Contains(id, "/temperature/") {
			k = "cpuTemp"
		} else if strings.Contains(id, "/power/") {
			k = "cpuW"
		}
	}
	if strings.HasPrefix(id, "/nvidiagpu/0/voltage/") && (strings.EqualFold(n.Text, "GPU Core") || strings.EqualFold(n.Text, "GPU Voltage")) {
		k = "volts"
	}
	if strings.Contains(id, "gpu/0/fan/") && d["rpm"] == "" {
		k = "rpm"
	}
	if strings.Contains(id, "gpu/0/voltage/") && strings.Contains(strings.ToLower(n.Text), "core") {
		k = "volts"
	}
	if k != "" {
		var v float64
		ok := false
		if f, yes := n.RawValue.(float64); yes {
			v = f
			ok = true
		} else if fields := strings.Fields(n.Value); len(fields) > 0 {
			a, e := strconv.ParseFloat(strings.ReplaceAll(fields[0], ",", "."), 64)
			v = a
			ok = e == nil
		}
		if ok && !math.IsNaN(v) && (v > 0 && v < 1000 || k == "rpm" && v >= 0 && v < 30000) {
			dec := 1
			if k == "rpm" {
				dec = 0
			}
			if k == "volts" {
				dec = 3
			}
			d[k] = strconv.FormatFloat(v, 'f', dec, 64)
		}
	}
	for _, s := range n.Children {
		collect(s, d)
	}
}
func supplement(d map[string]string) {
	defer diagnose(d)
	d["sensorStatus"] = "扩展传感器关闭"
	if !extra.Load() {
		return
	}
	d["sensorStatus"] = "未连接到 LibreHardwareMonitor"
	r, e := localClient.Get("http://127.0.0.1:8085/data.json")
	if e != nil {
		localSensors(d)
		return
	}
	defer r.Body.Close()
	var data sensor
	if r.StatusCode == 200 && json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&data) == nil {
		collect(data, d)
		d["sensorStatus"] = "LibreHardwareMonitor · 本机 HTTP"
	} else {
		localSensors(d)
	}
}
