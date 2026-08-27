package desktop

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"siwap/internal/domain"
)

// ShowWindow 显示主窗口并切到前台
func (a *App) ShowWindow() domain.ActionResult {
	a.windowActionMu.Lock()
	defer a.windowActionMu.Unlock()
	return a.showWindowLocked()
}

// showWindowLocked 在持锁状态下显示主窗口
func (a *App) showWindowLocked() domain.ActionResult {
	if a.mainWindow == nil {
		return domain.ActionResult{OK: false, Status: "missing", Message: "Wails window is not ready."}
	}
	a.autoHideFrozen.Store(false)
	a.autoHidePeeked.Store(false)
	a.restoreMainWindowGeometry()
	a.applyAlwaysOnTopPreference()
	a.mainWindow.Show()
	a.mainWindow.Restore()
	a.mainWindow.Focus()
	a.deferShowDockIcon()
	return domain.ActionResult{OK: true, Status: "shown", Message: "Window shown."}
}

// HideWindow 隐藏主窗口
func (a *App) HideWindow() domain.ActionResult {
	a.windowActionMu.Lock()
	defer a.windowActionMu.Unlock()
	return a.hideWindowLocked()
}

// toggleWindow 在状态栏图标点击时显示或隐藏主窗口
func (a *App) toggleWindow() domain.ActionResult {
	a.windowActionMu.Lock()
	defer a.windowActionMu.Unlock()
	if a.mainWindow == nil {
		return domain.ActionResult{OK: false, Status: "missing", Message: "Wails window is not ready."}
	}
	if a.mainWindow.IsVisible() {
		return a.hideWindowLocked()
	}
	return a.showWindowLocked()
}

// hideWindowLocked 在持锁状态下隐藏主窗口
func (a *App) hideWindowLocked() domain.ActionResult {
	if a.mainWindow == nil {
		return domain.ActionResult{OK: false, Status: "missing", Message: "Wails window is not ready."}
	}
	if !a.autoHidePeeked.Load() {
		a.rememberMainWindowSize()
	}
	a.autoHidePeeked.Store(false)
	a.hideWindowFrameLocked()
	return domain.ActionResult{OK: true, Status: "hidden", Message: "Window hidden."}
}

// hideWindowFrameLocked 仅隐藏主窗口，不改写已保存的展开位置
func (a *App) hideWindowFrameLocked() {
	if a.mainWindow == nil {
		return
	}
	a.mainWindow.Hide()
	a.applyDockPreferenceForWindowState(a.config.Preferences().ShowDockIcon, false)
}

// Quit 退出桌面应用
func (a *App) Quit() domain.ActionResult {
	_ = a.config.Flush()
	if a.desktop != nil {
		a.desktop.Quit()
	}
	return domain.ActionResult{OK: true, Status: "quit", Message: "Quit requested."}
}

// ToggleAlwaysOnTop 切换主窗口置顶状态
func (a *App) ToggleAlwaysOnTop() (domain.WindowState, error) {
	prefs := a.config.Preferences()
	prefs.AlwaysOnTop = !prefs.AlwaysOnTop
	updated, err := a.config.UpdatePreferences(prefs)
	a.applyAlwaysOnTopPreference()
	return domain.WindowState{Width: updated.WindowWidth, Height: updated.WindowHeight, AlwaysOnTop: updated.AlwaysOnTop, Mode: "normal"}, err
}

// applyAlwaysOnTopPreference 按用户设置应用置顶，收起时也不再强制置顶
func (a *App) applyAlwaysOnTopPreference() {
	if a.mainWindow == nil {
		return
	}
	a.mainWindow.SetAlwaysOnTop(a.config.Preferences().AlwaysOnTop)
}

// ResetSidebarWindow 重置侧边栏窗口尺寸和位置
func (a *App) ResetSidebarWindow() domain.WindowState {
	a.windowActionMu.Lock()
	defer a.windowActionMu.Unlock()
	prefs := a.config.Preferences()
	prefs.WindowX = 0
	prefs.WindowY = 0
	prefs.WindowPositionSaved = false
	_, _ = a.config.UpdatePreferences(prefs)
	a.alignSidebarWindow()
	if a.mainWindow != nil {
		a.mainWindow.Show()
	}
	prefs = a.config.Preferences()
	return domain.WindowState{Width: prefs.WindowWidth, Height: prefs.WindowHeight, AlwaysOnTop: prefs.AlwaysOnTop, Mode: "sidebar"}
}

