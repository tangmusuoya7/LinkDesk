package main

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var pm struct {
	sync.Mutex
	pid              string
	data             series
	last, retry      time.Time
	running, closing bool
	status           string
	stop             chan struct{}
	done             chan struct{}
}

func foreground() string {
	hwnd, _, _ := u.NewProc("GetForegroundWindow").Call()
	var pid uint32
	u.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return strconv.Itoa(int(pid))
}
func samplePM(d map[string]string) {
	pid := foreground()
	pm.Lock()
	defer pm.Unlock()
	pm.last = time.Now()
	if !pm.closing && !pm.running && pm.last.After(pm.retry) {
		pm.running = true
		pm.stop = make(chan struct{})
		pm.done = make(chan struct{})
		pm.status = "等待前台游戏提交画面"
		pm.data = series{}
		go collectPM(pm.stop, pm.done)
	}
	if pm.pid != pid {
		pm.pid = pid
		pm.data = series{}
	}
	pm.data.report(d, pm.last)
	d["fpsStatus"] = pm.status
}
func stopPM() {
	pm.Lock()
	pm.closing = true
	done := pm.done
	if pm.running {
		close(pm.stop)
	}
	pm.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(4 * time.Second):
		}
	}
}
func collectPM(stop, done chan struct{}) {
	status := "PresentMon 未能启动"
	defer func() {
		pm.Lock()
		pm.running = false
		pm.status = status
		if status != "" {
			pm.retry = time.Now().Add(25 * time.Second)
		}
		close(done)
		pm.Unlock()
	}()
	exe, e := os.Executable()
	if e != nil {
		return
	}
	path := filepath.Join(filepath.Dir(exe), "PresentMon.exe")
	b, e := os.ReadFile(path)
	if e != nil || digest(b) != "809c339627136cb618b1c702a330045614d90bed42a9a4c74f0d817d8142845a" {
		status = "请完整解压原版 PresentMon.exe"
		return
	}
	name := "LinkDesk" + strconv.Itoa(os.Getpid())
	cmd := exec.Command(path, "--output_stdout", "--no_console_stats", "--v1_metrics", "--session_name", name, "--timed", "3600", "--terminate_after_timed")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, e := cmd.StdoutPipe()
	if e != nil || cmd.Start() != nil {
		return
	}
	finished := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(out)
		var columns frameColumns
		for sc.Scan() {
			line := strings.ReplaceAll(sc.Text(), "\x00", "")
			pm.Lock()
			columns.ingest(pm.data, line, pm.pid, time.Now())
			pm.Unlock()
		}
		finished <- cmd.Wait()
	}()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case e := <-finished:
			if e == nil {
				status = ""
			} else {
				status = reason(stderr.String(), cmd.ProcessState.ExitCode())
			}
			return
		case <-ticker.C:
			pm.Lock()
			idle := time.Since(pm.last) > 8*time.Second
			pm.Unlock()
			if !idle {
				continue
			}
		case <-stop:
		}
		status = ""
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		end := exec.CommandContext(ctx, path, "--session_name", name, "--terminate_existing_session")
		end.SysProcAttr = cmd.SysProcAttr
		end.Run()
		select {
		case <-finished:
		case <-time.After(time.Second):
			cmd.Process.Kill()
			<-finished
		}
		return
	}
}
