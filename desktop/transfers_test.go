package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const guest = "test-web"

func TestPairedTransfer(t *testing.T) {
	old := dir
	dir = t.TempDir()
	db = filepath.Join(t.TempDir(), "key")
	paired = digest([]byte("test-mobile"))
	feed = nil
	files = map[string]string{}
	uploads = map[string]*pendingFile{}
	defer func() {
		dir = old
		db = ""
		paired = ""
		feed = nil
		appControl = false
		devices = map[string]*Device{}
		files = map[string]string{}
		uploads = map[string]*pendingFile{}
	}()
	post := func(key, path, body, hash string, code int) string {
		r := httptest.NewRequest("POST", "http://localhost"+path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1000"
		r.Header.Set("X-Key", key)
		r.Header.Set("X-SHA256", hash)
		w := httptest.NewRecorder()
		if key == "test-mobile" {
			mobileHandle(w, r)
		} else if key == guest {
			mu.Lock()
			transfer(w, r, key)
			mu.Unlock()
		} else {
			handle(w, r)
		}
		if w.Code != code {
			t.Fatalf("%s got %v want %v", path, w.Code, code)
		}
		return strings.TrimSpace(w.Body.String())
	}
	devices[guest] = &Device{ID: guest}
	post("test-mobile", "/folder", "", "", 403)
	post("test-mobile", "/control?a=move", "", "", 403)
	post(admin, "/enable?to=app&a=on", "", "", 200)
	if !appControl {
		t.Fatal("permissions coupled")
	}
	post(guest, "/control?a=move", "", "", 403)
	post("test-mobile", "/text", "mobile-only", "", 200)
	if strings.Contains(post(guest, "/state", "", "", 200), "mobile-only") {
		t.Fatal("leak")
	}
	post(admin, "/start?a=..%2Fbad&to=app&size=2", "", "", 400)
	post(admin, "/start?a=..%5Cbad&to=app&size=2", "", "", 400)
	var id string
	json.Unmarshal([]byte(post(admin, "/start?a=data.bin&to=app&size=6", "", "", 200)), &id)
	post(guest, "/offset?a="+id, "", "", 409)
	post(admin, "/chunk?a="+id+"&pos=0", "abc", "bad", 400)
	post(admin, "/chunk?a="+id+"&pos=0", "abc", digest([]byte("abc")), 200)
	if post(admin, "/offset?a="+id, "", "", 200) != "3" {
		t.Fatal("offset")
	}
	post(admin, "/chunk?a="+id+"&pos=0", "abc", digest([]byte("abc")), 409)
	post(admin, "/chunk?a="+id+"&pos=3", "123", digest([]byte("123")), 200)
	post(guest, "/download?a="+id, "", "", 404)
	if post("test-mobile", "/download?a="+id, "", "", 200) != "abc123" {
		t.Fatal("download")
	}
	if b, e := os.ReadFile(files[id]); e != nil || string(b) != "abc123" {
		t.Fatal(e)
	}
	if !strings.Contains(post("test-mobile", "/state", "", "", 200), "data.bin") {
		t.Fatal("missing file")
	}
	json.Unmarshal([]byte(post("test-mobile", "/start?a=empty&size=0", "", "", 200)), &id)
	post("test-mobile", "/chunk?a="+id+"&pos=0", "", digest(nil), 200)
	post(admin, "/rotate", "", "", 200)
	post("test-mobile", "/state", "", "", 403)
}
func TestHardwareFallback(t *testing.T) {
	d := map[string]string{}
	collect(sensor{SensorId: "/nvidiagpu/0/fan/0", Value: "3400 RPM"}, d)
	if d["rpm"] != "3400" {
		t.Fatal(d)
	}
	if !strings.Contains(reason("access denied", 1), "权限") || strings.Contains(reason("unknown", 1), "权限") {
		t.Fatal("diagnostics")
	}
}