// handleSecondInstanceLaunch 处理第二个应用实例的启动请求
func (a *App) handleSecondInstanceLaunch(data application.SecondInstanceData) {
	for _, arg := range data.Args {
		if arg == resetSidebarWindowFlag {
			_ = a.ResetSidebarWindow()
			return
		}
	}
	_ = a.ShowWindow()
}

// alignSidebarWindow 将侧边栏窗口对齐到屏幕左侧
func (a *App) alignSidebarWindow() {
	if a.mainWindow == nil {
		return
	}
	a.applyMainWindowScreenLimits()
	x, y, width, height := a.sidebarWindowGeometry()
	a.setMainWindowFrame(x, y, width, height)
}

// restoreMainWindowGeometry 启动或重新显示时恢复上次保存的位置和大小
func (a *App) restoreMainWindowGeometry() {
	if a.mainWindow == nil {
		a.windowFrameReady.Store(true)
		return
	}
	x, y, width, height := a.sidebarWindowGeometry()
	a.setMainWindowFrame(x, y, width, height)
	a.applyMainWindowScreenLimits()
	if cx, cy := a.mainWindow.Position(); cx != x || cy != y {
		a.mainWindow.SetPosition(x, y)
	}
	a.windowFrameReady.Store(true)
}

// shouldRememberMainWindowFrame 启动恢复完成前不把系统默认位置写进配置
func (a *App) shouldRememberMainWindowFrame() bool {
	return a.windowFrameReady.Load() && !a.autoHideFrozen.Load() && !a.autoHidePeeked.Load()
}

// rememberMainWindowSize 保存主窗口尺寸和位置
func (a *App) rememberMainWindowSize() {
	if !a.shouldRememberMainWindowFrame() {
		return
	}
	if a.mainWindow == nil {
		return
	}
	width, height := a.mainWindow.Size()
	x, y := a.mainWindow.Position()
	if width <= 0 || height <= 0 {
		return
	}
	prefs := a.config.Preferences()
	if prefs.PanelWidth == width && prefs.WindowWidth == width && prefs.WindowHeight == height && prefs.WindowX == x && prefs.WindowY == y {
		return
	}
	prefs.PanelWidth = width
	prefs.WindowWidth = width
	prefs.WindowHeight = height
	prefs.WindowX = x
	prefs.WindowY = y
	prefs.WindowPositionSaved = true
	updated, err := a.config.UpdatePreferences(prefs)
	if err == nil {
		a.emit("preferences:updated", updated)
	}
}

// sidebarWindowGeometry 计算侧边栏窗口尺寸和坐标
func (a *App) sidebarWindowGeometry() (x int, y int, width int, height int) {
	prefs := a.config.Preferences()
	screen, ok := a.usableScreenRectAt(prefs.WindowX, prefs.WindowY)
	if !ok {
		screen, ok = a.primaryUsableScreenRect()
	}
	minWidth, maxWidth, minHeight, maxHeight := mainWindowSizeLimits(screen.width, screen.height)
	preferredWidth := prefs.WindowWidth
	if preferredWidth <= 0 {
		preferredWidth = prefs.PanelWidth
	}
	width = clampMainWindowWidth(preferredWidth, minWidth, maxWidth)
	height = clampMainWindowHeight(prefs.WindowHeight, minHeight, maxHeight)
	if prefs.WindowPositionSaved && ok {
		return prefs.WindowX, prefs.WindowY, width, height
	}
	if ok {
		return screen.left, screen.top, width, height
	}
	if prefs.WindowPositionSaved {
		return prefs.WindowX, prefs.WindowY, width, height
	}
	return 0, 0, width, height
}

// applyMainWindowScreenLimits 只限制宽高；改尺寸后立刻写回原位置，避免 macOS 把窗口居中
func (a *App) applyMainWindowScreenLimits() {
	if a.mainWindow == nil || a.autoHideFrozen.Load() || a.autoHidePeeked.Load() {
		return
	}
	x, y := a.mainWindow.Position()
	currentWidth, currentHeight := a.mainWindow.Size()
	screen, ok := a.usableScreenRectAt(x, y)
	if !ok {
		screen, _ = a.primaryUsableScreenRect()
	}
	minWidth, maxWidth, minHeight, maxHeight := mainWindowSizeLimits(screen.width, screen.height)
	width := clampMainWindowWidth(currentWidth, minWidth, maxWidth)
	height := clampMainWindowHeight(currentHeight, minHeight, maxHeight)
	a.mainWindow.SetMinSize(minWidth, minHeight)
	a.mainWindow.SetMaxSize(maxWidth, maxHeight)
	if currentWidth != width || currentHeight != height {
		a.mainWindow.SetSize(width, height)
	}
	if cx, cy := a.mainWindow.Position(); cx != x || cy != y {
		a.mainWindow.SetPosition(x, y)
	}
}

