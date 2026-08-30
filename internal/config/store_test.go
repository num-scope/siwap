package config

import (
	"os"
	"path/filepath"
	"testing"

	"siwap/internal/domain"
)

// TestUpdateHarnessCanDisableAssistant 验证对应功能行为
func TestUpdateHarnessCanDisableAssistant(t *testing.T) {
	store := testStore(t)

	updated, err := store.UpdateHarness(domain.Harness{
		ID:      "codex",
		Command: "codex",
		Enabled: false,
	})
	if err != nil {
		t.Fatalf("UpdateHarness returned error: %v", err)
	}
	if updated.Enabled {
		t.Fatal("UpdateHarness should preserve an explicit disabled state")
	}
}

// TestDefaultHarnessesIncludeGrokAndPi 验证内置助手包含 Grok 和 Pi
func TestDefaultHarnessesIncludeGrokAndPi(t *testing.T) {
	seen := map[string]domain.Harness{}
	for _, harness := range defaultHarnesses() {
		seen[harness.ID] = harness
	}
	grok, ok := seen["grok"]
	if !ok || grok.Command != "grok" || !grok.BuiltIn || !grok.Enabled {
		t.Fatalf("grok harness = %+v", grok)
	}
	pi, ok := seen["pi"]
	if !ok || pi.Command != "pi" || !pi.BuiltIn || !pi.Enabled {
		t.Fatalf("pi harness = %+v", pi)
	}
}

// TestMergeHarnessesAddsNewBuiltIns 旧配置应自动补上新增的内置助手
func TestMergeHarnessesAddsNewBuiltIns(t *testing.T) {
	loaded := defaultConfig()
	withoutNew := make([]domain.Harness, 0, len(loaded.Harnesses))
	for _, harness := range loaded.Harnesses {
		if harness.ID == "grok" || harness.ID == "pi" {
			continue
		}
		withoutNew = append(withoutNew, harness)
	}
	loaded.Harnesses = withoutNew

	merged := mergeConfig(loaded)
	seen := map[string]bool{}
	for _, harness := range merged.Harnesses {
		seen[harness.ID] = true
	}
	if !seen["grok"] || !seen["pi"] {
		t.Fatalf("merged harnesses missing grok/pi: %#v", seen)
	}
}

// TestMergeHarnessesPreservesDisabledState 验证对应功能行为
func TestMergeHarnessesPreservesDisabledState(t *testing.T) {
	loaded := defaultConfig()
	loaded.Harnesses[1].Enabled = false

	merged := mergeConfig(loaded)
	for _, harness := range merged.Harnesses {
		if harness.ID == "codex" && harness.Enabled {
			t.Fatal("mergeConfig should preserve disabled built-in assistants")
		}
	}
}

// TestMergePreferencesPreservesWindowPosition 验证对应功能行为
func TestMergePreferencesPreservesWindowPosition(t *testing.T) {
	loaded := defaultConfig()
	loaded.Preferences.WindowX = 42
	loaded.Preferences.WindowY = 84
	loaded.Preferences.WindowPositionSaved = true

	merged := mergeConfig(loaded)
	if !merged.Preferences.WindowPositionSaved || merged.Preferences.WindowX != 42 || merged.Preferences.WindowY != 84 {
		t.Fatalf("window position was not preserved: %+v", merged.Preferences)
	}
}

// TestDefaultWindowTogglesAreDisabled 验证窗口相关开关默认关闭
func TestDefaultWindowTogglesAreDisabled(t *testing.T) {
	store := testStore(t)
	prefs := store.Preferences()
	if prefs.ShowDockIcon {
		t.Fatal("ShowDockIcon should be disabled by default")
	}
	if prefs.LaunchAtLogin {
		t.Fatal("LaunchAtLogin should be disabled by default")
	}
	if prefs.AutoHideEnabled {
		t.Fatal("AutoHideEnabled should be disabled by default")
	}
	if prefs.AutoHideEdge != domain.AutoHideEdgeAuto {
		t.Fatalf("AutoHideEdge default = %q", prefs.AutoHideEdge)
	}
	if prefs.AutoHideDelayMs != domain.DefaultAutoHideDelayMs || prefs.AutoHideRevealDelayMs != domain.DefaultAutoHideRevealDelayMs {
		t.Fatalf("auto-hide delays default = %d/%d", prefs.AutoHideDelayMs, prefs.AutoHideRevealDelayMs)
	}
}

// TestUpdatePreferencesCanEnableAutoHide 验证自动隐藏偏好可保存
func TestUpdatePreferencesCanEnableAutoHide(t *testing.T) {
	store := testStore(t)
	prefs := store.Preferences()
	prefs.AutoHideEnabled = true
	prefs.AutoHideEdge = "right"
	prefs.AutoHideDelayMs = 1500
	prefs.AutoHideRevealDelayMs = 500
	updated, err := store.UpdatePreferences(prefs)
	if err != nil {
		t.Fatalf("UpdatePreferences returned error: %v", err)
	}
	if !updated.AutoHideEnabled || updated.AutoHideEdge != domain.AutoHideEdgeRight {
		t.Fatalf("auto-hide prefs not preserved: %+v", updated)
	}
	if updated.AutoHideDelayMs != 1500 || updated.AutoHideRevealDelayMs != 500 {
		t.Fatalf("auto-hide delays not preserved: %+v", updated)
	}
}

