package main

import (
	"crypto/rand"
	"encoding/binary"
	"golang.org/x/crypto/nacl/secretbox"
	"net/http"
	"time"
)

var changed = make(chan struct{})
var number uint64

func signal() { number++; close(changed); changed = make(chan struct{}) }

// Caller holds mu. Each viewer takes the most recent complete frame.
// No per-client frame queue. Never block pairing or capture on a slow receiver.
func frames(w http.ResponseWriter, r *http.Request, mobile bool) {
	encryptedFrames(w, r, nil, [24]byte{}, mobile)
}
func encryptedFrames(w http.ResponseWriter, r *http.Request, d *Device, request [24]byte, mobile bool) {

	var count uint32
	if stream == "" || len(screen) == 0 || time.Since(updated) > 4*time.Second {
		w.WriteHeader(204)
		return
	}
	jpegViewers++
	defer func() { jpegViewers-- }()
	id, access := stream, r.Header.Get("X-Key")
	if mobile {
		access = digest([]byte(access))
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	rc := http.NewResponseController(w)
	var seen uint64
	var prefix [4]byte
	for stream == id && len(screen) > 0 && time.Since(updated) < 4*time.Second {
		if d != nil {
			if devices[d.ID] != d {
				return
			}
			d.last = time.Now()
		} else if mobile {
			if paired != access {
				return
			}
			lastMobile = time.Now()
		} else if admin != access {
			return
		}
		if seen == number {
			ch := changed
			mu.Unlock()
			select {
			case <-ch:
			case <-time.After(1200 * time.Millisecond):
			case <-r.Context().Done():
				mu.Lock()
				return
			}
			mu.Lock()
			continue
		}
		seen = number
		buf := screen
		mu.Unlock()
		if d != nil {
			var nonce [24]byte
			rand.Read(nonce[:])
			nonce[0] |= 128
			b := make([]byte, 28, 28+len(buf))
			copy(b, request[:])
			binary.BigEndian.PutUint32(b[24:], count)
			count++
			buf = secretbox.Seal(nonce[:], append(b, buf...), &nonce, &d.secret)
		}
		binary.BigEndian.PutUint32(prefix[:], uint32(len(buf)))
		rc.SetWriteDeadline(time.Now().Add(3500 * time.Millisecond))
		_, err := w.Write(prefix[:])
		if err == nil {
			_, err = w.Write(buf)
		}
		if err == nil {
			err = rc.Flush()
		}
		mu.Lock()
		if err != nil {
			return
		}
	}
}