// setMainWindowFrame 先改尺寸再写位置，避免 SetSize 把窗口弹到屏幕中间
func (a *App) setMainWindowFrame(x int, y int, width int, height int) {
	if a.mainWindow == nil {
		return
	}
	a.mainWindow.SetSize(width, height)
	a.mainWindow.SetPosition(x, y)
}

// mainWindowSizeLimits 返回主窗口宽高上下限：最大高度为屏幕可用高度，最大宽度为屏幕宽 1/4
func mainWindowSizeLimits(screenWidth int, screenHeight int) (minWidth int, maxWidth int, minHeight int, maxHeight int) {
	maxHeight = screenHeight
	if maxHeight <= 0 {
		maxHeight = 900
	}
	minHeight = 620
	if minHeight > maxHeight {
		minHeight = maxHeight
	}
	maxWidth = screenWidth / 4
	if maxWidth <= 0 {
		maxWidth = 320
	}
	minWidth = 260
	if minWidth > maxWidth {
		minWidth = maxWidth
	}
	return minWidth, maxWidth, minHeight, maxHeight
}

// windowLimitsFromDesktop 从当前桌面屏幕读取主窗口尺寸限制
func windowLimitsFromDesktop(desktop *application.App) (minWidth int, maxWidth int, minHeight int, maxHeight int) {
	if desktop == nil {
		return mainWindowSizeLimits(0, 0)
	}
	screen := desktop.Screen.GetPrimary()
	if screen == nil {
		screens := desktop.Screen.GetAll()
		if len(screens) > 0 {
			screen = screens[0]
			for _, item := range screens {
				if item != nil && item.IsPrimary {
					screen = item
				}
			}
		}
	}
	if screen == nil {
		return mainWindowSizeLimits(0, 0)
	}
	rect := wailsUsableRect(
		screen.X,
		screen.Y,
		screen.Size.Width,
		screen.Size.Height,
		screen.Bounds.Width,
		screen.Bounds.Height,
		screen.WorkArea.X,
		screen.WorkArea.Y,
		screen.WorkArea.Width,
		screen.WorkArea.Height,
	)
	return mainWindowSizeLimits(rect.width, rect.height)
}

// clampMainWindowHeight 将窗口高度限制在最小值和屏幕可用最大高度之间
func clampMainWindowHeight(height int, minHeight int, maxHeight int) int {
	if maxHeight <= 0 {
		maxHeight = 900
	}
	if minHeight <= 0 || minHeight > maxHeight {
		minHeight = maxHeight
		if maxHeight >= 620 {
			minHeight = 620
		}
	}
	if height <= 0 {
		return maxHeight
	}
	return clampInt(height, minHeight, maxHeight)
}

// clampMainWindowWidth 将窗口宽度限制在最小宽度和屏幕 1/4 之间
func clampMainWindowWidth(width int, minWidth int, maxWidth int) int {
	if maxWidth <= 0 {
		maxWidth = 320
	}
	if minWidth <= 0 || minWidth > maxWidth {
		minWidth = maxWidth
		if maxWidth >= 260 {
			minWidth = 260
		}
	}
	if width <= 0 {
		if maxWidth < 320 {
			return maxWidth
		}
		return 320
	}
	return clampInt(width, minWidth, maxWidth)
}

// applyTheme 应用当前主题到桌面窗口和菜单
func (a *App) applyTheme(appearance string) {
	colour := windowBackgroundColour(appearance, a.systemDarkMode())
	if a.mainWindow != nil {
		a.mainWindow.SetBackgroundColour(colour)
	}
	if a.settingsWindow != nil {
		a.settingsWindow.SetBackgroundColour(colour)
	}
}

// menuText 根据语言偏好返回菜单文案
func (a *App) menuText(zh string, en string) string {
	if a.config.Preferences().Language == "en" {
		return en
	}
	return zh
}

// systemDarkMode 判断系统当前是否为深色模式
func (a *App) systemDarkMode() bool {
	if a.desktop == nil || a.desktop.Env == nil {
		return false
	}
	return a.desktop.Env.IsDarkMode()
}

// clampInt 将整数限制在指定范围内
func clampInt(value int, min int, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
