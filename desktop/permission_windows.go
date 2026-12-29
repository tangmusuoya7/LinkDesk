package main

import (
	"golang.org/x/sys/windows"
	"path/filepath"
	"regexp"
	"sync/atomic"
	"unsafe"
)

var prompting atomic.Bool

func textptr(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }
func tracePermission(change string) string {
	group, err := windows.StringToSid("S-1-5-32-559")
	if err != nil {
		return "无法检查性能日志组"
	}
	member, err := windows.Token(0).IsMember(group)
	if err != nil {
		return "无法检查当前登录令牌"
	}
	if member {
		return "当前会话已具备 Performance Log Users 组权限"
	}
	if change != "request" {
		return "当前登录令牌没有性能日志组权限。已授权时，请注销 Windows 后重新登录。"
	}
	if !prompting.CompareAndSwap(false, true) {
		return "请先完成电脑上的授权"
	}
	defer prompting.Store(false)
	tok, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return "无法识别当前账户"
	}
	defer tok.Close()
	user, err := tok.GetTokenUser()
	if err != nil {
		return "无法读取账户标识"
	}
	sid := user.User.Sid.String()
	if !regexp.MustCompile(`^S-1-[0-9]+(-[0-9]+)+$`).MatchString(sid) {
		return "账户标识无效"
	}
	box := u.NewProc("MessageBoxW")
	ok, _, _ := box.Call(0, uintptr(unsafe.Pointer(textptr("是否将当前 Windows 账户加入本机 Performance Log Users（性能日志用户）组？\n\n此权限长期有效，同一账户的其他程序也可使用性能跟踪。只提升这一次组变更操作，LinkDesk 仍使用普通权限。\n\n完成后请保存工作并注销 Windows，再重新登录。不会自动注销。"))), uintptr(unsafe.Pointer(textptr("LinkDesk · 帧率采集授权"))), 0x10000|0x100|0x24)
	if ok != 6 {
		return "已取消，权限未更改"
	}
	dir, e := windows.GetSystemDirectory()
	if e != nil {
		return "系统目录不可用"
	}
	// No HTTP arguments or user-supplied paths enter the command. Target the original account even when UAC uses another admin.
	command := `-NoLogo -NoProfile -Command "$ErrorActionPreference='Stop';try{Import-Module ($PSHOME+'\Modules\Microsoft.PowerShell.LocalAccounts\Microsoft.PowerShell.LocalAccounts.psd1');$g='S-1-5-32-559';$u='` + sid + `';if(@((Get-LocalGroupMember -SID $g).SID.Value) -notcontains $u){Add-LocalGroupMember -SID $g -Member $u};Write-Host '已加入性能日志用户组。请保存工作，注销 Windows 后重新登录。'}catch{Write-Host ('操作未完成 '+$_.Exception.Message)};Read-Host '按回车关闭'"`
	err = windows.ShellExecute(0, textptr("runas"), textptr(filepath.Join(dir, "WindowsPowerShell", "v1.0", "powershell.exe")), textptr(command), textptr(dir), 1)
	if err != nil {
		return "未获得授权，系统设置未更改"
	}
	return "请查看 PowerShell 中的结果。成功后请注销 Windows 并重新登录。"
}
