package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
)

var defaultDir string
var choosing atomic.Bool

func folderFile() string { return filepath.Join(filepath.Dir(db), "receive-folder") }
func saveFolder(path string) error {
	if db == "" || !filepath.IsAbs(path) || len(filepath.VolumeName(path)) > 2 {
		return errors.New("invalid location")
	}
	f, e := os.CreateTemp(path, ".linkdesk-check-*")
	if e != nil {
		return e
	}
	f.Close()
	if e = os.Remove(f.Name()); e != nil {
		return e
	}
	tmp, e := os.CreateTemp(filepath.Dir(db), "folder-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.WriteString(path)
	err := tmp.Close()
	if e != nil {
		return e
	}
	if err != nil {
		return err
	}
	if e = os.Rename(tmp.Name(), folderFile()); e == nil {
		dir = path
	}
	return e
}

// The caller holds mu. Drop it while the native picker waits for the user.
func folderAction(w http.ResponseWriter, a string) {
	switch a {
	case "open":
		if openFolder(dir) != nil {
			w.WriteHeader(500)
			return
		}
	case "pick", "reset":
		if !choosing.CompareAndSwap(false, true) {
			w.WriteHeader(409)
			return
		}
		defer choosing.Store(false)
		path := defaultDir
		if a == "pick" {
			mu.Unlock()
			path = pickFolder()
			mu.Lock()
		}
		if path != "" && saveFolder(path) != nil {
			w.WriteHeader(400)
			return
		}
	}
	json.NewEncoder(w).Encode(dir)
}
