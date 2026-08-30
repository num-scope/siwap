package terminal

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	"siwap/internal/domain"
)

// TestSplitArgsPreservesQuotedValues 验证对应功能行为
func TestSplitArgsPreservesQuotedValues(t *testing.T) {
	got := splitArgs(`--title "Hello World" -e sh -lc 'pnpm dev'`)
	want := []string{"--title", "Hello World", "-e", "sh", "-lc", "pnpm dev"}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg %d=%q want %q; all=%#v", i, got[i], want[i], got)
		}
	}
}

// TestGhosttyLaunchArgsUseInlineConfigValues 验证对应功能行为
func TestGhosttyLaunchArgsUseInlineConfigValues(t *testing.T) {
	req := LaunchRequest{
		WorkingDir: "/tmp/siwap-project",
		Title:      "Claude Code",
		Command:    "claude",
	}

	got := ghosttyLaunchArgs(req, "/bin/zsh")
	want := []string{
		"--working-directory=/tmp/siwap-project",
		"--title=Claude Code",
		"-e",
		"/bin/zsh",
		"-lc",
		"claude",
	}

	if len(got) != len(want) {
		t.Fatalf("len=%d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg %d=%q want %q; all=%#v", i, got[i], want[i], got)
		}
	}
}

// TestRenderArgsKeepsPlaceholderValuesAtomic 验证对应功能行为
func TestRenderArgsKeepsPlaceholderValuesAtomic(t *testing.T) {
	req := LaunchRequest{
		WorkingDir: "/tmp/Siwap Project",
		Title:      "Claude Code",
		Command:    "claude --resume",
	}

	got := renderArgs(`--title {{title}} --cwd={{cwd}} -e sh -lc {{command}}`, req)
	want := []string{"--title", "Claude Code", "--cwd=/tmp/Siwap Project", "-e", "sh", "-lc", "claude --resume"}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg %d=%q want %q; all=%#v", i, got[i], want[i], got)
		}
	}
}

// TestRenderWorkingDirArgsSupportsSeparateInlineAndTemplateForms 验证对应功能行为
func TestRenderWorkingDirArgsSupportsSeparateInlineAndTemplateForms(t *testing.T) {
	req := LaunchRequest{WorkingDir: "/tmp/Siwap Project"}
	tests := []struct {
		name string
		flag string
		want []string
	}{
		{name: "separate", flag: "--working-directory", want: []string{"--working-directory", "/tmp/Siwap Project"}},
		{name: "inline", flag: "--working-directory=", want: []string{"--working-directory=/tmp/Siwap Project"}},
		{name: "template", flag: "--working-directory={{cwd}}", want: []string{"--working-directory=/tmp/Siwap Project"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderWorkingDirArgs(tt.flag, req)
			if len(got) != len(tt.want) {
				t.Fatalf("len=%d want %d: %#v", len(got), len(tt.want), got)
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Fatalf("arg %d=%q want %q; all=%#v", i, got[i], tt.want[i], got)
				}
			}
		})
	}
}

// TestTerminalShellCommandDoesNotEmbedRawControlCharacters 验证对应功能行为
func TestTerminalShellCommandDoesNotEmbedRawControlCharacters(t *testing.T) {
	req := LaunchRequest{
		WorkingDir: "/tmp/siwap-project",
		Title:      "Siwap siwap-123",
		Command:    "claude",
		Environment: map[string]string{
			"SIWAP_SESSION_ID": "siwap-123",
		},
	}

	got := terminalShellCommand(req)
	if strings.ContainsAny(got, "\033\007") {
		t.Fatalf("command should not embed raw terminal control bytes: %q", got)
	}
	for _, want := range []string{
		`printf '\033[3J\033[H\033[2J'`,
		`printf '\033]0;%s\007' 'Siwap siwap-123'`,
		`cd '/tmp/siwap-project'`,
		`export SIWAP_SESSION_ID='siwap-123'`,
		`claude`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("command %q does not contain %q", got, want)
		}
	}
}

