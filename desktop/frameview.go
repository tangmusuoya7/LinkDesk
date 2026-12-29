package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var fvFolder atomic.Value

func fvPath() string   { s, _ := fvFolder.Load().(string); return s }
func fvConfig() string { return filepath.Join(filepath.Dir(db), "frameview-folder") }
func chooseFV(w http.ResponseWriter, a string) {
	if a == "pick" || a == "off" {
		if !choosing.CompareAndSwap(false, true) {
			w.WriteHeader(409)
			return
		}
		defer choosing.Store(false)
		path := ""
		if a == "pick" {
			mu.Unlock()
			path = pickFolderFor("选择 NVIDIA FrameView 的基准测试日志文件夹")
			mu.Lock()
			if path == "" {
				json.NewEncoder(w).Encode(fvPath())
				return
			}
			if !filepath.IsAbs(path) || len(filepath.VolumeName(path)) > 2 {
				w.WriteHeader(400)
				return
			}
		}
		if os.WriteFile(fvConfig(), []byte(path), 0600) != nil {
			w.WriteHeader(500)
			return
		}
		fvFolder.Store(path)
	}
	json.NewEncoder(w).Encode(fvPath())
}

type frameLog struct {
	file, pid string
	size      int64
	mod       time.Time
	data      series
	offset    int64
	header    []string
}

var nvFrames frameLog

func field(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}
func indexOf(header []string, names ...string) int {
	for i, name := range header {
		name = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")), " ", ""))
		for _, v := range names {
			if name == v {
				return i
			}
		}
	}
	return -1
}
func (s *frameLog) read(path, pid string, now time.Time) bool {
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return false
	}
	if path == s.file && pid == s.pid && info.Size() == s.size && info.ModTime().Equal(s.mod) {
		return false
	}
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	size := info.Size()
	if s.file != path || s.pid != pid || s.size > size || size == s.size {
		r := csv.NewReader(io.LimitReader(f, 65536))
		r.TrimLeadingSpace = true
		header, e := r.Read()
		if e != nil {
			return false
		}
		if indexOf(header, "processid", "pid") < 0 || indexOf(header, "msbetweenpresents", "msbetweenpresents(ms)") < 0 || indexOf(header, "timeinseconds", "timeinsec") < 0 {
			return false
		}
		*s = frameLog{file: path, pid: pid, header: header, offset: r.InputOffset(), data: series{}}
	}
	s.mod = info.ModTime()
	s.size = size
	start := max(s.offset, size-(2<<20))
	buf, e := io.ReadAll(io.NewSectionReader(f, start, size-start))
	if e != nil {
		return false
	}
	if start > s.offset {
		idx := bytes.IndexByte(buf, '\n')
		if idx < 0 {
			return false
		}
		start += int64(idx + 1)
		buf = buf[idx+1:]
	}
	end := bytes.LastIndexByte(buf, '\n')
	if end < 0 {
		return false
	}
	s.offset = start + int64(end+1)
	rd := csv.NewReader(bytes.NewReader(buf[:end+1]))
	rd.FieldsPerRecord = -1
	rd.TrimLeadingSpace = true
	pi := indexOf(s.header, "processid", "pid")
	ci := indexOf(s.header, "swapchain", "swapchainaddress")
	ti := indexOf(s.header, "timeinseconds", "timeinsec")
	mi := indexOf(s.header, "msbetweenpresents", "msbetweenpresents(ms)")
	found := false
	for {
		row, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil || field(row, pi) != pid {
			continue
		}
		t, err := strconv.ParseFloat(field(row, ti), 64)
		ms, e := strconv.ParseFloat(field(row, mi), 64)
		if err != nil || e != nil {
			continue
		}
		s.data.push(field(row, ci), t, ms, now)
		found = true
	}
	return found
}
func (s *frameLog) sample(dir, pid string, d map[string]string, now time.Time) {
	if dir == "" {
		*s = frameLog{}
		return
	}
	if s.pid != pid || filepath.Dir(s.file) != dir {
		*s = frameLog{}
	}
	d["frameView"] = "等待 FrameView 写入前台应用的逐帧 CSV"
	list, e := os.ReadDir(dir)
	if e != nil {
		d["frameView"] = "FrameView 目录不可用"
		return
	}
	var newest time.Time
	path := ""
	for _, entry := range list {
		name := strings.ToLower(entry.Name())
		if entry.IsDir() || !strings.HasSuffix(name, ".csv") || strings.Contains(name, "summary") {
			continue
		}
		info, e := entry.Info()
		if e == nil && info.Mode().IsRegular() && info.ModTime().After(newest) && now.Sub(info.ModTime()) < 5*time.Second {
			newest = info.ModTime()
			path = filepath.Join(dir, entry.Name())
		}
	}
	if path == "" {
		return
	}
	if path != s.file || s.pid != pid {
		// Establish a baseline. Never replay a completed benchmark as a current reading.
		if info, e := os.Stat(path); e == nil {
			*s = frameLog{file: path, pid: pid, size: info.Size(), mod: info.ModTime(), offset: info.Size()}
		}
		return
	}
	if s.header == nil {
		if info, e := os.Stat(path); e != nil || info.Size() <= s.size {
			return
		}
		f, e := os.Open(path)
		if e != nil {
			return
		}
		defer f.Close()
		r := csv.NewReader(io.LimitReader(f, 65536))
		h, e := r.Read()
		if e != nil || indexOf(h, "processid", "pid") < 0 || indexOf(h, "msbetweenpresents", "msbetweenpresents(ms)") < 0 || indexOf(h, "timeinseconds", "timeinsec") < 0 {
			d["frameView"] = "CSV 缺少逐帧字段"
			return
		}
		s.header = h
		s.data = series{}
	}
	s.read(path, pid, now)
	sample := map[string]string{}
	s.data.report(sample, now)
	if sample["fps"] != "" {
		delete(d, "low1")
		for k, v := range sample {
			d[k] = v
		}
		d["fpsSource"] = "NVIDIA FrameView"
		d["frameView"] = "正在读取 FrameView"
	}
}
