package main

import (
	_ "embed"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"
)

//go:embed helper.sha256
var manifest string

func requestCollector() string {
	if !extra.Load() {
		return "请先开启内置读取"
	}
	if !prompting.CompareAndSwap(false, true) {
		return "请先完成已打开的授权"
	}
	defer prompting.Store(false)
	ok, _, _ := u.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(textptr("仅以管理员权限运行 LinkDesk.Sensors.exe，用于读取 CPU 和显卡传感器。不会安装驱动或修改账户权限。关闭读取或退出托盘服务后结束。请确认已从可信来源解压到独立文件夹。"))), uintptr(unsafe.Pointer(textptr("LinkDesk · 授权硬件采集"))), 0x10000|0x100|0x24)
	if ok != 6 {
		return "已取消授权"
	}
	sampler.Lock()
	defer sampler.Unlock()
	if !extra.Load() {
		return "读取已关闭"
	}
	startLocked(true)
	return "请确认 Windows 授权提示，随后查看检测结果"
}
func launchCollector(port, access string, admin bool) string {
	exe, err := os.Executable()
	if err != nil {
		return "无法定位安装目录"
	}
	dir := filepath.Join(filepath.Dir(exe), "Sensors")
	bad := "内置模块不完整，请重新解压完整的 Windows 包"
	list := strings.Fields(manifest)
	entries, err := os.ReadDir(dir)
	if err != nil || len(list) < 4 || len(list) != 2*len(entries) {
		return bad
	}
	for i := 0; i < len(list); i += 2 {
		path := filepath.Join(dir, list[i+1])
		fi, err := os.Lstat(path)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > 16<<20 {
			return bad
		}
		b, err := os.ReadFile(path)
		if err != nil || digest(b) != list[i] {
			return bad
		}
	}
	path := filepath.Join(dir, "LinkDesk.Sensors.exe")
	if admin {
		err = windows.ShellExecute(0, textptr("runas"), textptr(path), textptr(port+" "+access), textptr(dir), 1)
		if err != nil {
			return "未获得授权，请关闭后重新开启普通读取"
		}
	} else {
		cmd := exec.Command(path, port, access)
		cmd.Dir = dir
		if cmd.Start() != nil {
			return "内置模块启动失败，请检查 .NET Framework"
		}
		go cmd.Wait()
	}
	return ""
}