// TestTerminalLauncherScriptRunsCleanExec 验证对应功能行为
func TestTerminalLauncherScriptRunsCleanExec(t *testing.T) {
	req := LaunchRequest{
		WorkingDir: "/tmp/siwap-project",
		Title:      "Siwap siwap-123",
		Command:    "codex --dangerously-bypass-approvals-and-sandbox",
		Environment: map[string]string{
			"SIWAP_SESSION_ID": "siwap-123",
		},
	}

	got := terminalLauncherScriptContent(req, "/bin/zsh")
	for _, want := range []string{
		`rm -f "$0"`,
		`printf '\033[3J\033[H\033[2J'`,
		`cd '/tmp/siwap-project' || exit $?`,
		`export SIWAP_SESSION_ID='siwap-123'`,
		`exec '/bin/zsh' -lc 'codex --dangerously-bypass-approvals-and-sandbox'`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("script %q does not contain %q", got, want)
		}
	}
}

// TestWindowsTerminalArgsKeepTabOpenInWorkingDirectory 验证对应功能行为
func TestWindowsTerminalArgsKeepTabOpenInWorkingDirectory(t *testing.T) {
	req := LaunchRequest{
		WorkingDir: `C:\Users\c\My Project`,
		Title:      "Claude Code",
		Command:    "claude",
	}

	got := windowsTerminalArgs(req, "cmd.exe")
	want := []string{"-w", "new", "--title", "Claude Code", "--startingDirectory", `C:\Users\c\My Project`, "--", "cmd.exe", "/K", "claude"}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg %d=%q want %q; all=%#v", i, got[i], want[i], got)
		}
	}
}

// TestWindowsShellCommandArgsKeepPowerShellOpen 验证 PowerShell 使用 -NoExit 而不是 cmd 的 /K
func TestWindowsShellCommandArgsKeepPowerShellOpen(t *testing.T) {
	got := windowsShellCommandArgs(`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`, "claude")
	want := []string{`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`, "-NoExit", "-Command", "claude"}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d: %#v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("arg %d=%q want %q", i, got[i], want[i])
		}
	}
}

// TestLinuxTerminalCandidatesPreferExplicitWorkingDirectory 验证对应功能行为
func TestLinuxTerminalCandidatesPreferExplicitWorkingDirectory(t *testing.T) {
	req := LaunchRequest{
		WorkingDir: "/home/c/My Project",
		Title:      "Claude Code",
		Command:    "claude",
	}
	got := linuxTerminalCandidates(req, "/bin/zsh")
	if len(got) < 2 {
		t.Fatalf("expected multiple candidates: %#v", got)
	}
	gnome := got[1]
	want := []string{"gnome-terminal", "--working-directory", "/home/c/My Project", "--title", "Claude Code", "--", "/bin/zsh", "-lc", "claude"}
	if len(gnome) != len(want) {
		t.Fatalf("len=%d want %d: %#v", len(gnome), len(want), gnome)
	}
	for i := range want {
		if gnome[i] != want[i] {
			t.Fatalf("arg %d=%q want %q; all=%#v", i, gnome[i], want[i], gnome)
		}
	}
}

// TestListDoesNotExposeGenericProcessAdapter 验证对应功能行为
func TestListDoesNotExposeGenericProcessAdapter(t *testing.T) {
	for _, adapter := range NewService().List() {
		if adapter.ID == "generic-process" {
			t.Fatal("generic shell process adapter should not be exposed")
		}
	}
}

// TestWorktreeSafeName 验证对应功能行为
func TestWorktreeSafeName(t *testing.T) {
	got := WorktreeSafeName("Claude Feature/One")
	if got != "claude-feature-one" {
		t.Fatalf("got %q", got)
	}
}

// TestFocusUnsupportedWithoutPID 验证对应功能行为
func TestFocusUnsupportedWithoutPID(t *testing.T) {
	result := NewService().Focus(domainSession("unknown-adapter", 0))
	if result.OK || result.Status != "unsupported" {
		t.Fatalf("unexpected focus result: %#v", result)
	}
}

// TestFocusDeadTrackedPidDoesNotRequestReopen 验证对应功能行为
func TestFocusDeadTrackedPidDoesNotRequestReopen(t *testing.T) {
	result := NewService().Focus(domainSession("custom-terminal", 999999))
	if !result.OK || result.Status != "unverified" {
		t.Fatalf("unexpected focus result: %#v", result)
	}
}

// TestCloseWithoutPIDRemovesOnly 验证对应功能行为
func TestCloseWithoutPIDRemovesOnly(t *testing.T) {
	result := NewService().Close(domainSession("ghostty", 0))
	if !result.OK || result.Status != "removed" {
		t.Fatalf("unexpected close result: %#v", result)
	}
}

