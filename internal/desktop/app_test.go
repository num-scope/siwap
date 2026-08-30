package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"siwap/internal/domain"
	"siwap/internal/session"
	"siwap/internal/terminal"
)

// TestSanitizeSettingsSection 验证对应功能行为
func TestSanitizeSettingsSection(t *testing.T) {
	for _, section := range []string{"general", "projects", "worktrees", "terminal", "ai"} {
		if got := sanitizeSettingsSection(section); got != section {
			t.Fatalf("sanitizeSettingsSection(%q) = %q", section, got)
		}
	}
	if got := sanitizeSettingsSection("bad"); got != "general" {
		t.Fatalf("sanitizeSettingsSection should fall back to general, got %q", got)
	}
}

// TestPrepareLaunchConversationUsesUserHome 验证对话分组始终在用户主目录启动
func TestPrepareLaunchConversationUsesUserHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	app := NewApp()
	prepared := app.prepareLaunch(session.LaunchRequest{
		HarnessID:    "codex",
		ProjectID:    domain.ConversationProjectID,
		WorkingDir:   filepath.Join(home, "ignored-project"),
		WorktreePath: filepath.Join(home, "ignored-worktree"),
	})
	if prepared.ProjectID != domain.ConversationProjectID {
		t.Fatalf("conversation project id = %q", prepared.ProjectID)
	}
	wantHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if prepared.WorkingDir != filepath.Clean(wantHome) {
		t.Fatalf("conversation working dir = %q, want %q", prepared.WorkingDir, filepath.Clean(wantHome))
	}
	if prepared.WorktreePath != "" {
		t.Fatalf("conversation worktree path should be cleared, got %q", prepared.WorktreePath)
	}
}

// TestParseSettingsTargetSupportsWorktreeCreate 验证对应功能行为
func TestParseSettingsTargetSupportsWorktreeCreate(t *testing.T) {
	target := parseSettingsTarget("worktrees:create")
	if target.Section != "worktrees" || target.Action != "create" {
		t.Fatalf("unexpected target: %#v", target)
	}
	if payload := settingsTargetPayload(target); payload != "worktrees:create" {
		t.Fatalf("payload=%q", payload)
	}
	if route := settingsWindowRoute(target); !strings.Contains(route, "section=worktrees") || !strings.Contains(route, "action=create") {
		t.Fatalf("route missing worktree create query: %q", route)
	}
}

// TestMainWindowSizeLimits 验证主窗口最大高度为屏幕高度、最大宽度为屏幕宽 1/4
func TestMainWindowSizeLimits(t *testing.T) {
	minWidth, maxWidth, minHeight, maxHeight := mainWindowSizeLimits(1920, 1080)
	if minWidth != 260 || maxWidth != 480 || minHeight != 620 || maxHeight != 1080 {
		t.Fatalf("1920x1080 limits = %d/%d/%d/%d", minWidth, maxWidth, minHeight, maxHeight)
	}
	minWidth, maxWidth, minHeight, maxHeight = mainWindowSizeLimits(800, 600)
	if minWidth != 200 || maxWidth != 200 || minHeight != 600 || maxHeight != 600 {
		t.Fatalf("800x600 limits = %d/%d/%d/%d", minWidth, maxWidth, minHeight, maxHeight)
	}
	minWidth, maxWidth, minHeight, maxHeight = mainWindowSizeLimits(0, 0)
	if minWidth != 260 || maxWidth != 320 || minHeight != 620 || maxHeight != 900 {
		t.Fatalf("fallback limits = %d/%d/%d/%d", minWidth, maxWidth, minHeight, maxHeight)
	}
}

// TestClampMainWindowWidth 验证宽度被限制在最小值和屏幕 1/4 之间
func TestClampMainWindowWidth(t *testing.T) {
	if got := clampMainWindowWidth(0, 260, 480); got != 320 {
		t.Fatalf("default width = %d", got)
	}
	if got := clampMainWindowWidth(900, 260, 480); got != 480 {
		t.Fatalf("oversize width = %d", got)
	}
	if got := clampMainWindowWidth(200, 260, 480); got != 260 {
		t.Fatalf("undersize width = %d", got)
	}
	if got := clampMainWindowWidth(0, 200, 200); got != 200 {
		t.Fatalf("narrow screen default width = %d", got)
	}
}

