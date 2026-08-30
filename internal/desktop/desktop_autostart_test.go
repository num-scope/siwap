package desktop

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestBundleAppPath 验证从可执行文件还原 .app 路径
func TestBundleAppPath(t *testing.T) {
	got := bundleAppPath("/Applications/Siwap.app/Contents/MacOS/siwap")
	want := filepath.FromSlash("/Applications/Siwap.app")
	if got != want {
		t.Fatalf("bundleAppPath = %q, want %q", got, want)
	}
	if bundleAppPath("/usr/local/bin/siwap") != "" {
		t.Fatal("plain binary should not look like an app bundle")
	}
}

// TestLaunchAgentPlist 验证 LaunchAgent 内容包含登录启动参数
func TestLaunchAgentPlist(t *testing.T) {
	body := launchAgentPlist(autostartLabel, launchProgramArgs("/Applications/Siwap.app"))
	for _, want := range []string{
		autostartLabel,
		"/usr/bin/open",
		"/Applications/Siwap.app",
		"<key>RunAtLoad</key>",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("plist missing %q\n%s", want, body)
		}
	}
}

// TestLinuxDesktopEntryQuotesSpacedPath 验证带空格路径被正确引用
func TestLinuxDesktopEntryQuotesSpacedPath(t *testing.T) {
	body := linuxDesktopEntry("Siwap", `/opt/Siwap App/siwap`)
	if !strings.Contains(body, `Exec="/opt/Siwap App/siwap"`) {
		t.Fatalf("desktop entry exec = %q", body)
	}
}

// TestWindowsRunValueQuotesSpacedPath 验证 Windows 启动项路径加引号
func TestWindowsRunValueQuotesSpacedPath(t *testing.T) {
	if got := windowsRunValue(`C:\Program Files\Siwap\siwap.exe`); got != `"C:\Program Files\Siwap\siwap.exe"` {
		t.Fatalf("windowsRunValue = %q", got)
	}
	if got := windowsRunValue(`C:\Siwap\siwap.exe`); got != `C:\Siwap\siwap.exe` {
		t.Fatalf("plain path should stay unquoted, got %q", got)
	}
}

// TestApplyLaunchAtLoginWritesLoginItem 验证开关会写入或删除当前平台的登录项
func TestApplyLaunchAtLoginWritesLoginItem(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("login item files are only used on darwin and linux")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	app := NewApp()
	if err := app.applyLaunchAtLogin(true); err != nil {
		t.Fatalf("enable launch at login: %v", err)
	}
	path := loginItemPath(t, home)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read login item: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("login item should not be empty")
	}
	if err := app.applyLaunchAtLogin(false); err != nil {
		t.Fatalf("disable launch at login: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("login item should be removed, stat err=%v", err)
	}
}

func loginItemPath(t *testing.T, home string) string {
	t.Helper()
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "LaunchAgents", autostartLabel+".plist")
	}
	return filepath.Join(home, ".config", "autostart", "siwap.desktop")
}
