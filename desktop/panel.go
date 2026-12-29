package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"
)

var screen []byte
var updated time.Time
var stream string
var sampleMu sync.Mutex
var sampled time.Time
var snapshot map[string]string

func panel(w http.ResponseWriter, r *http.Request, pc bool) {
	deny := func() { w.WriteHeader(403) }
	switch r.URL.Path {
	case "/monitor":
		mu.Unlock()
		defer mu.Lock()
		sampleMu.Lock()
		defer sampleMu.Unlock()
		if time.Since(sampled) > time.Second {
			snapshot = monitor()
			supplement(snapshot)
			mu.Lock()
			snapshot["system"] = stats()
			mu.Unlock()
			sampled = time.Now()
		}
		json.NewEncoder(w).Encode(snapshot)
	case "/begin":
		if !pc {
			deny()
			return
		}
		clearRTC()
		stream = token()
		screen = nil
		signal()
		json.NewEncoder(w).Encode(stream)
	case "/stop":
		if !pc {
			deny()
			return
		}
		if stream == r.Header.Get("X-Stream") {
			clearRTC()
			stream = ""
			screen = nil
			signal()
		}
	case "/push":
		id := r.Header.Get("X-Stream")
		if !pc || id == "" || id != stream {
			deny()
			return
		}
		mu.Unlock()
		defer mu.Lock()
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 6<<20))
		mu.Lock()
		defer mu.Unlock()
		if e != nil || id != stream || !bytes.HasPrefix(b, []byte{255, 216}) {
			w.WriteHeader(400)
			return
		}
		screen = b
		signal()
		updated = time.Now()
	case "/view":
		if len(screen) == 0 || time.Since(updated) > 4*time.Second {
			w.WriteHeader(204)
			return
		}
		b := screen
		mu.Unlock()
		defer mu.Lock()
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(b)
	}
}
