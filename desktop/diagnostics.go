package main

import (
	"strconv"
	"strings"
)

func reason(errText string, exit int) string {
	s := strings.ToLower(strings.ReplaceAll(errText, "\x00", ""))
	switch {
	case strings.Contains(s, "access denied") || strings.Contains(s, "access is denied") || strings.Contains(s, "performance log users") || strings.Contains(s, "insufficient privileges"):
		return "系统跟踪权限不足 · 可在电脑设置查看游戏帧率权限"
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
		d["missing"] = "未读到 " + strings.Join(missing, "、") + "。"
		switch d["sensorStatus"] {
		case "扩展传感器关闭":
			d["missing"] += "请在设置 → 内置硬件监测中开启读取。"
		case "未连接到 LibreHardwareMonitor":
			d["missing"] += "请运行 LibreHardwareMonitor 或在 HWiNFO 启用相应的小工具指标。游戏帧率授权与这些指标无关。"
		default:
			d["missing"] += "读数取决于传感器和驱动。帧率授权与这些指标无关。"
		}
	}
}
