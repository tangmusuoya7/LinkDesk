package main

import (
	"strings"
	"testing"
)

func TestCollector(t *testing.T) {
	d, s := parseReading("installed admin cpuTemp=64.28 cpuW=42.05 core0=59.5 core7=63 volts=0.732 rpm=2000 garbage=24")
	if len(d) != 6 || d["core7"] != "63.0" || d["volts"] != "0.732" || !strings.Contains(s, "已单独授权") {
		t.Fatal(d, s)
	}
	d, s = parseReading("missing user cpuW=NaN cpuTemp=-4 core256=55 volts=730 rpm=0")
	if len(d) != 1 || d["rpm"] != "0" || !strings.Contains(s, "PawnIO") {
		t.Fatal(d, s)
	}
}