// TestSidebarWindowGeometryRestoresSavedFrame 验证启动时使用已保存的窗口位置和大小
func TestSidebarWindowGeometryRestoresSavedFrame(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	prefs := app.config.Preferences()
	prefs.WindowX = 120
	prefs.WindowY = 80
	prefs.WindowWidth = 300
	prefs.WindowHeight = 720
	prefs.WindowPositionSaved = true
	if _, err := app.config.UpdatePreferences(prefs); err != nil {
		t.Fatalf("UpdatePreferences: %v", err)
	}
	x, y, width, height := app.sidebarWindowGeometry()
	if x != 120 || y != 80 {
		t.Fatalf("saved position = %d,%d", x, y)
	}
	if width != 300 || height != 720 {
		t.Fatalf("saved size = %dx%d", width, height)
	}
}

// TestShouldRememberMainWindowFrameWaitsForRestore 启动恢复完成前不把默认位置写入配置
func TestShouldRememberMainWindowFrameWaitsForRestore(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	if app.shouldRememberMainWindowFrame() {
		t.Fatal("must not remember frame before restore")
	}
	app.windowFrameReady.Store(true)
	if !app.shouldRememberMainWindowFrame() {
		t.Fatal("must remember frame after restore")
	}
	app.autoHidePeeked.Store(true)
	if app.shouldRememberMainWindowFrame() {
		t.Fatal("must not remember peeked auto-hide frame")
	}
}

// TestRestoreMainWindowGeometryMarksFrameReadyWithoutWindow 无真实窗口时也要放开记忆，避免测试和无 GUI 路径卡死
func TestRestoreMainWindowGeometryMarksFrameReadyWithoutWindow(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	app.restoreMainWindowGeometry()
	if !app.windowFrameReady.Load() {
		t.Fatal("restore without window should mark frame ready")
	}
}

// TestReleaseRaisePinLockedClearsFlagWithoutWindow 无真实窗口时也能清掉展开浮层标记
func TestReleaseRaisePinLockedClearsFlagWithoutWindow(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	app.raisePinned.Store(true)
	app.releaseRaisePinLocked()
	if app.raisePinned.Load() {
		t.Fatal("raise pin should be cleared")
	}
}

// TestHandleMainWindowLostFocusReleasesWhenPeeked 收起细条后失焦要取消临时浮层
func TestHandleMainWindowLostFocusReleasesWhenPeeked(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	app.raisePinned.Store(true)
	app.autoHidePeeked.Store(true)
	app.handleMainWindowLostFocus()
	if app.raisePinned.Load() {
		t.Fatal("peeked window should not stay raise-pinned")
	}
}

// TestClampMainWindowHeight 验证高度上限为屏幕最大高度，不强制钉死当前位置
func TestClampMainWindowHeight(t *testing.T) {
	if got := clampMainWindowHeight(0, 620, 1080); got != 1080 {
		t.Fatalf("default height = %d", got)
	}
	if got := clampMainWindowHeight(700, 620, 1080); got != 700 {
		t.Fatalf("saved height should be kept = %d", got)
	}
	if got := clampMainWindowHeight(2000, 620, 1080); got != 1080 {
		t.Fatalf("oversize height = %d", got)
	}
}

// TestWailsUsableRectPrefersWorkArea 验证窗口限制使用系统可用区域
func TestWailsUsableRectPrefersWorkArea(t *testing.T) {
	got := wailsUsableRect(0, 0, 1920, 1080, 1920, 1080, 0, 25, 1920, 1055)
	if got.top != 25 || got.height != 1055 || got.width != 1920 {
		t.Fatalf("usable rect = %+v", got)
	}
	fallback := wailsUsableRect(0, 0, 1440, 900, 1440, 900, 0, 0, 0, 0)
	if fallback.width != 1440 || fallback.height != 900 {
		t.Fatalf("usable fallback = %+v", fallback)
	}
}

