package main

import (
	"golang.org/x/sys/windows/registry"
	"strconv"
	"strings"
	"time"
)

func gadgetSensors(d map[string]string) {
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		k, e := registry.OpenKey(root, `SOFTWARE\HWiNFO64\VSB`, registry.QUERY_VALUE)
		if e != nil {
			continue
		}
		defer k.Close()
		stat, e := k.Stat()
		if e != nil || time.Since(stat.ModTime()) > 15*time.Second {
			continue
		}
		names, e := k.ReadValueNames(0)
		if e != nil {
			continue
		}
		found := false
		for _, key := range names {
			idx, err := strconv.Atoi(strings.TrimPrefix(key, "Label"))
			if !strings.HasPrefix(key, "Label") || err != nil || idx < 0 {
				continue
			}
			name, _, _ := k.GetStringValue(key)
			value, _, _ := k.GetStringValue("Value" + strconv.Itoa(idx))
			if gadgetValue(name, value, d) {
				found = true
			}
		}
		if found {
			if strings.HasPrefix(d["sensorStatus"], "未连接") {
				d["sensorStatus"] = "HWiNFO · 小工具"
			} else {
				d["sensorStatus"] += " + HWiNFO"
			}
			return
		}
	}
}
