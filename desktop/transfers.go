package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type pendingFile struct {
	owner, path string
	entry       Entry
	offset      int64
	touched     time.Time
	busy        bool
}

var pairingEpoch uint64
var uploads = map[string]*pendingFile{}

func discard(id string, p *pendingFile) {
	delete(uploads, id)
	os.Remove(p.path)
	os.Remove(filepath.Dir(p.path))
}
func expireUploads() {
	for range time.Tick(time.Minute) {
		mu.Lock()
		for id, p := range uploads {
			if !p.busy && time.Since(p.touched) > 30*time.Minute {
				discard(id, p)
			}
		}
		mu.Unlock()
	}
}
func publish(e Entry, path string) {
	if path != "" {
		files[e.ID] = path
	}
	feed = append([]Entry{e}, feed...)
	if len(feed) > 60 {
		delete(files, feed[60].ID)
		feed = feed[:60]
	}
}
func visible(e Entry, role string) bool { return role == "pc" || e.Target == role }
func channel(role string, r *http.Request) string {
	if role != "pc" {
		return role
	}
	if r.URL.Query().Get("to") == "app" {
		return "app"
	}
	return r.URL.Query().Get("to")
}
func authorized(role, k string) bool {
	return role == "pc" && k == admin || devices[role] != nil && k == role || role == "app" && paired != "" && digest([]byte(k)) == paired
}
func transfer(w http.ResponseWriter, r *http.Request, role string) {
	q := r.URL.Query()
	a := q.Get("a")
	k := r.Header.Get("X-Key")
	target := channel(role, r)
	generation := pairingEpoch
	fail := func(n int) { w.WriteHeader(n) }
	reply := func(v any) { json.NewEncoder(w).Encode(v) }
	switch r.URL.Path {
	case "/state":
		list := []Entry{}
		for _, e := range feed {
			if visible(e, role) {
				list = append(list, e)
			}
		}
		var info any
		if role == "pc" {
			info = map[string]any{"devices": deviceList(), "waiting": waiting, "linked": paired != "", "online": paired != "" && time.Since(lastMobile) < 7*time.Second, "battery": battery, "model": phone, "mode": activity, "service": mobileError == "", "instance": os.Getpid(), "appControl": appControl}
		}
		can := devices[role] != nil && devices[role].Control
		if role == "app" {
			can = appControl
		}
		reply([]any{list, can, stats(), role == "pc", stream != "", info})
		return
	case "/control":
		if role == "app" && !appControl || role != "app" && (devices[role] == nil || !devices[role].Control) {
			fail(403)
			return
		}
		control(a, q.Get("x"), q.Get("y"))
		if a == "lock" {
			for _, d := range devices {
				d.Control = false
			}
			appControl = false
		}
		return
	case "/download":
		for _, e := range feed {
			if e.ID == a && visible(e, role) && files[a] != "" {
				path := files[a]
				mu.Unlock()
				defer mu.Lock()
				w.Header().Set("Content-Type", "application/octet-stream")
				w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+escapeName(filepath.Base(path)))
				http.NewResponseController(w).SetWriteDeadline(time.Now().Add(12 * time.Hour))
				http.ServeFile(w, r, path)
				return
			}
		}
		fail(404)
		return
	case "/chunk", "/abort", "/offset":
		p := uploads[a]
		if p == nil && r.URL.Path == "/offset" {
			for _, item := range feed {
				if item.ID == a && visible(item, role) && item.Name != "" {
					reply(item.Size)
					return
				}
			}
		}
		if p == nil || p.owner != digest([]byte(k)) || p.busy {
			fail(409)
			return
		}
		if r.URL.Path == "/abort" {
			discard(a, p)
			return
		}
		if r.URL.Path == "/offset" {
			reply(p.offset)
			return
		}
		pos, err := strconv.ParseInt(q.Get("pos"), 10, 64)
		if err != nil || pos != p.offset {
			fail(409)
			return
		}
		if !hasSpace(filepath.Dir(p.path), uint64(p.entry.Size-p.offset)) {
			fail(507)
			return
		}
		p.busy = true
		defer func() { p.busy = false }()
		mu.Unlock()
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		mu.Lock()
		if generation != pairingEpoch || !authorized(role, k) || p.entry.Target == "app" && paired == "" || p.entry.Target != "app" && devices[p.entry.Target] == nil {
			discard(a, p)
			fail(403)
			return
		}
		if err != nil || digest(b) != r.Header.Get("X-SHA256") || int64(len(b)) > p.entry.Size-pos || len(b) == 0 && p.entry.Size != 0 {
			fail(400)
			return
		}
		f, err := os.OpenFile(p.path, os.O_WRONLY, 0600)
		if err == nil {
			_, err = f.WriteAt(b, pos)
			if e := f.Close(); err == nil {
				err = e
			}
		}
		if err != nil {
			fail(507)
			return
		}
		p.offset += int64(len(b))
		p.touched = time.Now()
		if p.offset == p.entry.Size {
			dest := filepath.Join(filepath.Dir(p.path), p.entry.Name)
			if os.Rename(p.path, dest) != nil {
				discard(a, p)
				fail(500)
				return
			}
			publish(p.entry, dest)
			delete(uploads, a)
		}
		reply(p.offset)
		return
	}
	if target != "app" && devices[target] == nil {
		fail(409)
		return
	}
	if target == "app" && paired == "" {
		fail(409)
		return
	}
	e := Entry{ID: token(), From: "手机", Target: target}
	if role == "pc" {
		e.From = "电脑"
	}
	if r.URL.Path == "/text" {
		mu.Unlock()
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
		mu.Lock()
		if err != nil || len(b) == 0 || generation != pairingEpoch || !authorized(role, k) || target == "app" && paired == "" || target != "app" && devices[target] == nil {
			fail(400)
			return
		}
		e.Text = string(b)
		publish(e, "")
		return
	}
	if !filepath.IsLocal(a) || a == "." || strings.ContainsAny(a, "/\\:<>|?*\"\x00\r\n") || len(a) > 220 || strings.HasSuffix(a, ".") || strings.HasSuffix(a, " ") || strings.EqualFold(a, ".partial") {
		fail(400)
		return
	}
	size, err := strconv.ParseInt(q.Get("size"), 10, 64)
	if r.URL.Path == "/file" {
		size = r.ContentLength
		err = nil
		if size > 4<<20 {
			fail(413)
			return
		}
	}
	if err != nil || size < 0 || len(uploads) >= 16 {
		fail(400)
		return
	}
	if !hasSpace(dir, uint64(size)) {
		fail(507)
		return
	}
	folder := filepath.Join(dir, e.ID[:12])
	if os.Mkdir(folder, 0700) != nil {
		fail(500)
		return
	}
	path := filepath.Join(folder, ".partial")
	if os.WriteFile(path, nil, 0600) != nil {
		os.Remove(folder)
		fail(500)
		return
	}
	e.Name = a
	e.Size = size
	p := &pendingFile{owner: digest([]byte(k)), path: path, entry: e, touched: time.Now()}
	if r.URL.Path == "/file" {
		mu.Unlock()
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		mu.Lock()
		dest := filepath.Join(folder, a)
		if err != nil || generation != pairingEpoch || !authorized(role, k) || target != "app" && devices[target] == nil || int64(len(b)) != size || os.WriteFile(path, b, 0600) != nil || os.Rename(path, dest) != nil {
			discard(e.ID, p)
			fail(400)
			return
		}
		publish(e, dest)
		return
	}
	uploads[e.ID] = p
	reply(e.ID)
}
