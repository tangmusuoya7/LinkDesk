# 从源码构建

使用 Linux、Go 1.24.4、Node.js、npm 和 Bash。首次构建需要联网下载 npm 和 Go 依赖。

在仓库根目录执行 `bash build.sh`。脚本构建两个前端入口，生成 desktop/index.html 和 android/assets/display.html，运行 Go 测试，交叉编译 LinkDesk.exe。独立执行 Go 测试之前请先完成前端构建。

Windows 运行时将 [Intel PresentMon 2.6.1](https://github.com/GameTechDev/PresentMon/releases/tag/v2.6.1) 的 PresentMon-2.6.1-x64.exe 重命名为 PresentMon.exe，放在 LinkDesk.exe 同目录。程序只接受以下 SHA-256 的发行文件。

`809c339627136cb618b1c702a330045614d90bed42a9a4c74f0d817d8142845a`

desktop/icon_windows_amd64.syso 是图标资源，来自同目录的 link.ico。需要更新时在 desktop 中运行 `go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico link.ico -o icon_windows_amd64.syso`。

Android 工具链见 android/BUILD.txt。完成前端构建并准备工具链后，进入 android 执行 `bash buildapk`。首次运行自动生成独立签名密钥。自行生成的签名不能覆盖其他密钥签名的 APK。不要提交签名文件或密码。分发第三方依赖时请一并保留 licenses 和 android 中的版权说明。

## 目录

- desktop 提供 Windows 主程序、网络协议和 Go 测试。Linux 入口仅用于测试，不采集硬件数据。
- ui 提供 React 面板、网页控制台、WebRTC 信令与分块发送代码。
- android 提供 Java 应用、证书绑定、镜像回退、文件和遥控界面。
- licenses 保存第三方声明。项目自身的许可见根目录 LICENSE。
