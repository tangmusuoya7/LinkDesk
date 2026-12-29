package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"fmt"
	qr "github.com/skip2/go-qrcode"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var pin, ticket, paired, db, mobileError string
var expiry, lastMobile time.Time
var battery, phone, activity string

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func mobileStart() error {
	root, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	root = filepath.Join(root, "LinkDesk")
	if err = os.MkdirAll(root, 0700); err != nil {
		return err
	}
	db = filepath.Join(root, "android.hash")
	b, _ := os.ReadFile(db)
	paired = string(b)
	path := filepath.Join(root, "device.key")
	der, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if e != nil {
			return e
		}
		der, e = x509.MarshalECPrivateKey(key)
		if e != nil {
			return e
		}
		if e = os.WriteFile(path, der, 0600); e != nil {
			return e
		}
	} else if e != nil {
		return e
	}
	key, e := x509.ParseECPrivateKey(der)
	if e != nil {
		return e
	}
	cert := &x509.Certificate{Subject: pkix.Name{CommonName: "LinkDesk"}, SerialNumber: big.NewInt(time.Now().UnixNano()), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, DNSNames: []string{"linkdesk.local"}}
	raw, e := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if e != nil {
		return e
	}
	pub, e := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if e != nil {
		return e
	}
	pin = digest(pub)
	l, e := tls.Listen("tcp4", ":39241", &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{raw}, PrivateKey: key}}})
	if e != nil {
		return e
	}
	srv := &http.Server{Handler: http.HandlerFunc(mobileHandle), ReadHeaderTimeout: 8 * time.Second, ReadTimeout: 120 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 20 * time.Second}
	go srv.Serve(l)
	return nil
}
func mobileHandle(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || (!ip.IsLoopback() && !ip.IsPrivate()) {
		w.WriteHeader(403)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	k := r.Header.Get("X-Key")
	if r.URL.Path == "/join" && ticket != "" && time.Now().Before(expiry) && k == ticket {
		id := token()
		d := digest([]byte(id))
		if os.WriteFile(db, []byte(d), 0600) != nil {
			w.WriteHeader(500)
			return
		}
		appControl = false
		keep := []Entry{}
		for _, entry := range feed {
			if entry.Target == "web" {
				keep = append(keep, entry)
			} else {
				delete(files, entry.ID)
			}
		}
		feed = keep
		for id, p := range uploads {
			if p.entry.Target == "app" && !p.busy {
				discard(id, p)
			}
		}
		pairingEpoch++
		paired = d
		clearRTC()
		signal()
		lastMobile = time.Time{}
		ticket = ""
		json.NewEncoder(w).Encode(id)
		return
	}
	if k == "" || digest([]byte(k)) != paired {
		w.WriteHeader(403)
		return
	}
	lastMobile = time.Now()
	battery = r.Header.Get("X-Battery")
	activity = r.URL.Path
	phone = "Android"
	if b, e := base64.StdEncoding.DecodeString(r.Header.Get("X-Model")); e == nil && len(b) > 0 && len(b) < 100 {
		phone = string(b)
	}
	if r.URL.Path == "/frames" {
		activity = "/view"
		frames(w, r, true)
		return
	}
	switch r.URL.Path {
	case "/live":
		activity = "/view"
		json.NewEncoder(w).Encode(stream != "")
	case "/rtc":
		activity = "/view"
		rtcSignal(w, r, false)
	case "/monitor", "/view":
		panel(w, r, false)
	case "/state", "/control", "/download", "/text", "/start", "/chunk", "/abort", "/offset":
		transfer(w, r, "app")
	default:
		w.WriteHeader(403)
	}
}
func mobileCodes(w http.ResponseWriter) {
	if mobileError != "" {
		http.Error(w, "Android service unavailable", 503)
		return
	}
	ticket = token()
	expiry = time.Now().Add(3 * time.Minute)
	codes := map[string]string{}
	ips, _ := net.InterfaceAddrs()
	for _, v := range ips {
		if n, ok := v.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			ip := n.IP.String()
			data, e := qr.Encode("LD3|"+ip+"|"+pin+"|"+ticket, qr.Medium, 360)
			if e == nil {
				codes[ip] = base64.StdEncoding.EncodeToString(data)
			}
		}
	}
	json.NewEncoder(w).Encode(codes)
}
func unpair() error {
	ticket = ""
	paired = ""
	if db != "" {
		if err := os.Remove(db); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