// domainSession 构造测试用会话对象
func domainSession(adapterID string, pid int) domain.Session {
	return domain.Session{AdapterID: adapterID, PID: pid}
}

// TestMacTerminalLaunchScriptReusesDefaultWindowOnColdStart 冷启动应复用默认窗口并关掉多余窗口
func TestMacTerminalLaunchScriptReusesDefaultWindowOnColdStart(t *testing.T) {
	script := macTerminalLaunchScript("exec /bin/sh /tmp/siwap.sh")
	for _, want := range []string{
		`set terminalWasRunning to (exists process "Terminal")`,
		`set createdTab to do script commandText in window 1`,
		`close window winIdx saving no`,
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("launch script missing %q", want)
		}
	}
	if !strings.Contains(script, `set createdTab to do script commandText`) {
		t.Fatal("running Terminal should still open a new window with do script")
	}
}

// TestTerminalAppSurfaceAliveUsesWindowAndTab 按窗口和标签判断 Terminal.app 会话是否还在
func TestTerminalAppSurfaceAliveUsesWindowAndTab(t *testing.T) {
	session := domain.Session{Ref: domain.TerminalSessionRef{WindowID: "w1", TabID: "t1"}}
	if terminalAppSurfaceAlive(session, false, nil) {
		t.Fatal("Terminal.app quit should drop the session")
	}
	if terminalAppSurfaceAlive(session, true, nil) {
		t.Fatal("missing window should drop the session")
	}
	if !terminalAppSurfaceAlive(session, true, []terminalAppSurface{{WindowID: "w1", TabID: "t1"}}) {
		t.Fatal("matching tab should keep the session")
	}
	if terminalAppSurfaceAlive(session, true, []terminalAppSurface{{WindowID: "w1", TabID: "other"}}) {
		t.Fatal("other tab in the same window should drop the session")
	}
	if !terminalAppSurfaceAlive(session, true, []terminalAppSurface{{WindowID: "w1", TabID: ""}}) {
		t.Fatal("listed window without tab id should still keep the session")
	}
	windowOnly := domain.Session{Ref: domain.TerminalSessionRef{WindowID: "w1"}}
	if !terminalAppSurfaceAlive(windowOnly, true, []terminalAppSurface{{WindowID: "w1", TabID: "t1"}}) {
		t.Fatal("window id without tab id should still match")
	}
}

// TestGhosttySurfaceAliveUsesWindowTabAndTerminal 按 Ghostty 窗口/标签/终端判断会话是否还在
func TestGhosttySurfaceAliveUsesWindowTabAndTerminal(t *testing.T) {
	session := domain.Session{Ref: domain.TerminalSessionRef{WindowID: "w1", TabID: "t1", TerminalID: "term1"}}
	if ghosttySurfaceAlive(session, false, nil) {
		t.Fatal("Ghostty quit should drop the session")
	}
	if !ghosttySurfaceAlive(session, true, []ghosttySurface{{WindowID: "w1", TabID: "t1", TerminalID: "term1"}}) {
		t.Fatal("matching Ghostty terminal should keep the session")
	}
	if ghosttySurfaceAlive(session, true, []ghosttySurface{{WindowID: "w1", TabID: "t1", TerminalID: "other"}}) {
		t.Fatal("other Ghostty terminal should drop the session")
	}
	if !ghosttySurfaceAlive(session, true, []ghosttySurface{{WindowID: "w1", TabID: "t1", TerminalID: ""}}) {
		t.Fatal("listed surface without terminal id should still keep the session")
	}
	if !ghosttySurfaceAlive(session, true, []ghosttySurface{{WindowID: "w1", TabID: "", TerminalID: ""}}) {
		t.Fatal("listed window without tab/terminal id should still keep the session")
	}
}

// TestMissingTrackedSessionIDsSkipsFailedAndFreshSessions 失败会话和刚启动的会话不应被清理
func TestMissingTrackedSessionIDsSkipsFailedAndFreshSessions(t *testing.T) {
	now := time.Now()
	got := NewService().MissingTrackedSessionIDs([]domain.Session{
		{
			ID:        "failed",
			Status:    "failed",
			AdapterID: "terminal-app",
			Ref:       domain.TerminalSessionRef{WindowID: "1"},
			CreatedAt: now.Add(-time.Minute).Format(time.RFC3339),
		},
		{
			ID:        "launching",
			Status:    "launching",
			AdapterID: "custom-terminal",
			PID:       999999999,
			CreatedAt: now.Add(-time.Minute).Format(time.RFC3339),
		},
		{
			ID:        "fresh",
			Status:    "launched",
			AdapterID: "terminal-app",
			Ref:       domain.TerminalSessionRef{WindowID: "1"},
			CreatedAt: now.Format(time.RFC3339),
		},
		{
			ID:        "dead-pid",
			Status:    "launched",
			AdapterID: "custom-terminal",
			PID:       999999999,
			CreatedAt: now.Add(-time.Minute).Format(time.RFC3339),
		},
	}, now)
	if len(got) != 1 || got[0] != "dead-pid" {
		t.Fatalf("got %#v", got)
	}
}