// TestCursorAtExactLeftEdge 验证对应功能行为
func TestCursorAtExactLeftEdge(t *testing.T) {
	tests := []struct {
		name      string
		x         int
		y         int
		left      int
		top       int
		height    int
		hasScreen bool
		want      bool
	}{
		{name: "primary left edge", x: 0, y: 100, left: 0, top: 0, height: 900, hasScreen: true, want: true},
		{name: "inside old hot zone but not exact edge", x: 1, y: 100, left: 0, top: 0, height: 900, hasScreen: true, want: false},
		{name: "secondary screen negative left edge", x: -1920, y: 100, left: -1920, top: 0, height: 900, hasScreen: true, want: true},
		{name: "not secondary screen edge", x: -1919, y: 100, left: -1920, top: 0, height: 900, hasScreen: true, want: false},
		{name: "outside vertical screen bounds", x: 0, y: -1, left: 0, top: 0, height: 900, hasScreen: true, want: false},
		{name: "fallback left", x: 0, y: 100, hasScreen: false, want: true},
		{name: "fallback not left", x: 1, y: 100, hasScreen: false, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cursorAtExactLeftEdge(tt.x, tt.y, tt.left, tt.top, tt.height, tt.hasScreen)
			if got != tt.want {
				t.Fatalf("cursorAtExactLeftEdge() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestCursorAtDockEdges 验证左右上三边的贴边判定
func TestCursorAtDockEdges(t *testing.T) {
	screen := screenRect{left: 0, top: 0, width: 1920, height: 1080}
	if !cursorAtDockEdge("left", 0, 100, screen, true) {
		t.Fatal("left edge should match x=0")
	}
	if cursorAtDockEdge("left", 1, 100, screen, true) {
		t.Fatal("left edge should not match x=1")
	}
	if !cursorAtDockEdge("right", 1919, 100, screen, true) {
		t.Fatal("right edge should match x=width-1")
	}
	if cursorAtDockEdge("right", 1918, 100, screen, true) {
		t.Fatal("right edge should not match inward pixels")
	}
	if !cursorAtDockEdge("top", 200, 0, screen, true) {
		t.Fatal("top edge should match y=0")
	}
	if cursorAtDockEdge("top", 200, 1, screen, true) {
		t.Fatal("top edge should not match y=1")
	}
	if cursorAtDockEdge("right", 1919, 100, screen, false) {
		t.Fatal("right edge without screen data should not match")
	}
}

// TestSnappedDockEdge 验证只有贴左或右边缘时才自动隐藏
func TestSnappedDockEdge(t *testing.T) {
	screen := screenRect{left: 0, top: 0, width: 1920, height: 1080}
	if edge, ok := snappedDockEdge(0, 320, screen); !ok || edge != "left" {
		t.Fatalf("left snap = %q %v", edge, ok)
	}
	if edge, ok := snappedDockEdge(1600, 320, screen); !ok || edge != "right" {
		t.Fatalf("right snap = %q %v", edge, ok)
	}
	if edge, ok := snappedDockEdge(400, 480, screen); ok {
		t.Fatalf("top/center should not snap, got %q", edge)
	}
}

// TestPeekWindowLayout 验证收起后窗口仍露出一条
func TestPeekWindowLayout(t *testing.T) {
	screen := screenRect{left: 0, top: 0, width: 1920, height: 1080}
	left := peekWindowLayout("left", 0, 0, 320, 900, 6, screen)
	if left.x != -314 || left.y != 0 || left.height != 900 {
		t.Fatalf("left peek layout = %+v", left)
	}
	right := peekWindowLayout("right", 1600, 10, 320, 900, 6, screen)
	if right.x != 1914 || right.y != 10 || right.height != 900 {
		t.Fatalf("right peek layout = %+v", right)
	}
}

// TestCursorInWindow 验证自动隐藏用的窗口内鼠标判定
func TestCursorInWindow(t *testing.T) {
	if !cursorInWindow(10, 10, 0, 0, 320, 900, 2) {
		t.Fatal("cursor inside window should count as over the window")
	}
	if cursorInWindow(400, 10, 0, 0, 320, 900, 2) {
		t.Fatal("cursor outside window should not count as over the window")
	}
	if !cursorInWindow(-1, 10, 0, 0, 320, 900, 2) {
		t.Fatal("cursor within padding should still count as over the window")
	}
}

// TestNormalizeAndClampAutoHide 验证自动隐藏配置规范化
func TestNormalizeAndClampAutoHide(t *testing.T) {
	if domain.NormalizeAutoHideEdge("RIGHT") != domain.AutoHideEdgeAuto {
		t.Fatal("unknown edge should fall back to auto")
	}
	if domain.NormalizeAutoHideEdge("top") != domain.AutoHideEdgeTop {
		t.Fatal("top edge should be kept")
	}
	if domain.ClampAutoHideDelayMs(0) != domain.DefaultAutoHideDelayMs {
		t.Fatal("zero delay should use default")
	}
	if domain.ClampAutoHideDelayMs(50) != domain.MinAutoHideDelayMs {
		t.Fatal("tiny delay should clamp to minimum")
	}
	if domain.ClampAutoHideDelayMs(9000) != domain.MaxAutoHideDelayMs {
		t.Fatal("huge delay should clamp to maximum")
	}
}

// TestParseShortcut 验证对应功能行为
func TestParseShortcut(t *testing.T) {
	mods, key, ok := parseShortcut("Control+Command+S")
	if !ok || len(mods) != 2 || key == 0 {
		t.Fatalf("default shortcut should parse, mods=%v key=%v ok=%v", mods, key, ok)
	}
	if _, _, ok := parseShortcut("Control+S+K"); ok {
		t.Fatal("shortcut with multiple keys should be invalid")
	}
	if _, _, ok := parseShortcut("Control+Nope"); ok {
		t.Fatal("unknown key should be invalid")
	}
	if _, _, ok := parseShortcut("Control+Command"); ok {
		t.Fatal("shortcut without key should be invalid")
	}
}

// TestWailsAccelerator 验证菜单加速键转换
func TestWailsAccelerator(t *testing.T) {
	if got := wailsAccelerator("Control+Command+S"); got != "Ctrl+Cmd+s" {
		t.Fatalf("wailsAccelerator default = %q", got)
	}
	if got := wailsAccelerator("Alt+Shift+Space"); got != "Alt+Shift+space" {
		t.Fatalf("wailsAccelerator space = %q", got)
	}
	if got := wailsAccelerator("Command"); got != "" {
		t.Fatalf("modifier-only shortcut should be empty, got %q", got)
	}
}

// TestApplyTemplate 验证对应功能行为
func TestApplyTemplate(t *testing.T) {
	request := session.LaunchRequest{
		HarnessID:    "codex",
		ProjectID:    "project-1",
		Command:      "codex run",
		WorkingDir:   "/tmp/project",
		Title:        "Codex",
		WorktreePath: "/tmp/project-wt",
	}
	got := applyTemplate("cd {{cwd}} && {{command}} --title {{title}} --wt {{worktreePath}} --h {{harnessID}} --p {{projectID}}", request)
	for _, want := range []string{"/tmp/project", "codex run", "Codex", "/tmp/project-wt", "codex", "project-1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("template output %q does not contain %q", got, want)
		}
	}
}

// TestNilWindowActionsDoNotPanic 验证对应功能行为
func TestNilWindowActionsDoNotPanic(t *testing.T) {
	app := NewApp()
	if result := app.ShowWindow(); result.OK || result.Status != "missing" {
		t.Fatalf("ShowWindow without Wails window = %+v", result)
	}
	if result := app.HideWindow(); result.OK || result.Status != "missing" {
		t.Fatalf("HideWindow without Wails window = %+v", result)
	}
	if result := app.toggleWindow(); result.OK || result.Status != "missing" {
		t.Fatalf("ToggleWindow without Wails window = %+v", result)
	}
	if result := app.summonWindow(); result.OK || result.Status != "missing" {
		t.Fatalf("summonWindow without Wails window = %+v", result)
	}
	if app.settingsWindowIsVisible() {
		t.Fatal("nil settings window should not be visible")
	}
}

// TestDockActivationPolicyStartsRegular 验证启动主窗口时使用普通应用策略
func TestDockActivationPolicyStartsRegular(t *testing.T) {
	if dockActivationPolicy() != application.ActivationPolicyRegular {
		t.Fatal("main window should start with regular activation policy")
	}
}

// TestCurrentAdaptersApplyDisabledPreference 验证对应功能行为
func TestCurrentAdaptersApplyDisabledPreference(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	prefs := app.config.Preferences()
	prefs.DisabledTerminalIDs = []string{"ghostty"}
	if _, err := app.config.UpdatePreferences(prefs); err != nil {
		t.Fatalf("UpdatePreferences returned error: %v", err)
	}

	for _, adapter := range app.currentAdapters() {
		if adapter.ID == "ghostty" && adapter.Enabled {
			t.Fatal("disabled terminal adapter should not be enabled")
		}
		if adapter.ID == "auto" && !adapter.Enabled {
			t.Fatal("auto adapter should always remain enabled")
		}
	}
}

// TestCurrentAdaptersDoNotExposeGenericProcess 验证对应功能行为
func TestCurrentAdaptersDoNotExposeGenericProcess(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()

	for _, adapter := range app.currentAdapters() {
		if adapter.ID == "generic-process" {
			t.Fatal("generic shell process adapter should not be exposed")
		}
	}
}

// TestPrepareLaunchFallsBackFromDisabledDefaultAdapter 验证对应功能行为
func TestPrepareLaunchFallsBackFromDisabledDefaultAdapter(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	prefs := app.config.Preferences()
	prefs.DefaultAdapterID = "ghostty"
	prefs.DisabledTerminalIDs = []string{"ghostty"}
	if _, err := app.config.UpdatePreferences(prefs); err != nil {
		t.Fatalf("UpdatePreferences returned error: %v", err)
	}

	prepared := app.prepareLaunch(session.LaunchRequest{})
	if prepared.AdapterID == "ghostty" || prepared.AdapterID == "auto" {
		t.Fatalf("disabled default adapter should not be selected directly, got %q", prepared.AdapterID)
	}
}

// TestPrepareLaunchHonorsExplicitAdapter 验证对应功能行为
func TestPrepareLaunchHonorsExplicitAdapter(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	prefs := app.config.Preferences()
	prefs.DisabledTerminalIDs = []string{"ghostty"}
	if _, err := app.config.UpdatePreferences(prefs); err != nil {
		t.Fatalf("UpdatePreferences returned error: %v", err)
	}

	prepared := app.prepareLaunch(session.LaunchRequest{AdapterID: " ghostty "})
	if prepared.AdapterID != "ghostty" {
		t.Fatalf("explicit adapter should be preserved, got %q", prepared.AdapterID)
	}
}

// TestShouldReopenMissingTerminalSkipsUnsupportedAdapters 验证对应功能行为
func TestShouldReopenMissingTerminalSkipsUnsupportedAdapters(t *testing.T) {
	custom := domain.Session{AdapterID: "custom-terminal", PID: 123}
	if shouldReopenMissingTerminal(custom, "unsupported") || shouldReopenMissingTerminal(custom, "gone") {
		t.Fatal("custom or unsupported focus results must not reopen automatically")
	}

	ghostty := domain.Session{AdapterID: "ghostty", Ref: domain.TerminalSessionRef{WindowID: "42"}}
	if !shouldReopenMissingTerminal(ghostty, "missing") {
		t.Fatal("missing managed Ghostty window should reopen")
	}
	terminalApp := domain.Session{AdapterID: "terminal-app", Ref: domain.TerminalSessionRef{WindowID: "42"}}
	if !shouldReopenMissingTerminal(terminalApp, "missing") {
		t.Fatal("missing managed Terminal.app window should reopen")
	}
}

// TestFocusSessionSkipsReopenWhileLaunching 启动中的会话不应被当成丢失而再开一个终端
func TestFocusSessionSkipsReopenWhileLaunching(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	created := app.sessions.CreateLaunching(session.LaunchRequest{
		AdapterID: "terminal-app",
		Title:     "Claude",
	}, "siwap-launching")
	result := app.FocusSession(created.ID)
	if !result.Action.OK || result.Action.Status != "launching" {
		t.Fatalf("focus launching session = %+v", result)
	}
}

// TestConfirmPersistentMissingRequiresRepeatedMisses 单次列举失败不应立刻把会话从列表拿掉
func TestConfirmPersistentMissingRequiresRepeatedMisses(t *testing.T) {
	misses := map[string]int{}
	if got := confirmPersistentMissing(misses, []string{"session-1"}, 3); len(got) != 0 {
		t.Fatalf("first miss should wait, got %#v", got)
	}
	if got := confirmPersistentMissing(misses, []string{"session-1"}, 3); len(got) != 0 {
		t.Fatalf("second miss should wait, got %#v", got)
	}
	got := confirmPersistentMissing(misses, []string{"session-1"}, 3)
	if len(got) != 1 || got[0] != "session-1" {
		t.Fatalf("third miss should confirm, got %#v", got)
	}
	if got := confirmPersistentMissing(misses, nil, 3); len(got) != 0 {
		t.Fatalf("reappearing session should reset, got %#v", got)
	}
	if _, ok := misses["session-1"]; ok {
		t.Fatal("reappeared session should clear miss count")
	}
}

// TestCloseSessionRemovesListItemWhileTerminalStillOpen 移除会话不依赖终端窗口先关掉
func TestCloseSessionRemovesListItemWhileTerminalStillOpen(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	created := app.sessions.Create(session.LaunchRequest{
		AdapterID: "terminal-app",
		Title:     "Claude",
	}, terminal.LaunchResult{
		PID:    1,
		Status: "launched",
		Ref: domain.TerminalSessionRef{
			AdapterID: "terminal-app",
			WindowID:  "999999",
			Title:     "Claude",
			CanClose:  true,
		},
	}, "siwap-close")
	result := app.CloseSession(created.ID)
	if !result.Action.OK || result.Action.Status != "removed" {
		t.Fatalf("CloseSession = %+v", result)
	}
	if _, ok := app.sessions.Get(created.ID); ok {
		t.Fatal("session should leave the list even if the terminal window is still open")
	}
	if len(result.Sessions) != 0 {
		t.Fatalf("sessions = %+v", result.Sessions)
	}
}

// TestClearSessionsRemovesListItemsWithoutWaitingForTerminals 清空列表不依赖终端窗口先关掉
func TestClearSessionsRemovesListItemsWithoutWaitingForTerminals(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	app.sessions.Create(session.LaunchRequest{
		AdapterID: "ghostty",
		Title:     "Codex",
	}, terminal.LaunchResult{
		PID:    1,
		Status: "launched",
		Ref: domain.TerminalSessionRef{
			AdapterID:  "ghostty",
			WindowID:   "888888",
			TabID:      "t1",
			TerminalID: "term1",
			Title:      "Codex",
			CanClose:   true,
		},
	}, "siwap-clear")
	result := app.ClearSessions()
	if !result.Action.OK || result.Action.Status != "cleared" {
		t.Fatalf("ClearSessions = %+v", result)
	}
	if len(app.ListSessions()) != 0 {
		t.Fatalf("list should be empty immediately, got %+v", app.ListSessions())
	}
}

// TestPruneClosedTerminalSessionsKeepsFreshSessions 刚启动的会话即使 PID 已退出也不立刻清理
func TestPruneClosedTerminalSessionsKeepsFreshSessions(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	created := app.sessions.Create(session.LaunchRequest{
		AdapterID: "custom-terminal",
		Title:     "fresh",
	}, terminal.LaunchResult{
		PID: 999999999,
		Ref: domain.TerminalSessionRef{AdapterID: "custom-terminal", PID: 999999999},
	}, "siwap-fresh")
	app.pruneClosedTerminalSessions()
	if _, ok := app.sessions.Get(created.ID); !ok {
		t.Fatal("fresh session should not be pruned immediately")
	}
}

// TestWithSessionProjectNamesUsesProjectLabels 验证会话项目展示名由 Go 侧补齐
func TestWithSessionProjectNamesUsesProjectLabels(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	projectDir := t.TempDir()
	project, err := app.projects.Add(projectDir, "")
	if err != nil {
		t.Fatalf("Add returned error: %v", err)
	}

	sessions := app.withSessionProjectNames([]domain.Session{
		{ID: "session-1", ProjectID: project.ID},
		{ID: "session-2", ProjectID: "missing"},
	})
	wantName := projectDisplayName(domain.Project{Path: projectDir})
	if sessions[0].ProjectName != wantName {
		t.Fatalf("ProjectName = %q, want %q", sessions[0].ProjectName, wantName)
	}
	if sessions[1].ProjectName != "" {
		t.Fatalf("missing project should not get a ProjectName, got %q", sessions[1].ProjectName)
	}
	if got := projectDisplayName(domain.Project{Path: projectDir, Label: " Custom Label "}); got != "Custom Label" {
		t.Fatalf("projectDisplayName should prefer labels, got %q", got)
	}
}

// TestUpdateHarnessCanDisableAssistantThroughApp 验证对应功能行为
func TestUpdateHarnessCanDisableAssistantThroughApp(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()

	updated, err := app.UpdateHarness(appHarness("codex", false))
	if err != nil {
		t.Fatalf("UpdateHarness returned error: %v", err)
	}
	if updated.Enabled {
		t.Fatal("app UpdateHarness should preserve disabled assistants")
	}
}

// appHarness 构造测试用助手配置
func appHarness(id string, enabled bool) domain.Harness {
	return domain.Harness{ID: id, Command: id, Enabled: enabled}
}
