package main

import (
	"bufio"
	"crypto/subtle"
	"math"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type helperSession struct {
	listener *net.TCPListener
	conn     net.Conn
	access   string
	last     time.Time
	values   map[string]string
	status   string
}

var sampler struct {
	sync.Mutex
	active *helperSession
	status string
	retry  time.Time
}

func stopLocked() {
	if s := sampler.active; s != nil {
		s.listener.Close()
		if s.conn != nil {
			s.conn.Close()
		}
	}
	sampler.active = nil
}
func stopHelper() {
	sampler.Lock()
	defer sampler.Unlock()
	stopLocked()
	sampler.status = ""
	sampler.retry = time.Time{}
}
func (s *helperSession) fail(msg string) {
	sampler.Lock()
	defer sampler.Unlock()
	if sampler.active != s {
		return
	}
	stopLocked()
	sampler.status = msg
	sampler.retry = time.Now().Add(time.Minute)
}
func startLocked(elevate bool) {
	stopLocked()
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		sampler.status = "无法建立本机采集通道"
		sampler.retry = time.Now().Add(time.Minute)
		return
	}
	s := &helperSession{listener: l, access: token(), status: "正在启动内置采集器"}
	sampler.active = s
	go s.run(elevate)
}
func (s *helperSession) run(elevate bool) {
	if msg := launchCollector(strconv.Itoa(s.listener.Addr().(*net.TCPAddr).Port), s.access, elevate); msg != "" {
		s.fail(msg)
		return
	}
	s.listener.SetDeadline(time.Now().Add(15 * time.Second))
	for {
		c, err := s.listener.Accept()
		if err != nil {
			s.fail("采集器未连接，请检查文件完整性和 .NET Framework 4.7.2")
			return
		}
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		scan := bufio.NewScanner(c)
		scan.Buffer(make([]byte, 8192), 8192)
		if !scan.Scan() || subtle.ConstantTimeCompare(scan.Bytes(), []byte(s.access)) != 1 {
			c.Close()
			continue
		}
		s.listener.Close()
		sampler.Lock()
		if sampler.active != s {
			sampler.Unlock()
			c.Close()
			return
		}
		s.conn = c
		sampler.Unlock()
		for {
			c.SetReadDeadline(time.Now().Add(20 * time.Second))
			if !scan.Scan() {
				s.fail("采集器断开，请检查系统驱动或重新开启读取")
				return
			}
			v, status := parseReading(scan.Text())
			sampler.Lock()
			if sampler.active != s {
				sampler.Unlock()
				return
			}
			s.values = v
			s.status = status
			s.last = time.Now()
			sampler.Unlock()
		}
	}
}
func parseReading(line string) (map[string]string, string) {
	v := map[string]string{}
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return v, "采集器未返回有效数据"
	}
	for _, f := range fields[2:] {
		k, raw, ok := strings.Cut(f, "=")
		if !ok {
			continue
		}
		value, e := strconv.ParseFloat(raw, 64)
		if e != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}
		dec, limit := 1, 160.0
		switch k {
		case "cpuW":
			limit = 1500
		case "volts":
			dec = 3
			limit = 5
		case "rpm":
			dec = 0
			limit = 40000
		case "cpuTemp":
		default:
			if !strings.HasPrefix(k, "core") {
				continue
			}
			i, err := strconv.Atoi(k[4:])
			if err != nil || i < 0 || i >= 256 {
				continue
			}
			k = "core" + strconv.Itoa(i)
		}
		if value < 0 || value > limit || value == 0 && k != "rpm" {
			continue
		}
		v[k] = strconv.FormatFloat(value, 'f', dec, 64)
	}
	status := "内置采集 · 普通权限"
	if fields[1] == "admin" {
		status = "内置采集 · 已单独授权"
	}
	if v["cpuTemp"] == "" || v["cpuW"] == "" {
		if fields[0] == "missing" {
			status += " · 未检测到 PawnIO 驱动"
		} else if fields[1] != "admin" {
			status += " · 可尝试单独授权"
		} else {
			status += " · CPU 未返回全部指标"
		}
	}
	return v, status
}
func helperRead(d map[string]string) string {
	sampler.Lock()
	defer sampler.Unlock()
	if !extra.Load() {
		return "扩展传感器关闭"
	}
	if sampler.active == nil && time.Now().After(sampler.retry) {
		startLocked(false)
	}
	s := sampler.active
	if s == nil {
		return sampler.status
	}
	if !s.last.IsZero() && time.Since(s.last) > 4*time.Second {
		return "内置采集数据已过期"
	}
	for k, v := range s.values {
		d[k] = v
	}
	return s.status
}
