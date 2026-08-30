package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const autostartLabel = "app.siwap.desktop"

// applyLaunchAtLogin 按偏好同步操作系统的登录启动项
func (a *App) applyLaunchAtLogin(enabled bool) error {
	path, err := currentExecutablePath()
	if err != nil {
		return err
	}
	if enabled {
		return enableLaunchAtLogin(path)
	}
	return disableLaunchAtLogin()
}

// currentExecutablePath 返回用于登录启动的应用路径
func currentExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	if bundle := bundleAppPath(exe); bundle != "" {
		return bundle, nil
	}
	return exe, nil
}

// bundleAppPath 从 macOS 可执行文件还原 .app 包路径
func bundleAppPath(exe string) string {
	slash := filepath.ToSlash(filepath.Clean(exe))
	const marker = ".app/Contents/MacOS/"
	idx := strings.Index(slash, marker)
	if idx < 0 {
		return ""
	}
	return filepath.FromSlash(slash[:idx+len(".app")])
}

// launchProgramArgs 返回登录启动应执行的程序参数
func launchProgramArgs(target string) []string {
	if strings.HasSuffix(strings.ToLower(target), ".app") {
		return []string{"/usr/bin/open", "-a", target}
	}
	return []string{target}
}

// launchAgentPlist 生成 macOS LaunchAgent 配置
func launchAgentPlist(label string, args []string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>`)
	b.WriteString(xmlEscape(label))
	b.WriteString(`</string>
	<key>RunAtLoad</key>
	<true/>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
	<key>ProcessType</key>
	<string>Interactive</string>
	<key>ProgramArguments</key>
	<array>
`)
	for _, arg := range args {
		b.WriteString("\t\t<string>")
		b.WriteString(xmlEscape(arg))
		b.WriteString("</string>\n")
	}
	b.WriteString(`	</array>
</dict>
</plist>
`)
	return b.String()
}

// linuxDesktopEntry 生成 XDG 开机启动桌面项
func linuxDesktopEntry(name, execPath string) string {
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Version=1.0
Name=%s
Comment=Siwap desktop workspace switcher
Exec=%s
Terminal=false
X-GNOME-Autostart-enabled=true
`, name, desktopExecPath(execPath))
}

// desktopExecPath 按桌面项规则引用可执行路径
func desktopExecPath(path string) string {
	if strings.ContainsAny(path, " \t\"'\\") {
		return strconv.Quote(path)
	}
	return path
}

// windowsRunValue 生成 Windows 登录启动注册表值
func windowsRunValue(path string) string {
	if strings.ContainsAny(path, " \t") {
		return `"` + path + `"`
	}
	return path
}

func xmlEscape(value string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return replacer.Replace(value)
}

func removeFileIfExists(path string) error {
	err := os.Remove(path)
	if err == nil || os.IsNotExist(err) {
		return nil
	}
	return err
}
