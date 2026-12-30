package main

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFrames(t *testing.T) {
	s := series{}
	now := time.Now()
	for i := 0; i < 200; i++ {
		ms := 10
		if i < 2 {
			ms = 40
		}
		s.add(fmt.Sprintf("game,11,0x7,DXGI,0,0,0,%f,0,%d", float64(i)/100, ms), "11", now)
		s.add(fmt.Sprintf("other,22,0x9,DXGI,0,0,0,%f,0,1", float64(i)/100), "11", now)
	}
	d := map[string]string{}
	s.report(d, now)
	if d["fps"] != "100" || d["low1"] != "25" || d["frameMs"] != "10.00" || len(s) != 1 {
		t.Fatal(d)
	}
	d = map[string]string{}
	s.report(d, now.Add(2*time.Second))
	if len(d) > 0 {
		t.Fatal(d)
	}
}
func TestFolder(t *testing.T) {
	oldPaired := paired
	paired = "test"
	defer func() { paired = oldPaired }()
	old, oldDB := dir, db
	defer func() { dir = old; db = oldDB }()
	db = filepath.Join(t.TempDir(), "android.hash")
	path := t.TempDir()
	if saveFolder(path) != nil || dir != path {
		t.Fatal(dir)
	}
	if b, e := os.ReadFile(folderFile()); e != nil || string(b) != path {
		t.Fatal(e)
	}
	if saveFolder("relative") == nil || dir != path {
		t.Fatal("bad path")
	}
	for _, tc := range []struct {
		url, key string
		code     int
	}{{"/folder?a=reset", guest, 403}, {"/folder", guest, 403}, {"/folder", admin, 200}, {"/file?to=app&a=test.txt", admin, 200}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", tc.url, strings.NewReader("test"))
		r.RemoteAddr = "127.0.0.1:82"
		r.Header.Set("X-Key", tc.key)
		handle(w, r)
		if w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
	}
	hits, _ := filepath.Glob(filepath.Join(path, "*", "test.txt"))
	if len(hits) != 1 {
		t.Fatal(hits)
	}
}