// TestMergePreferencesPreservesAutoHide 验证自动隐藏字段可从旧配置合并
func TestMergePreferencesPreservesAutoHide(t *testing.T) {
	loaded := defaultConfig()
	loaded.Preferences.AutoHideEnabled = true
	loaded.Preferences.AutoHideEdge = "top"
	loaded.Preferences.AutoHideDelayMs = 300
	loaded.Preferences.AutoHideRevealDelayMs = 2000

	merged := mergeConfig(loaded)
	if !merged.Preferences.AutoHideEnabled || merged.Preferences.AutoHideEdge != "top" {
		t.Fatalf("auto-hide was not preserved: %+v", merged.Preferences)
	}
	if merged.Preferences.AutoHideDelayMs != 300 || merged.Preferences.AutoHideRevealDelayMs != 2000 {
		t.Fatalf("auto-hide delays were not preserved: %+v", merged.Preferences)
	}
}

// TestUpdatePreferencesCanToggleLaunchAtLogin 验证开机自启偏好可保存
func TestUpdatePreferencesCanToggleLaunchAtLogin(t *testing.T) {
	store := testStore(t)
	prefs := store.Preferences()
	prefs.LaunchAtLogin = true
	updated, err := store.UpdatePreferences(prefs)
	if err != nil {
		t.Fatalf("UpdatePreferences returned error: %v", err)
	}
	if !updated.LaunchAtLogin {
		t.Fatal("LaunchAtLogin should be saved")
	}
}

// TestUpdatePreferencesCanToggleDockIcon 验证 Dock 图标显示偏好可保存
func TestUpdatePreferencesCanToggleDockIcon(t *testing.T) {
	store := testStore(t)
	prefs := store.Preferences()
	prefs.ShowDockIcon = true
	updated, err := store.UpdatePreferences(prefs)
	if err != nil {
		t.Fatalf("UpdatePreferences returned error: %v", err)
	}
	if !updated.ShowDockIcon {
		t.Fatal("ShowDockIcon=true should be preserved")
	}
}

// TestUpdatePreferencesCanClearSavedWindowPosition 验证对应功能行为
func TestUpdatePreferencesCanClearSavedWindowPosition(t *testing.T) {
	store := testStore(t)
	prefs := store.Preferences()
	prefs.WindowX = 42
	prefs.WindowY = 84
	prefs.WindowPositionSaved = true
	if _, err := store.UpdatePreferences(prefs); err != nil {
		t.Fatalf("saving position returned error: %v", err)
	}

	prefs = store.Preferences()
	prefs.WindowX = 0
	prefs.WindowY = 0
	prefs.WindowPositionSaved = false
	updated, err := store.UpdatePreferences(prefs)
	if err != nil {
		t.Fatalf("clearing position returned error: %v", err)
	}
	if updated.WindowPositionSaved || updated.WindowX != 0 || updated.WindowY != 0 {
		t.Fatalf("window position should be cleared: %+v", updated)
	}
}

// TestUpdatePreferencesPersistsExpandedProjectIDs 验证分组展开状态可保存并恢复
func TestUpdatePreferencesPersistsExpandedProjectIDs(t *testing.T) {
	store := testStore(t)
	store.config.Projects = []domain.Project{{ID: "project-a", Path: t.TempDir(), IsDefault: true}}
	store.config.Preferences.DefaultProjectID = "project-a"
	prefs := store.Preferences()
	prefs.ExpandedProjectIDs = []string{"project-a", domain.ConversationProjectID}
	updated, err := store.UpdatePreferences(prefs)
	if err != nil {
		t.Fatalf("saving expanded project ids returned error: %v", err)
	}
	if len(updated.ExpandedProjectIDs) != 2 || updated.ExpandedProjectIDs[0] != "project-a" || updated.ExpandedProjectIDs[1] != domain.ConversationProjectID {
		t.Fatalf("expanded project ids were not returned: %#v", updated.ExpandedProjectIDs)
	}

	reloaded := store.Preferences()
	if len(reloaded.ExpandedProjectIDs) != 2 || reloaded.ExpandedProjectIDs[0] != "project-a" || reloaded.ExpandedProjectIDs[1] != domain.ConversationProjectID {
		t.Fatalf("expanded project ids were not persisted: %#v", reloaded.ExpandedProjectIDs)
	}

	fromDisk := &Store{path: store.path, config: defaultConfig()}
	if err := fromDisk.Load(); err != nil {
		t.Fatalf("reloading expanded project ids returned error: %v", err)
	}
	if got := fromDisk.Preferences().ExpandedProjectIDs; len(got) != 2 || got[0] != "project-a" || got[1] != domain.ConversationProjectID {
		t.Fatalf("expanded project ids were not restored from disk: %#v", got)
	}
}

