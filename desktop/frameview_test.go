package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFrameView(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "game.csv")
	os.WriteFile(path, []byte("\ufeffApplication,ProcessID,SwapChain,TimeInSeconds,MsBetweenPresents\n"), 0600)
	var s frameLog
	d := map[string]string{}
	s.sample(dir, "712", d, time.Now())
	if d["fps"] != "" {
		t.Fatal("stale")
	}
	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
	for i := 1; i <= 120; i++ {
		fmt.Fprintf(f, "game,712,1,%.3f,8\n", float64(i)*0.008)
	}
	f.Close()
	s.sample(dir, "712", d, time.Now())
	if d["fps"] != "125" || d["low1"] != "125" || d["fpsSource"] != "NVIDIA FrameView" {
		t.Fatal(d)
	}
	d = map[string]string{}
	s.sample(dir, "712", d, time.Now().Add(3*time.Second))
	if d["fps"] != "" {
		t.Fatal("stale sample")
	}
	s.sample(dir, "9", d, time.Now())
	if d["fps"] != "" {
		t.Fatal("wrong PID")
	}
}
func TestLocalOnly(t *testing.T) {
	for _, path := range []string{"/trace-permission?a=request", "/frameview?a=pick"} {
		r := httptest.NewRequest("POST", path, nil)
		r.Header.Set("X-Key", guest)
		r.RemoteAddr = "127.0.0.1:7777"
		w := httptest.NewRecorder()
		handle(w, r)
		if w.Code != 403 {
			t.Fatal(path, w.Code)
		}
	}
}
