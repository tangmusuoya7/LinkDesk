package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"golang.org/x/crypto/nacl/secretbox"
	"io"
	"net"
	"net/http"

	"net/url"
	"os"
	"strconv"
	"time"
)

type Device struct {
	ID, Name        string
	Control, Online bool
	secret          [32]byte
	last            time.Time
	top, window     uint64
}
type Approval struct {
	ID, Name, Address string
	answer            chan bool
}

var waiting *Approval
var devices = map[string]*Device{}
var invitation *Device
var expires time.Time

func deviceList() []Device {
	out := []Device{}
	for _, d := range devices {
		d.Online = time.Since(d.last) < 9*time.Second
		out = append(out, *d)
	}
	return out
}
func ask(r *http.Request, name string) bool {
	if waiting != nil {
		return false
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	a := &Approval{token(), name, host, make(chan bool, 1)}
	waiting = a
	mu.Unlock()
	ok := false
	select {
	case ok = <-a.answer:
	case <-r.Context().Done():
	case <-time.After(55 * time.Second):
	}
	mu.Lock()
	if waiting != a {
		return false
	}
	waiting = nil
	return ok
}
func resetRequest() {
	if waiting != nil {
		select {
		case waiting.answer <- false:
		default:
		}
		waiting = nil
	}
	invitation = nil
	ticket = ""
}
func forget(id string) {
	delete(devices, id)
	keep := []Entry{}
	for _, e := range feed {
		if e.Target != id {
			keep = append(keep, e)
		} else {
			delete(files, e.ID)
		}
	}
	feed = keep
	for k, p := range uploads {
		if p.entry.Target == id && !p.busy {
			discard(k, p)
		}
	}
	signal()
}
func manage(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id := q.Get("id")
	switch q.Get("a") {
	case "cancel":
		resetRequest()
	case "accept", "reject":
		if waiting == nil || waiting.ID != id {
			w.WriteHeader(409)
			return
		}
		select {
		case waiting.answer <- q.Get("a") == "accept":
		default:
			w.WriteHeader(409)
		}
	case "remove":
		if id == "app" {
			if unpair() != nil {
				w.WriteHeader(500)
				return
			}
			pairingEpoch++
			appControl = false
			phone = ""
			lastMobile = time.Time{}
			clearRTC()
		} else if devices[id] == nil {
			w.WriteHeader(404)
			return
		}
		forget(id)
	case "allow", "deny":
		if devices[id] == nil {
			w.WriteHeader(404)
			return
		}
		devices[id].Control = q.Get("a") == "allow"
	default:
		w.WriteHeader(400)
	}
}
func newInvite() string {
	resetRequest()
	invitation = &Device{ID: token()}
	rand.Read(invitation.secret[:])
	expires = time.Now().Add(3 * time.Minute)
	return "join." + invitation.ID + "." + base64.RawURLEncoding.EncodeToString(invitation.secret[:])
}

// 64 requests may arrive out of order. Never run a sequence twice.
func (d *Device) accept(n uint64) bool {
	if n == 0 {
		return false
	}
	if n > d.top {
		d.window <<= n - d.top
		d.top = n
	}
	b := uint64(1) << (d.top - n)
	if b == 0 || d.window&b != 0 {
		return false
	}
	d.window |= b
	return true
}

type envelope struct {
	Path, Hash string
	Seq        uint64
}

func box(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("X-Session")
	deny := func() { w.WriteHeader(403) }
	mu.Lock()
	d := devices[id]
	join := invitation != nil && id == invitation.ID && time.Now().Before(expires)
	if join {
		d = invitation
	}
	mu.Unlock()
	if d == nil {
		deny()
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, (4<<20)+4096))
	if err != nil || len(raw) < 41 || raw[0]&128 != 0 {
		deny()
		return
	}
	nonce := [24]byte(raw[:24])
	plain, ok := secretbox.Open(nil, raw[24:], &nonce, &d.secret)
	if !ok {
		deny()
		return
	}
	line, body, ok := bytes.Cut(plain, []byte{'\n'})
	var h envelope
	if !ok || len(line) > 4096 || json.Unmarshal(line, &h) != nil {
		deny()
		return
	}
	u, err := url.ParseRequestURI("/" + h.Path)
	if err != nil {
		deny()
		return
	}
	mu.Lock()
	defer mu.Unlock()
	rec := &boxedResponse{header: make(http.Header), Code: http.StatusOK}
	if join {
		if invitation != d || time.Now().After(expires) || u.Path != "/join" || len(body) != 32 || len(devices) >= 16 || waiting != nil {
			deny()
			return
		}
		invitation = nil
		sessionID := token()
		name := "网页 · " + sessionID[:5]
		if !ask(r, name) {
			deny()
			return
		}
		session := &Device{ID: sessionID, Name: name, last: time.Now(), secret: [32]byte(body)}
		devices[session.ID] = session
		json.NewEncoder(rec).Encode(session.ID)
	} else {
		if devices[id] != d || !d.accept(h.Seq) {
			deny()
			return
		}
		d.last = time.Now()
		req := r.Clone(r.Context())
		req.URL = u
		req.Header = make(http.Header)
		req.Body = io.NopCloser(bytes.NewReader(body))
		req.ContentLength = int64(len(body))
		req.Header.Set("X-Key", id)
		req.Header.Set("X-SHA256", h.Hash)
		switch u.Path {
		case "/state", "/control", "/text", "/start", "/chunk", "/abort", "/offset":
			transfer(rec, req, id)
		case "/frames":
			encryptedFrames(w, req, d, nonce, false)
			return
		case "/monitor", "/view":
			panel(rec, req, false)
		case "/read":
			readPart(rec, req, id)
		default:
			deny()
			return
		}
		if devices[id] != d {
			deny()
			return
		}
	}
	mu.Unlock()
	defer mu.Lock()
	nonce[0] |= 128
	msg := make([]byte, 2, 2+rec.buffer.Len())
	binary.BigEndian.PutUint16(msg, uint16(rec.Code))
	msg = append(msg, rec.buffer.Bytes()...)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write(secretbox.Seal(nil, msg, &nonce, &d.secret))
}
func readPart(w http.ResponseWriter, r *http.Request, id string) {
	q := r.URL.Query()
	pos, err := strconv.ParseInt(q.Get("pos"), 10, 64)
	for _, e := range feed {
		if e.ID == q.Get("a") && e.Target == id && e.Name != "" && err == nil && pos >= 0 && pos <= e.Size {
			path := files[e.ID]
			mu.Unlock()
			defer mu.Lock()
			f, err := os.Open(path)
			if err != nil {
				w.WriteHeader(404)
				return
			}
			defer f.Close()
			n := min(e.Size-pos, 2<<20)
			data := make([]byte, n)
			if _, err = f.ReadAt(data, pos); err != nil {
				w.WriteHeader(409)
				return
			}
			w.Write(data)
			return
		}
	}
	w.WriteHeader(404)
}

// Buffer only bounded replies. File reads are chunked and video uses the
// streaming writer, so no plaintext body reaches the HTTP response writer.
type boxedResponse struct {
	header http.Header
	Code   int
	buffer bytes.Buffer
}

func (r *boxedResponse) Header() http.Header         { return r.header }
func (r *boxedResponse) WriteHeader(status int)      { r.Code = status }
func (r *boxedResponse) Write(b []byte) (int, error) { return r.buffer.Write(b) }
