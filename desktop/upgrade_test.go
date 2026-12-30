package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"golang.org/x/crypto/nacl/secretbox"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHeadersAndGadget(t *testing.T) {
	d := map[string]string{}
	var c frameColumns
	s := series{}
	now := time.Now()
	c.ingest(s, "Application,ProcessID,SwapChainAddress,MsBetweenPresents,TimeInSeconds", "21", now)
	for i := 0; i < 128; i++ {
		c.ingest(s, fmt.Sprintf("game,21,0x8,8,%f", float64(i)*.008), "21", now)
	}
	s.report(d, now)
	gadgetValue("CPU Package", "131 °F", d)
	gadgetValue("GPU Core Voltage", "640 mV", d)
	gadgetValue("CPU Package Power", "10,2 W", d)
	if d["fps"] != "125" || d["cpuTemp"] != "55.0" || d["volts"] != "0.640" || d["cpuW"] != "10.2" {
		t.Fatal(d)
	}
}
func TestDeviceBoundary(t *testing.T) {
	old := devices
	prev := feed
	defer func() { devices = old; feed = prev }()
	d := &Device{ID: token()}
	rand.Read(d.secret[:])
	devices = map[string]*Device{d.ID: d}
	feed = []Entry{{Target: "other", Text: "other-only"}, {Target: d.ID, Text: "visible"}}
	var n [24]byte
	rand.Read(n[:])
	n[0] &= 127
	msg := secretbox.Seal(n[:], []byte("{\"Path\":\"state\",\"Seq\":1}\n"), &n, &d.secret)
	post := func(data []byte, code int) []byte {
		r := httptest.NewRequest("POST", "/box", bytes.NewReader(data))
		r.RemoteAddr = "192.168.1.4:9080"
		r.Header.Set("X-Session", d.ID)
		w := httptest.NewRecorder()
		handle(w, r)
		if w.Code != code {
			t.Fatal(w.Code, code)
		}
		return w.Body.Bytes()
	}
	reply := post(msg, 200)
	n[0] |= 128
	b, ok := secretbox.Open(nil, reply, &n, &d.secret)
	if !ok || !strings.Contains(string(b), "visible") || strings.Contains(string(b), "other-only") {
		t.Fatal("isolation")
	}
	post(msg, 403)
	msg[31] ^= 1
	post(msg, 403)
	forget(d.ID)
	post(msg, 403)
	if len(feed) != 1 || feed[0].Target != "other" {
		t.Fatal(feed)
	}
}

func TestPairDecision(t *testing.T) {
	oldDB, oldKey, oldTicket, oldExpiry := db, paired, ticket, expiry
	defer func() { db, paired, ticket, expiry = oldDB, oldKey, oldTicket, oldExpiry }()
	db = t.TempDir() + "/android.hash"
	paired = "prior"
	for _, decision := range []string{"reject", "accept"} {
		ticket = token()
		expiry = time.Now().Add(time.Minute)
		req := httptest.NewRequest("POST", "/join", nil)
		req.RemoteAddr = "192.168.1.4:80"
		req.Header.Set("X-Key", ticket)
		w := httptest.NewRecorder()
		done := make(chan bool)
		go func() { mobileHandle(w, req); close(done) }()
		id := ""
		for i := 0; i < 200; i++ {
			mu.Lock()
			if waiting != nil {
				id = waiting.ID
			}
			mu.Unlock()
			if id != "" {
				break
			}
			time.Sleep(time.Millisecond)
		}
		if id == "" {
			t.Fatal("missing request")
		}
		approve := httptest.NewRequest("POST", "/devices?a="+decision+"&id="+id, nil)
		approve.RemoteAddr = "127.0.0.1:100"
		approve.Header.Set("X-Key", admin)
		handle(httptest.NewRecorder(), approve)
		<-done
		if (decision == "accept") != (w.Code == 200) || (decision == "reject") != (paired == "prior") {
			t.Fatal(decision, w.Code)
		}
		again := httptest.NewRecorder()
		mobileHandle(again, req)
		if again.Code != 403 {
			t.Fatal("invitation reused")
		}
	}
}
