package main

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// Offer and answer stay on the paired Android TLS channel and the loopback admin channel.
var rtc struct {
	ID, Offer, Answer string
	Seen              time.Time
}
var jpegViewers int

func clearRTC() { rtc.ID = ""; rtc.Offer = ""; rtc.Answer = "" }
func rtcSignal(w http.ResponseWriter, r *http.Request, host bool) {
	key := r.Header.Get("X-Key")
	mu.Unlock()
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 96<<10))
	mu.Lock()
	if err != nil || (!host && !authorized("app", key)) {
		w.WriteHeader(403)
		return
	}
	q := r.URL.Query()
	id := q.Get("id")
	if stream == "" || paired == "" || time.Since(rtc.Seen) > 8*time.Second {
		clearRTC()
	}
	if host {
		if q.Get("stream") != stream || stream == "" {
			w.WriteHeader(409)
			return
		}
		if len(b) > 0 && id != "" && id == rtc.ID {
			rtc.Answer = string(b)
		}
		offer := ""
		if rtc.Answer == "" {
			offer = rtc.Offer
		}
		json.NewEncoder(w).Encode(map[string]any{"id": rtc.ID, "offer": offer, "jpeg": jpegViewers})
		return
	}
	if stream != "" {
		if len(b) > 0 && len(id) == 24 {
			clearRTC()
			rtc.ID = id
			rtc.Offer = string(b)
		}
		if id == rtc.ID {
			rtc.Seen = time.Now()
			if q.Get("end") == "1" {
				clearRTC()
			}
		}
	}
	ans := ""
	if id == rtc.ID {
		ans = rtc.Answer
	}
	json.NewEncoder(w).Encode(map[string]any{"live": stream != "", "id": rtc.ID, "answer": ans})
}
