package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	qr "github.com/skip2/go-qrcode"

	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"sync"
	"time"
)

//go:embed index.html
var page []byte

func token() string {
	var b [24]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}

var admin = token()

var mu sync.Mutex
var appControl bool

func escapeName(s string) string { return url.PathEscape(s) }

var addresses []string
var dir string

type Entry struct {
	ID, Name, Text, From, Target string
	Size                         int64
}

var feed = []Entry{}
var files = map[string]string{}

func handle(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src blob: data:; frame-ancestors 'none'; base-uri 'none'")
	h.Set("Referrer-Policy", "same-origin")
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	local := ip.IsLoopback()
	deny := func() { http.Error(w, "Access denied", 403) }
	if !local && !ip.IsPrivate() {
		deny()
		return
	}
	if r.URL.Path == "/linkdesk-06.png" {
		h.Set("Content-Type", "image/png")
		w.Write(logo)
		return
	}
	if r.URL.Path == "/favicon.ico" || r.URL.Path == "/linkdesk.ico" {
		h.Set("Content-Type", "image/x-icon")
		w.Write(icon)
		return
	}
	if r.URL.Path == "/" {
		h.Set("Content-Type", "text/html;charset=utf-8")
		w.Write(page)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host {
		deny()
		return
	}
	if r.URL.Path == "/box" {
		box(w, r)
		return
	}
	k := r.Header.Get("X-Key")
	if r.URL.Path == "/download" && k == "" {
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if r.ParseForm() != nil {
			deny()
			return
		}
		k = r.PostForm.Get("key")
	}
	pc := local && k == admin
	mu.Lock()
	defer mu.Unlock()
	if !pc {
		deny()
		return
	}
	q := r.URL.Query()
	a := q.Get("a")
	h.Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/frames":
		frames(w, r, false)
	case "/collector":
		if !pc || a != "grant" {
			deny()
			return
		}
		mu.Unlock()
		defer mu.Lock()
		json.NewEncoder(w).Encode(requestCollector())
	case "/sensors":
		if !pc || db == "" {
			deny()
			return
		}
		if a == "on" {
			if os.WriteFile(prefFile(), []byte("1"), 0600) != nil {
				w.WriteHeader(500)
				return
			}
			extra.Store(true)
		}
		if a == "off" {
			if e := os.Remove(prefFile()); e != nil && !os.IsNotExist(e) {
				w.WriteHeader(500)
				return
			}
			extra.Store(false)
			stopHelper()
		}
		json.NewEncoder(w).Encode(extra.Load())
	case "/monitor", "/begin", "/stop", "/push", "/view":
		panel(w, r, pc)
	case "/rtc-host":
		if !pc {
			deny()
			return
		}
		rtcSignal(w, r, true)
	case "/android":
		if !pc {
			deny()
			return
		}
		mobileCodes(w)
	case "/devices":
		manage(w, r)
	case "/pair":
		if !pc {
			deny()
			return
		}
		invite := newInvite()
		pairs := map[string]string{}
		for _, addr := range addresses {
			link := addr + "#" + invite
			b, e := qr.Encode(link, qr.Medium, 256)
			if e == nil {
				pairs[link] = base64.StdEncoding.EncodeToString(b)
			}
		}
		json.NewEncoder(w).Encode(pairs)
	case "/rotate":
		if !pc {
			deny()
			return
		}
		if unpair() != nil {
			w.WriteHeader(500)
			return
		}
		pairingEpoch++
		resetRequest()
		devices = map[string]*Device{}
		clearRTC()
		screen = nil
		signal()
		stream = ""

		appControl = false
		for id, p := range uploads {
			if !p.busy {
				discard(id, p)
			}
		}
		feed = []Entry{}
		files = map[string]string{}
	case "/enable":
		if !pc {
			deny()
			return
		}
		if q.Get("to") == "app" {
			appControl = a == "on"
		} else {
			deny()
		}
	case "/trace-permission":
		if !pc {
			deny()
			return
		}
		mu.Unlock()
		defer mu.Lock()
		json.NewEncoder(w).Encode(tracePermission(a))
	case "/frameview":
		if !pc || db == "" {
			deny()
			return
		}
		chooseFV(w, a)
	case "/folder":
		if !pc {
			deny()
			return
		}
		folderAction(w, a)
	case "/appearance":
		if !pc {
			deny()
			return
		}
		if a == "light" || a == "dark" {
			if e := os.WriteFile(filepath.Join(filepath.Dir(db), "appearance"), []byte(a), 0600); e != nil {
				w.WriteHeader(500)
				return
			}
		}
		b, _ := os.ReadFile(filepath.Join(filepath.Dir(db), "appearance"))
		json.NewEncoder(w).Encode(string(b))
	case "/state", "/control", "/download", "/text", "/file", "/start", "/chunk", "/abort", "/offset":
		transfer(w, r, "pc")
	default:
		http.NotFound(w, r)
	}
}
func main() {
	if nativeWindow() {
		return
	}
	home, e := os.UserHomeDir()
	if e != nil {
		panic(e)
	}
	dir = filepath.Join(home, "Downloads", "LinkDesk")
	defaultDir = dir
	if os.MkdirAll(dir, 0700) != nil {
		panic("Downloads unavailable")
	}
	l, e := net.Listen("tcp4", "0.0.0.0:0")
	if e != nil {
		panic(e)
	}
	port := fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
	ips, _ := net.InterfaceAddrs()
	for _, v := range ips {
		if n, ok := v.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			addresses = append(addresses, "http://"+n.IP.String()+":"+port+"/")
		}
	}
	link := "http://127.0.0.1:" + port + "/#" + admin
	fmt.Println("LinkDesk | Trusted private Wi-Fi only. Close this window to stop.\nPC only:", link, "\nFiles:", dir)
	if err := mobileStart(); err != nil {
		mobileError = err.Error()
		fmt.Println("Android:", err)
	}

	s := http.Server{Handler: http.HandlerFunc(handle), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, ReadTimeout: time.Hour}
	if db != "" {
		if path, err := os.ReadFile(folderFile()); err == nil && filepath.IsAbs(string(path)) && len(filepath.VolumeName(string(path))) <= 2 {
			dir = string(path)
		}
		if path, e := os.ReadFile(fvConfig()); e == nil && filepath.IsAbs(string(path)) && len(filepath.VolumeName(string(path))) <= 2 {
			fvFolder.Store(string(path))
		}
		b, _ := os.ReadFile(prefFile())
		extra.Store(string(b) == "1")
	}
	go expireUploads()
	run(&s, l, link)
}