// TestNormalizeProjectsUsesDefaultInsteadOfAllProjectsScope 验证对应功能行为
func TestNormalizeProjectsUsesDefaultInsteadOfAllProjectsScope(t *testing.T) {
	cfg := defaultConfig()
	cfg.Projects = []domain.Project{
		{ID: "project-a", Path: filepath.Join(t.TempDir(), "project-a"), IsDefault: true},
	}
	cfg.Preferences.DefaultProjectID = "project-a"
	cfg.Preferences.SelectedProjectID = AllProjectsScopeID

	normalizeProjects(&cfg)

	if cfg.Preferences.SelectedProjectID != "project-a" {
		t.Fatalf("selected project should fall back to default project, got %q", cfg.Preferences.SelectedProjectID)
	}
	if cfg.Preferences.DefaultProjectID != "project-a" {
		t.Fatalf("default project should remain real project, got %q", cfg.Preferences.DefaultProjectID)
	}
}

// TestNormalizeProjectsPreservesConversationScope 验证有项目时对话分组仍可作为当前选择
func TestNormalizeProjectsPreservesConversationScope(t *testing.T) {
	cfg := defaultConfig()
	cfg.Projects = []domain.Project{
		{ID: "project-a", Path: filepath.Join(t.TempDir(), "project-a"), IsDefault: true},
	}
	cfg.Preferences.DefaultProjectID = "project-a"
	cfg.Preferences.SelectedProjectID = domain.ConversationProjectID

	normalizeProjects(&cfg)

	if cfg.Preferences.SelectedProjectID != domain.ConversationProjectID {
		t.Fatalf("conversation scope should remain selected, got %q", cfg.Preferences.SelectedProjectID)
	}
}

// TestSetDefaultProjectAlsoSelectsDefaultProject 验证对应功能行为
func TestSetDefaultProjectAlsoSelectsDefaultProject(t *testing.T) {
	store := testStore(t)
	root := t.TempDir()
	projectAPath := filepath.Join(root, "project-a")
	projectBPath := filepath.Join(root, "project-b")
	if err := os.MkdirAll(projectAPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(projectBPath, 0o755); err != nil {
		t.Fatal(err)
	}
	projectA, err := store.AddProject(projectAPath, "")
	if err != nil {
		t.Fatalf("AddProject A returned error: %v", err)
	}
	projectB, err := store.AddProject(projectBPath, "")
	if err != nil {
		t.Fatalf("AddProject B returned error: %v", err)
	}
	if _, err := store.SelectProject(AllProjectsScopeID); err != nil {
		t.Fatalf("SelectProject(all-projects) returned error: %v", err)
	}
	if _, err := store.SetDefaultProject(projectB.ID); err != nil {
		t.Fatalf("SetDefaultProject returned error: %v", err)
	}

	prefs := store.Preferences()
	if prefs.DefaultProjectID != projectB.ID || prefs.SelectedProjectID != projectB.ID {
		t.Fatalf("default project should also be selected, got default=%q selected=%q projectA=%q", prefs.DefaultProjectID, prefs.SelectedProjectID, projectA.ID)
	}
}

// TestSelectProjectSupportsAllProjectsScope 验证对应功能行为
func TestSelectProjectSupportsAllProjectsScope(t *testing.T) {
	store := testStore(t)
	projectDir := t.TempDir()
	project, err := store.AddProject(projectDir, "")
	if err != nil {
		t.Fatalf("AddProject returned error: %v", err)
	}
	if project.ID == "" {
		t.Fatal("AddProject returned empty project id")
	}

	selected, err := store.SelectProject(AllProjectsScopeID)
	if err != nil {
		t.Fatalf("SelectProject(all-projects) returned error: %v", err)
	}
	if selected.ID != "" {
		t.Fatalf("all-projects selection should not return a real project: %+v", selected)
	}
	if got := store.Preferences().SelectedProjectID; got != AllProjectsScopeID {
		t.Fatalf("selected project id should be all-projects scope, got %q", got)
	}
}

// TestToggleProjectPinPersistsState 验证项目置顶状态可切换并保存
func TestToggleProjectPinPersistsState(t *testing.T) {
	store := testStore(t)
	projectDir := t.TempDir()
	project, err := store.AddProject(projectDir, "")
	if err != nil {
		t.Fatalf("AddProject returned error: %v", err)
	}
	if project.IsPinned {
		t.Fatal("new project should not be pinned")
	}

	updated, err := store.ToggleProjectPin(project.ID)
	if err != nil {
		t.Fatalf("ToggleProjectPin returned error: %v", err)
	}
	if !updated.IsPinned || !store.ListProjects()[0].IsPinned {
		t.Fatal("project should be pinned after first toggle")
	}

	updated, err = store.ToggleProjectPin(project.ID)
	if err != nil {
		t.Fatalf("ToggleProjectPin second call returned error: %v", err)
	}
	if updated.IsPinned || store.ListProjects()[0].IsPinned {
		t.Fatal("project should be unpinned after second toggle")
	}
}

// testStore 创建测试用配置存储
func testStore(t *testing.T) *Store {
	t.Helper()
	return &Store{path: filepath.Join(t.TempDir(), "config.json"), config: defaultConfig()}
}
