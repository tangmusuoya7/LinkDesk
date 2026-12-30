package main

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

type point struct{ t, ms float64 }
type chain struct {
	last   time.Time
	frames []point
}
type series map[string]*chain

// PresentMon 2.6.1 --v1_metrics. Ignore unrelated processes and never forward titles.
func (s series) add(line, pid string, now time.Time) {
	row := strings.Split(strings.TrimSpace(line), ",")
	for i := 1; i+8 < len(row); i++ {
		if row[i] == pid && strings.HasPrefix(row[i+1], "0x") {
			row = row[i-1:]
			break
		}
	}
	if len(row) < 10 || row[1] != pid || !strings.HasPrefix(row[2], "0x") {
		return
	}
	t, e := strconv.ParseFloat(row[7], 64)
	ms, err := strconv.ParseFloat(row[9], 64)
	if e != nil || err != nil {
		return
	}
	s.push(row[2], t, ms, now)
}
func (s series) push(chainID string, t, ms float64, now time.Time) {
	if !(t >= 0 && t < 1e10 && ms > 0 && ms <= 60000) {
		return
	}
	c := s[chainID]
	if c == nil {
		if len(s) >= 64 {
			return
		}
		c = &chain{}
		s[chainID] = c
	}
	f := c.frames
	if len(f) > 0 && (t <= f[len(f)-1].t || now.Sub(c.last) > 2*time.Second) {
		f = nil
	}
	for len(f) > 0 && (t-f[0].t > 10 || len(f) >= 20000) {
		f = f[1:]
	}
	c.frames = append(f, point{t, ms})
	c.last = now
}
func (s series) report(d map[string]string, now time.Time) {
	var best []point
	var recent int
	for k, c := range s {
		if now.Sub(c.last) > 1500*time.Millisecond {
			delete(s, k)
			continue
		}
		f := c.frames
		n := len(f)
		i := n - 1
		for i > 0 && f[n-1].t-f[i-1].t < 1 {
			i--
		}
		if n-i > recent {
			best = f
			recent = n - i
		}
	}
	if recent < 2 {
		return
	}
	var sum float64
	for _, v := range best[len(best)-recent:] {
		sum += v.ms
	}
	mean := sum / float64(recent)
	d["fps"] = strconv.Itoa(int(math.Round(1000 / mean)))
	d["frameMs"] = strconv.FormatFloat(mean, 'f', 2, 64)
	d["fpsSource"] = "PresentMon"
	if len(best) < 100 {
		return
	}
	slow := make([]float64, len(best))
	for i, v := range best {
		slow[i] = v.ms
	}
	sort.Float64s(slow)
	count := (len(best) + 99) / 100
	sum = 0
	for _, v := range slow[len(slow)-count:] {
		sum += v
	}
	d["low1"] = strconv.Itoa(int(math.Round(1000 * float64(count) / sum)))
}

// Prefer PresentMon's column names. Versions that omit headers retain
// the legacy layout. Read the foreground PID only, not application names.
type frameColumns struct {
	pid, swap, clock, interval int
	known                      bool
}

func (c *frameColumns) ingest(s series, line, pid string, now time.Time) {
	row := strings.Split(strings.TrimSpace(line), ",")
	if len(row) < 4 {
		return
	}
	if !c.known {
		if pi := indexOf(row, "processid", "pid"); pi >= 0 {
			*c = frameColumns{pi, indexOf(row, "swapchainaddress", "swapchain"), indexOf(row, "timeinseconds", "timeinsec"), indexOf(row, "msbetweenpresents", "msbetweenpresents(ms)"), true}
			return
		}
	}
	if !c.known || c.swap < 0 || c.interval < 0 || c.clock < 0 {
		s.add(line, pid, now)
		return
	}
	// Some programs have a comma in their display name.
	if field(row, c.pid) != pid {
		if !strings.Contains(line, ","+pid+",") {
			return
		}
		s.add(line, pid, now)
		return
	}
	t, e := strconv.ParseFloat(field(row, c.clock), 64)
	ms, err := strconv.ParseFloat(field(row, c.interval), 64)
	chain := field(row, c.swap)
	if e == nil && err == nil && chain != "" {
		s.push(chain, t, ms, now)
	}
}
