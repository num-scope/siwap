package desktop

import (
	"time"
)

const sessionWatchInterval = time.Second

// startSessionWatcher 启动终端窗口消失后的会话自动清理
func (a *App) startSessionWatcher() {
	a.sessionWatchMu.Lock()
	if a.sessionWatchStop != nil {
		a.sessionWatchMu.Unlock()
		return
	}
	stop := make(chan struct{})
	a.sessionWatchStop = stop
	a.sessionWatchMu.Unlock()

	go a.watchClosedTerminalSessions(stop)
}

// stopSessionWatcher 停止会话窗口监听
func (a *App) stopSessionWatcher() {
	a.sessionWatchMu.Lock()
	defer a.sessionWatchMu.Unlock()
	if a.sessionWatchStop == nil {
		return
	}
	close(a.sessionWatchStop)
	a.sessionWatchStop = nil
}

// watchClosedTerminalSessions 周期检查终端窗口是否还在，关掉则从应用内移除会话
func (a *App) watchClosedTerminalSessions(stop <-chan struct{}) {
	ticker := time.NewTicker(sessionWatchInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			a.pruneClosedTerminalSessions()
		case <-stop:
			return
		}
	}
}

// pruneClosedTerminalSessions 移除用户已直接关闭的终端窗口对应的会话
func (a *App) pruneClosedTerminalSessions() {
	sessions := a.sessions.List()
	if len(sessions) == 0 {
		return
	}
	missing := a.terminals.MissingTrackedSessionIDs(sessions, time.Now())
	if len(missing) == 0 {
		return
	}
	removed := false
	for _, id := range missing {
		if _, ok := a.sessions.Remove(id); ok {
			removed = true
		}
	}
	if removed {
		a.emit("sessions:updated", a.listSessions())
	}
}
