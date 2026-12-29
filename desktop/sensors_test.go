package main

import (
	"encoding/json"
	"testing"
)

func TestExtra(t *testing.T) {
	var root sensor
	err := json.Unmarshal([]byte(`{"Children":[{"SensorId":"/intelcpu/0/temperature/1","Text":"CPU Package","Value":"47.0 °C"},{"SensorId":"/intelcpu/0/power/0","Text":"CPU Package","RawValue":12.61},{"SensorId":"/nvidiagpu/0/voltage/0","Text":"GPU Core","Value":"0,640 V"}]}`), &root)
	m := map[string]string{}
	collect(root, m)
	if err != nil || m["cpuTemp"] != "47.0" || m["cpuW"] != "12.6" || m["volts"] != "0.640" {
		t.Fatal(err, m)
	}
}
