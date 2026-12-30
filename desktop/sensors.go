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
	n.Text = strings.TrimSpace(n.Text)
	switch strings.ToLower(n.Text) {
	case "cpu package power", "cpu package temperature", "cpu 封装", "cpu 封装功耗", "cpu 封装温度", "cpu (tctl/tdie)", "cpu package (tsvi)":
		n.Text = "CPU Package"
	case "gpu 核心电压", "gpu 电压":
		n.Text = "GPU Core Voltage"
	}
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
	if strings.HasPrefix(id, "/nvidiagpu/0/voltage/") && strings.Contains(strings.ToLower(n.Text), "core") {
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
		if k == "volts" && strings.HasSuffix(strings.TrimSpace(n.Value), "mV") && n.RawValue == nil {
			v /= 1000
		}
		if k == "cpuTemp" && strings.HasSuffix(strings.TrimSpace(n.Value), "°F") && n.RawValue == nil {
			v = (v - 32) / 1.8
		}
		if (k == "volts" && v > 5) || (k == "cpuTemp" && v > 160) {
			ok = false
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
	status := helperRead(d)
	d["sensorStatus"] = status
	if d["volts"] != "" && d["cpuTemp"] != "" && d["cpuW"] != "" && d["rpm"] != "" {
		return
	}
	primary := d
	fallback := map[string]string{}
	defer func() {
		gadgetSensors(fallback)
		for _, k := range []string{"volts", "rpm", "cpuTemp", "cpuW"} {
			if primary[k] == "" && fallback[k] != "" {
				primary[k] = fallback[k]
				primary["sensorStatus"] = status + " + " + fallback["sensorStatus"]
			}
		}
	}()
	d = fallback
	d["sensorStatus"] = "未连接到 LibreHardwareMonitor"
	r, e := localClient.Get("http://127.0.0.1:8085/data.json")
	if e != nil {
		localSensors(d)
		return
	}
	defer r.Body.Close()
	var data sensor
	if r.StatusCode == 200 && json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&data) == nil && len(data.Children) > 0 {
		collect(data, d)
		d["sensorStatus"] = "LibreHardwareMonitor · 本机 HTTP"
	} else {
		localSensors(d)
	}
}

func gadgetValue(name, value string, d map[string]string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	v := strings.TrimSpace(value)
	var id string
	switch {
	case strings.HasPrefix(name, "cpu") && (strings.Contains(name, "package") || strings.Contains(name, "封装") || strings.Contains(name, "tctl")):
		if strings.HasSuffix(v, "°C") || strings.HasSuffix(v, "°F") {
			id = "/cpu/0/temperature/0"
		} else if strings.HasSuffix(v, "W") && !strings.HasSuffix(v, "mW") {
			id = "/cpu/0/power/0"
		}
		name = "CPU Package"
	case strings.HasPrefix(name, "gpu") && (strings.Contains(name, "core voltage") || strings.Contains(name, "核心电压")) && strings.HasSuffix(v, "V"):
		id = "/nvidiagpu/0/voltage/0"
		name = "GPU Core"
	case strings.HasPrefix(name, "gpu") && strings.HasSuffix(v, "RPM"):
		id = "/nvidiagpu/0/fan/0"
	}
	if id == "" {
		return false
	}
	for _, u := range []string{"°C", "°F", "mV", "RPM", "V", "W"} {
		if strings.HasSuffix(v, u) {
			v = strings.TrimSpace(strings.TrimSuffix(v, u)) + " " + u
			break
		}
	}
	tmp := map[string]string{}
	collect(sensor{SensorId: id, Text: name, Value: v}, tmp)
	for k, x := range tmp {
		if d[k] == "" {
			d[k] = x
			return true
		}
	}
	return false
}
