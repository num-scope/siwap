package desktop

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"siwap/internal/domain"
	"siwap/internal/session"
	"siwap/internal/worktree"
)

// TestAppEndToEndUserJourney 走通应用侧全部公开功能，不启动真实 GUI
func TestAppEndToEndUserJourney(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	if err := app.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("ServiceStartup: %v", err)
	}
	t.Cleanup(func() {
		_ = app.ServiceShutdown()
	})

	boot := app.GetBootstrap()
	if boot.Platform == "" || boot.ConfigPath == "" {
		t.Fatalf("bootstrap missing platform or config path: %+v", boot)
	}
	if app.GetWindowRole() != "main" {
		t.Fatal("window role should be main")
	}
	if got := app.GetInitialSettingsSection(); got != "general" {
		t.Fatalf("initial settings section = %q", got)
	}
	if len(boot.Harnesses) == 0 || len(boot.Adapters) == 0 {
		t.Fatal("bootstrap should include harnesses and adapters")
	}
	if boot.Preferences.AlwaysOnTop || boot.Preferences.AutoHideEnabled {
		t.Fatal("window toggles should default to off")
	}

	prefs := app.GetPreferences()
	prefs.Language = "en"
	prefs.Appearance = "dark"
	prefs.AutoHideEnabled = true
	prefs.AutoHideDelayMs = 500
	prefs.AutoHideRevealDelayMs = 300
	prefs.AlwaysOnTop = false
	prefs.ShowDockIcon = true
	updated, err := app.UpdatePreferences(prefs)
	if err != nil {
		t.Fatalf("UpdatePreferences: %v", err)
	}
	if updated.Language != "en" || !updated.AutoHideEnabled || updated.AlwaysOnTop {
		t.Fatalf("preferences not saved: %+v", updated)
	}

	if state, err := app.ToggleAlwaysOnTop(); err != nil || !state.AlwaysOnTop {
		t.Fatalf("ToggleAlwaysOnTop = %+v %v", state, err)
	}
	if state, err := app.ToggleAlwaysOnTop(); err != nil || state.AlwaysOnTop {
		t.Fatalf("ToggleAlwaysOnTop off = %+v %v", state, err)
	}

	reset := app.ResetSidebarWindow()
	if reset.Mode != "sidebar" || reset.AlwaysOnTop {
		t.Fatalf("ResetSidebarWindow = %+v", reset)
	}

	harnesses := app.ListHarnesses()
	if len(harnesses) == 0 {
		t.Fatal("ListHarnesses empty")
	}
	disabled, err := app.UpdateHarness(domain.Harness{ID: harnesses[0].ID, Command: harnesses[0].Command, Enabled: false})
	if err != nil || disabled.Enabled {
		t.Fatalf("UpdateHarness disable = %+v %v", disabled, err)
	}
	_, _ = app.UpdateHarness(domain.Harness{ID: harnesses[0].ID, Command: harnesses[0].Command, Enabled: true})

	createdHarness, err := app.CreateHarness(domain.Harness{Label: "E2E Bot", Command: "echo e2e"})
	if err != nil || createdHarness.ID == "" {
		t.Fatalf("CreateHarness = %+v %v", createdHarness, err)
	}
	ids := make([]string, 0, len(app.ListHarnesses()))
	for _, item := range app.ListHarnesses() {
		ids = append(ids, item.ID)
	}
	if _, err := app.ReorderHarnesses(ids); err != nil {
		t.Fatalf("ReorderHarnesses: %v", err)
	}
	if err := app.RemoveHarness(createdHarness.ID); err != nil {
		t.Fatalf("RemoveHarness: %v", err)
	}

	projectA := filepath.Join(t.TempDir(), "project-a")
	projectB := filepath.Join(t.TempDir(), "project-b")
	if err := os.MkdirAll(projectA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(projectB, 0o755); err != nil {
		t.Fatal(err)
	}
	addedA, err := app.projects.Add(projectA, "Alpha")
	if err != nil {
		t.Fatalf("Add project A: %v", err)
	}
	addedB, err := app.projects.Add(projectB, "Beta")
	if err != nil {
		t.Fatalf("Add project B: %v", err)
	}
	if _, err := app.SelectProject(addedB.ID); err != nil {
		t.Fatalf("SelectProject: %v", err)
	}
	if _, err := app.SetDefaultProject(addedA.ID); err != nil {
		t.Fatalf("SetDefaultProject: %v", err)
	}
	if _, err := app.ReorderProjects([]string{addedB.ID, addedA.ID}); err != nil {
		t.Fatalf("ReorderProjects: %v", err)
	}
	if len(app.ListProjects()) != 2 {
		t.Fatalf("ListProjects = %d", len(app.ListProjects()))
	}

	profile, err := app.UpsertTerminalProfile(domain.TerminalProfile{
		Label:          "E2E Term",
		ExecutablePath: "/usr/bin/true",
		Enabled:        true,
	})
	if err != nil || profile.ID == "" {
		t.Fatalf("UpsertTerminalProfile = %+v %v", profile, err)
	}
	if len(app.ListTerminalProfiles()) == 0 {
		t.Fatal("ListTerminalProfiles empty after upsert")
	}
	adapterIDs := make([]string, 0, len(app.ListTerminalAdapters()))
	for _, adapter := range app.ListTerminalAdapters() {
		adapterIDs = append(adapterIDs, adapter.ID)
	}
	if _, err := app.ReorderTerminalAdapters(adapterIDs); err != nil {
		t.Fatalf("ReorderTerminalAdapters: %v", err)
	}
	if err := app.RemoveTerminalProfile(profile.ID); err != nil {
		t.Fatalf("RemoveTerminalProfile: %v", err)
	}

	if _, err := app.OpenSettingsDialog(); err == nil {
		t.Fatal("OpenSettingsDialog should fail without Wails desktop")
	}
	if result := app.CloseSettingsWindow(); !result.OK {
		t.Fatalf("CloseSettingsWindow = %+v", result)
	}
	if result := app.RunAction("unknown"); result.OK || result.Status != "unknown" {
		t.Fatalf("RunAction unknown = %+v", result)
	}
	if result := app.RunAction("hide"); result.OK {
		t.Fatal("hide without window should fail")
	}
	if result := app.RunAction("show"); result.OK {
		t.Fatal("show without window should fail")
	}

	missing := app.FocusSession("missing")
	if missing.Action.OK || missing.Action.Status != "missing" {
		t.Fatalf("FocusSession missing = %+v", missing)
	}
	closed := app.CloseSession("missing")
	if closed.Action.OK || closed.Action.Status != "missing" {
		t.Fatalf("CloseSession missing = %+v", closed)
	}
	cleared := app.ClearSessions()
	if !cleared.Action.OK {
		t.Fatalf("ClearSessions = %+v", cleared)
	}

	failedLaunch := app.LaunchSession(session.LaunchRequest{
		HarnessID:  "codex",
		AdapterID:  "not-a-real-adapter",
		WorkingDir: t.TempDir(),
	})
	if failedLaunch.Action.OK || failedLaunch.Session.Status != "failed" {
		t.Fatalf("LaunchSession unknown adapter = %+v", failedLaunch)
	}
	listed := app.ListSessions()
	if len(listed) == 0 {
		t.Fatal("failed launch should keep an error session")
	}
	if result := app.CloseSession(listed[0].ID); !result.Action.OK {
		t.Fatalf("CloseSession failed record = %+v", result)
	}
	app.pruneClosedTerminalSessions()
	if len(app.ListSessions()) != 0 {
		t.Fatalf("prune should ignore empty session list, got %d", len(app.ListSessions()))
	}

	if _, err := exec.LookPath("git"); err != nil {
		t.Log("git not available, skipping worktree e2e")
	} else {
		repo := initE2EGitRepo(t)
		gitProject, err := app.projects.Add(repo, "Git")
		if err != nil {
			t.Fatalf("Add git project: %v", err)
		}
		branches := app.ListWorktreeBranches(gitProject.ID)
		if len(branches.Branches) == 0 {
			t.Fatal("ListWorktreeBranches should return main")
		}
		created, err := app.CreateWorktree(worktree.CreateRequest{
			ProjectID:  gitProject.ID,
			Branch:     "siwap/e2e",
			BaseBranch: branches.DefaultBaseBranch,
		})
		if err != nil || !created.Action.OK {
			t.Fatalf("CreateWorktree = %+v %v", created, err)
		}
		if len(app.ListWorktrees(gitProject.ID)) < 2 {
			t.Fatalf("ListWorktrees after create = %d", len(app.ListWorktrees(gitProject.ID)))
		}
		if len(app.ListAllWorktrees()) == 0 {
			t.Fatal("ListAllWorktrees empty")
		}
		removed := app.RemoveWorktree(gitProject.ID, created.Worktree.Path, true)
		if !removed.Action.OK {
			t.Fatalf("RemoveWorktree = %+v", removed)
		}
	}

	if err := app.RemoveProject(addedB.ID); err != nil {
		t.Fatalf("RemoveProject: %v", err)
	}
	if app.menuText("中文", "English") == "" {
		t.Fatal("menuText should return a label")
	}
}

// initE2EGitRepo 初始化端到端测试用的 Git 仓库
func initE2EGitRepo(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
	}
	run("init")
	run("checkout", "-b", "main")
	run("config", "user.email", "siwap@example.invalid")
	run("config", "user.name", "Siwap Test")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("# e2e\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "README.md")
	run("commit", "-m", "initial")
	return repo
}
