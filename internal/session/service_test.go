package session

import (
	"testing"

	"siwap/internal/domain"
	"siwap/internal/terminal"
)

// TestCreateUsesActualLaunchedAdapter 验证对应功能行为
func TestCreateUsesActualLaunchedAdapter(t *testing.T) {
	svc := NewService()
	created := svc.Create(LaunchRequest{
		HarnessID: "claude",
		AdapterID: "ghostty",
		Title:     "Claude Code",
	}, terminal.LaunchResult{
		Status: "launched",
		Ref: domain.TerminalSessionRef{
			AdapterID: "terminal-app",
			Title:     "Claude Code",
		},
	}, "siwap-test")

	if created.AdapterID != "terminal-app" {
		t.Fatalf("session should record actual launched adapter, got %q", created.AdapterID)
	}
}

// TestCreateLaunchingAppearsInListImmediately 验证会话在终端启动完成前就会进入列表
func TestCreateLaunchingAppearsInListImmediately(t *testing.T) {
	svc := NewService()
	created := svc.CreateLaunching(LaunchRequest{
		HarnessID: "claude",
		AdapterID: "terminal-app",
		Title:     "Claude Code",
		ProjectID: "proj-1",
	}, "siwap-launching")
	if created.Status != "launching" || created.ID == "" {
		t.Fatalf("launching session = %+v", created)
	}
	listed := svc.List()
	if len(listed) != 1 || listed[0].ID != created.ID || listed[0].Status != "launching" {
		t.Fatalf("list should show launching session immediately, got %+v", listed)
	}
}
