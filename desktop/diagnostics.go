package main

import (
	"strconv"
	"strings"
)

func reason(errText string, exit int) string {
	s := strings.ToLower(strings.ReplaceAll(errText, "\x00", ""))
	switch {
	case strings.Contains(s, "access denied") || strings.Contains(s, "access is denied") || strings.Contains(s, "performance log users") || strings.Contains(s, "insufficient privileges"):
		return "系统跟踪权限不足 · 检查 Performance Log Users"
	case strings.Contains(s, "invalid argument") || strings.Contains(s, "unrecognized"):
		return "PresentMon 参数不兼容"
	case strings.Contains(s, "already running"):
		return "采集会话已被占用"
	}
	return "PresentMon 退出 · 代码 " + strconv.Itoa(exit)
}
func diagnose(d map[string]string) {
	missing := []string{}
	for _, f := range [][2]string{{"cpuTemp", "CPU 温度"}, {"cpuW", "CPU 功耗"}, {"volts", "GPU 电压"}, {"rpm", "风扇 RPM"}} {
		if d[f[0]] == "" {
			missing = append(missing, f[1])
		}
	}
	if len(missing) > 0 {
		d["missing"] = "未读到 " + strings.Join(missing, "、") + "。请检查本机扩展传感器和硬件支持。"
	}
}