// TestSessionWithinGraceUsesUpdatedAt 重开或刚写回窗口引用的会话不应立刻被清理
func TestSessionWithinGraceUsesUpdatedAt(t *testing.T) {
	now := time.Now()
	session := domain.Session{
		CreatedAt: now.Add(-time.Minute).Format(time.RFC3339),
		UpdatedAt: now.Format(time.RFC3339),
	}
	if !sessionWithinGrace(session, now) {
		t.Fatal("recently updated session should still be in grace")
	}
}

// TestMissingTrackedSessionIDsKeepsAliveProcessTree 启动器 PID 已退出时，进程树仍在则保留会话
func TestMissingTrackedSessionIDsKeepsAliveProcessTree(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("sleep not available")
	}
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	now := time.Now()
	got := NewService().MissingTrackedSessionIDs([]domain.Session{
		{
			ID:        "tree-alive",
			Status:    "launched",
			AdapterID: "custom-terminal",
			PID:       999999999,
			CreatedAt: now.Add(-time.Minute).Format(time.RFC3339),
			UpdatedAt: now.Add(-time.Minute).Format(time.RFC3339),
			Ref:       domain.TerminalSessionRef{ProcessTreePIDs: []int{cmd.Process.Pid}},
		},
	}, now)
	if len(got) != 0 {
		t.Fatalf("live process tree should keep the session, got %#v", got)
	}
}

// TestMissingByTrackedWindowsDoesNotDropOpenWindows 应用还在且能看到窗口时，不能因为列举为空或 tab 对不上就删会话
func TestMissingByTrackedWindowsDoesNotDropOpenWindows(t *testing.T) {
	sessions := []domain.Session{
		{ID: "keep", Ref: domain.TerminalSessionRef{WindowID: "10"}},
		{ID: "gone", Ref: domain.TerminalSessionRef{WindowID: "99"}},
	}
	windowID := func(surface terminalAppSurface) string { return surface.WindowID }

	if got := missingByTrackedWindows(true, 1, true, []terminalAppSurface{}, nil, sessions, windowID); len(got) != 0 {
		t.Fatalf("empty listing while GUI still has windows should keep sessions, got %#v", got)
	}
	if got := missingByTrackedWindows(true, 0, false, []terminalAppSurface{}, nil, sessions, windowID); len(got) != 0 {
		t.Fatalf("empty listing with unknown GUI count should keep sessions, got %#v", got)
	}
	if got := missingByTrackedWindows(true, 0, true, []terminalAppSurface{}, errors.New("osascript failed"), sessions, windowID); len(got) != 0 {
		t.Fatalf("listing error should keep sessions, got %#v", got)
	}

	got := missingByTrackedWindows(true, 0, true, []terminalAppSurface{{WindowID: "10", TabID: "other"}}, nil, sessions, windowID)
	if len(got) != 1 || got[0] != "gone" {
		t.Fatalf("open window should keep matching session even if tab id differs, got %#v", got)
	}

	got = missingByTrackedWindows(true, 0, true, []terminalAppSurface{{WindowID: "10"}}, nil, []domain.Session{
		{ID: "numeric", Ref: domain.TerminalSessionRef{WindowID: "010"}},
	}, windowID)
	if len(got) != 0 {
		t.Fatalf("numeric window ids should match, got %#v", got)
	}

	got = missingByTrackedWindows(false, 0, true, nil, nil, sessions, windowID)
	if len(got) != 2 {
		t.Fatalf("quit app should drop all tracked sessions, got %#v", got)
	}
	got = missingByTrackedWindows(true, 0, true, []terminalAppSurface{}, nil, sessions, windowID)
	if len(got) != 2 {
		t.Fatalf("empty listing and zero GUI windows should drop sessions, got %#v", got)
	}
}

