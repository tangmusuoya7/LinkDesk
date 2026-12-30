package main

import (
	_ "embed"
	"github.com/getlantern/systray"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed link.ico
var icon []byte

func browserWindow(url string) {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if !filepath.IsAbs(root) {
			continue
		}
		for _, browser := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
			cmd := exec.Command(filepath.Join(root, browser), "--app="+url, "--window-size=1190,820")
			if cmd.Start() == nil {
				go cmd.Wait()
				return
			}
		}
	}
	launch(url)
}
func run(s *http.Server, l net.Listener, url string) {
	go s.Serve(l)
	systray.Run(func() {
		systray.SetIcon(icon)
		systray.SetTooltip("LinkDesk · 文件互传")
		show := systray.AddMenuItem("打开 LinkDesk", "打开控制窗口")
		compat := systray.AddMenuItem("浏览器兼容模式", "无法共享窗口时使用 Edge 或 Chrome")
		folder := systray.AddMenuItem("打开接收目录", "查看已收到的文件")
		systray.AddSeparator()
		quit := systray.AddMenuItem("退出并断开连接", "停止服务")
		openWindow(url)
		go func() {
			for {
				select {
				case <-compat.ClickedCh:
					browserWindow(url)
				case <-show.ClickedCh:
					openWindow(url)
				case <-folder.ClickedCh:
					mu.Lock()
					path := dir
					mu.Unlock()
					openFolder(path)
				case <-quit.ClickedCh:
					systray.Quit()
					return
				}
			}
		}()
	}, func() { s.Close(); stopHelper(); stopPM() })
}
