package desktop

import (
	"time"

	"siwap/internal/domain"
)

const (
	edgeRevealInterval     = 100 * time.Millisecond
	edgeRevealHoldDuration = time.Second
	edgeRevealCooldown     = 650 * time.Millisecond
	autoHideAnimSteps      = 8
	autoHideAnimInterval   = 20 * time.Millisecond
	autoHideCursorPadding  = 2
	dockSnapTolerance      = 12
	autoHidePeekSize       = 6
)

// startEdgeRevealWatcher 启动边缘呼出和自动隐藏监听
func (a *App) startEdgeRevealWatcher() {
	a.edgeMu.Lock()
	if a.edgeStop != nil {
		a.edgeMu.Unlock()
		return
	}
	stop := make(chan struct{})
	a.edgeStop = stop
	a.edgeMu.Unlock()

	go a.watchEdgeReveal(stop)
}

// stopEdgeRevealWatcher 停止边缘呼出监听
func (a *App) stopEdgeRevealWatcher() {
	a.edgeMu.Lock()
	defer a.edgeMu.Unlock()
	if a.edgeStop == nil {
		return
	}
	close(a.edgeStop)
	a.edgeStop = nil
}

// watchEdgeReveal 周期检测鼠标位置，处理自动隐藏和边缘呼出
func (a *App) watchEdgeReveal(stop <-chan struct{}) {
	ticker := time.NewTicker(edgeRevealInterval)
	defer ticker.Stop()
	lastReveal := time.Time{}
	var hideSince time.Time
	var candidate edgeRevealCandidate
	for {
		select {
		case <-ticker.C:
			if a.autoHideFrozen.Load() {
				continue
			}
			prefs := a.config.Preferences()
			if a.mainWindow != nil && a.mainWindow.IsVisible() {
				if a.autoHidePeeked.Load() {
					candidate = a.tickPeekExpand(prefs, candidate)
					hideSince = time.Time{}
					continue
				}
				hideSince, candidate = a.tickAutoHide(prefs, hideSince)
				continue
			}
			hideSince = time.Time{}
			if time.Since(lastReveal) < edgeRevealCooldown {
				continue
			}
			revealed, next := a.tickEdgeReveal(prefs, candidate)
			candidate = next
			if revealed {
				lastReveal = time.Now()
			}
		case <-stop:
			return
		}
	}
}

// tickAutoHide 在窗口可见时根据鼠标是否离开决定是否收起
func (a *App) tickAutoHide(prefs domain.Preferences, hideSince time.Time) (time.Time, edgeRevealCandidate) {
	if !prefs.AutoHideEnabled || a.settingsWindowIsVisible() {
		return time.Time{}, edgeRevealCandidate{}
	}
	edge, snapped := a.currentDockEdge()
	if !snapped {
		return time.Time{}, edgeRevealCandidate{}
	}
	x, y, ok := cursorPosition()
	if !ok {
		return time.Time{}, edgeRevealCandidate{}
	}
	if a.cursorOverMainWindow(x, y) {
		return time.Time{}, edgeRevealCandidate{}
	}
	now := time.Now()
	if hideSince.IsZero() {
		return now, edgeRevealCandidate{}
	}
	delay := time.Duration(domain.ClampAutoHideDelayMs(prefs.AutoHideDelayMs)) * time.Millisecond
	if now.Sub(hideSince) < delay {
		return hideSince, edgeRevealCandidate{}
	}
	a.slideHideMainWindow(edge)
	return time.Time{}, edgeRevealCandidate{}
}

// tickPeekExpand 在窗口收起到边缘细条后，鼠标移上去再展开
func (a *App) tickPeekExpand(prefs domain.Preferences, candidate edgeRevealCandidate) edgeRevealCandidate {
	if !prefs.AutoHideEnabled {
		a.slideShowMainWindow(domain.AutoHideEdgeLeft)
		return edgeRevealCandidate{}
	}
	x, y, ok := cursorPosition()
	if !ok || !a.cursorOverMainWindow(x, y) {
		return edgeRevealCandidate{}
	}
	now := time.Now()
	if candidate.since.IsZero() {
		return edgeRevealCandidate{x: x, y: y, since: now}
	}
	delay := time.Duration(domain.ClampAutoHideDelayMs(prefs.AutoHideRevealDelayMs)) * time.Millisecond
	if now.Sub(candidate.since) < delay {
		return candidate
	}
	edge, _ := a.currentDockEdge()
	a.slideShowMainWindow(edge)
	return edgeRevealCandidate{}
}

// tickEdgeReveal 在窗口隐藏时根据鼠标是否贴边决定是否展开
func (a *App) tickEdgeReveal(prefs domain.Preferences, candidate edgeRevealCandidate) (bool, edgeRevealCandidate) {
	x, y, ok := a.dockEdgeCursorPosition(prefs)
	if !ok {
		return false, edgeRevealCandidate{}
	}
	now := time.Now()
	if candidate.since.IsZero() || candidate.x != x || candidate.y != y {
		return false, edgeRevealCandidate{x: x, y: y, since: now}
	}
	hold := edgeRevealHoldDuration
	if prefs.AutoHideEnabled {
		hold = time.Duration(domain.ClampAutoHideDelayMs(prefs.AutoHideRevealDelayMs)) * time.Millisecond
	}
	if now.Sub(candidate.since) < hold {
		return false, candidate
	}
	if prefs.AutoHideEnabled {
		edge, snapped := a.currentDockEdge()
		if !snapped {
			_ = a.ShowWindow()
		} else {
			a.slideShowMainWindow(edge)
		}
	} else {
		_ = a.ShowWindow()
	}
	return true, edgeRevealCandidate{}
}

type edgeRevealCandidate struct {
	x     int
	y     int
	since time.Time
}

type screenRect struct {
	left   int
	top    int
	width  int
	height int
}

func (s screenRect) valid() bool {
	return s.width > 0 && s.height > 0
}

// dockEdgeCursorPosition 返回位于当前停靠边缘的鼠标坐标
func (a *App) dockEdgeCursorPosition(prefs domain.Preferences) (int, int, bool) {
	if a.mainWindow == nil || a.mainWindow.IsVisible() {
		return 0, 0, false
	}
	x, y, ok := cursorPosition()
	if !ok {
		return 0, 0, false
	}
	screen, hasScreen := a.screenRectForShownWindow()
	edge := domain.AutoHideEdgeLeft
	if prefs.AutoHideEnabled {
		snappedEdge, snapped := a.currentDockEdge()
		if !snapped {
			return 0, 0, false
		}
		edge = snappedEdge
	}
	return x, y, cursorAtDockEdge(edge, x, y, screen, hasScreen)
}

// leftEdgeCursorPosition 返回位于屏幕左边缘的鼠标坐标
func (a *App) leftEdgeCursorPosition() (int, int, bool) {
	return a.dockEdgeCursorPosition(domain.Preferences{})
}

// cursorAtDockEdge 判断鼠标是否位于指定屏幕边缘
func cursorAtDockEdge(edge string, x int, y int, screen screenRect, hasScreen bool) bool {
	switch domain.NormalizeAutoHideEdge(edge) {
	case domain.AutoHideEdgeRight:
		return cursorAtExactRightEdge(x, y, screen.left, screen.top, screen.width, screen.height, hasScreen)
	case domain.AutoHideEdgeTop:
		return cursorAtExactTopEdge(x, y, screen.left, screen.top, screen.width, screen.height, hasScreen)
	default:
		return cursorAtExactLeftEdge(x, y, screen.left, screen.top, screen.height, hasScreen)
	}
}

// cursorAtExactLeftEdge 判断鼠标是否位于屏幕精确左边缘
func cursorAtExactLeftEdge(x int, y int, left int, top int, height int, hasScreen bool) bool {
	if !hasScreen {
		return x <= 0
	}
	if y < top || y > top+height {
		return false
	}
	return x == left
}

// cursorAtExactRightEdge 判断鼠标是否位于屏幕精确右边缘
func cursorAtExactRightEdge(x int, y int, left int, top int, width int, height int, hasScreen bool) bool {
	if !hasScreen || width <= 0 {
		return false
	}
	if y < top || y > top+height {
		return false
	}
	return x == left+width-1
}

// cursorAtExactTopEdge 判断鼠标是否位于屏幕精确上边缘
func cursorAtExactTopEdge(x int, y int, left int, top int, width int, height int, hasScreen bool) bool {
	if !hasScreen || width <= 0 {
		return false
	}
	if x < left || x > left+width {
		return false
	}
	return y == top
}

// cursorInWindow 判断鼠标是否落在窗口矩形内
func cursorInWindow(x int, y int, winX int, winY int, width int, height int, padding int) bool {
	if width <= 0 || height <= 0 {
		return false
	}
	return x >= winX-padding && x < winX+width+padding && y >= winY-padding && y < winY+height+padding
}

type windowLayout struct {
	x      int
	y      int
	width  int
	height int
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

// snappedDockEdge 判断窗口是否贴在左或右边缘，未贴边时不自动隐藏
func snappedDockEdge(winX int, winW int, screen screenRect) (string, bool) {
	if !screen.valid() {
		return "", false
	}
	distLeft := absInt(winX - screen.left)
	distRight := absInt(screen.left + screen.width - (winX + winW))
	leftOn := distLeft <= dockSnapTolerance
	rightOn := distRight <= dockSnapTolerance
	if leftOn && (!rightOn || distLeft <= distRight) {
		return domain.AutoHideEdgeLeft, true
	}
	if rightOn {
		return domain.AutoHideEdgeRight, true
	}
	return "", false
}

// peekWindowLayout 返回贴左或右边缘收起后仍露出一条的位置
func peekWindowLayout(edge string, shownX int, shownY int, width int, height int, peek int, screen screenRect) windowLayout {
	if peek <= 0 {
		peek = autoHidePeekSize
	}
	if domain.NormalizeAutoHideEdge(edge) == domain.AutoHideEdgeRight {
		x := shownX + width - peek
		if screen.valid() {
			x = screen.left + screen.width - peek
		}
		return windowLayout{x: x, y: shownY, width: width, height: height}
	}
	x := shownX - width + peek
	if screen.valid() {
		x = screen.left - width + peek
	}
	return windowLayout{x: x, y: shownY, width: width, height: height}
}

// currentDockEdge 返回窗口当前贴靠的左右边缘；未贴边时不自动隐藏
func (a *App) currentDockEdge() (string, bool) {
	x, y, width, _ := a.shownWindowGeometry()
	screen, ok := a.usableScreenRectAt(x, y)
	if !ok {
		screen, ok = a.screenRectAt(x, y)
	}
	if !ok {
		return "", false
	}
	return snappedDockEdge(x, width, screen)
}

// shownWindowGeometry 返回窗口展开时的尺寸和坐标
func (a *App) shownWindowGeometry() (x int, y int, width int, height int) {
	if a.autoHidePeeked.Load() || a.autoHideFrozen.Load() {
		return a.sidebarWindowGeometry()
	}
	if a.mainWindow != nil && a.mainWindow.IsVisible() {
		width, height = a.mainWindow.Size()
		x, y = a.mainWindow.Position()
		if width > 0 && height > 0 {
			return x, y, width, height
		}
	}
	return a.sidebarWindowGeometry()
}

// cursorOverMainWindow 判断鼠标是否仍在主窗口上
func (a *App) cursorOverMainWindow(x int, y int) bool {
	if a.mainWindow == nil || !a.mainWindow.IsVisible() {
		return false
	}
	winX, winY := a.mainWindow.Position()
	width, height := a.mainWindow.Size()
	return cursorInWindow(x, y, winX, winY, width, height, autoHideCursorPadding)
}

// slideHideMainWindow 将主窗口沿边缘收到只剩一条，不隐藏窗口
func (a *App) slideHideMainWindow(edge string) {
	a.windowActionMu.Lock()
	defer a.windowActionMu.Unlock()
	if a.mainWindow == nil || !a.mainWindow.IsVisible() || a.autoHidePeeked.Load() {
		return
	}
	a.rememberMainWindowSize()
	fromX, fromY := a.mainWindow.Position()
	width, height := a.mainWindow.Size()
	screen, ok := a.usableScreenRectAt(fromX, fromY)
	if !ok {
		screen, _ = a.screenRectAt(fromX, fromY)
	}
	from := windowLayout{x: fromX, y: fromY, width: width, height: height}
	to := peekWindowLayout(edge, fromX, fromY, width, height, autoHidePeekSize, screen)
	a.autoHideFrozen.Store(true)
	a.animateWindowLayout(from, to)
	a.applyAlwaysOnTopPreference()
	a.autoHidePeeked.Store(true)
	a.autoHideFrozen.Store(false)
}

// slideShowMainWindow 将主窗口从边缘细条渐进展开
func (a *App) slideShowMainWindow(edge string) {
	a.windowActionMu.Lock()
	defer a.windowActionMu.Unlock()
	if a.mainWindow == nil {
		return
	}
	toX, toY, width, height := a.sidebarWindowGeometry()
	fromX, fromY := a.mainWindow.Position()
	fromW, fromH := a.mainWindow.Size()
	if !a.mainWindow.IsVisible() {
		screen, _ := a.usableScreenRectAt(toX, toY)
		peek := peekWindowLayout(edge, toX, toY, width, height, autoHidePeekSize, screen)
		fromX, fromY, fromW, fromH = peek.x, peek.y, peek.width, peek.height
	}
	from := windowLayout{x: fromX, y: fromY, width: fromW, height: fromH}
	to := windowLayout{x: toX, y: toY, width: width, height: height}
	a.autoHideFrozen.Store(true)
	a.autoHidePeeked.Store(false)
	if !a.mainWindow.IsVisible() {
		a.mainWindow.SetMinSize(from.width, from.height)
		a.mainWindow.SetSize(from.width, from.height)
		a.mainWindow.SetPosition(from.x, from.y)
		a.mainWindow.Show()
		a.mainWindow.Restore()
	}
	a.animateWindowLayout(from, to)
	a.autoHideFrozen.Store(false)
	a.applyMainWindowScreenLimits()
	a.applyAlwaysOnTopPreference()
	a.mainWindow.Focus()
	a.deferShowDockIcon()
}

// animateWindowLayout 在两个窗口布局之间逐步过渡位置和尺寸
func (a *App) animateWindowLayout(from windowLayout, to windowLayout) {
	if a.mainWindow == nil {
		return
	}
	minWidth := to.width
	if from.width < minWidth {
		minWidth = from.width
	}
	minHeight := to.height
	if from.height < minHeight {
		minHeight = from.height
	}
	if minWidth < 1 {
		minWidth = 1
	}
	if minHeight < 1 {
		minHeight = 1
	}
	a.mainWindow.SetMinSize(minWidth, minHeight)
	maxWidth := to.width
	if from.width > maxWidth {
		maxWidth = from.width
	}
	maxHeight := to.height
	if from.height > maxHeight {
		maxHeight = from.height
	}
	a.mainWindow.SetMaxSize(maxWidth, maxHeight)
	for step := 1; step <= autoHideAnimSteps; step++ {
		layout := windowLayout{
			x:      from.x + (to.x-from.x)*step/autoHideAnimSteps,
			y:      from.y + (to.y-from.y)*step/autoHideAnimSteps,
			width:  from.width + (to.width-from.width)*step/autoHideAnimSteps,
			height: from.height + (to.height-from.height)*step/autoHideAnimSteps,
		}
		a.mainWindow.SetSize(layout.width, layout.height)
		a.mainWindow.SetPosition(layout.x, layout.y)
		time.Sleep(autoHideAnimInterval)
	}
}

// primaryScreenEdge 返回主屏幕左边缘位置
func (a *App) primaryScreenEdge() (left int, top int, height int, ok bool) {
	screen, valid := a.primaryScreenRect()
	return screen.left, screen.top, screen.height, valid
}

// primaryScreenRect 返回主屏幕矩形
func (a *App) primaryScreenRect() (screenRect, bool) {
	return a.screenRectAt(0, 0)
}

// primaryUsableScreenRect 返回主屏幕可用矩形
func (a *App) primaryUsableScreenRect() (screenRect, bool) {
	return a.usableScreenRectAt(0, 0)
}

// screenRectForShownWindow 返回展开窗口所在屏幕
func (a *App) screenRectForShownWindow() (screenRect, bool) {
	x, y, _, _ := a.shownWindowGeometry()
	return a.screenRectAt(x, y)
}

// screenRectAt 返回包含指定点的屏幕矩形
func (a *App) screenRectAt(px int, py int) (screenRect, bool) {
	return a.lookupScreenRect(px, py, false)
}

// usableScreenRectAt 返回包含指定点的屏幕可用矩形
func (a *App) usableScreenRectAt(px int, py int) (screenRect, bool) {
	return a.lookupScreenRect(px, py, true)
}

// lookupScreenRect 查找包含指定点的屏幕矩形
func (a *App) lookupScreenRect(px int, py int, usable bool) (screenRect, bool) {
	if a.desktop == nil {
		return screenRect{}, false
	}
	screens := a.desktop.Screen.GetAll()
	var match, fallback screenRect
	hasMatch, hasFallback := false, false
	for _, item := range screens {
		if item == nil {
			continue
		}
		rect := screenRectFromWailsItem(
			item.X,
			item.Y,
			item.Size.Width,
			item.Size.Height,
			item.Bounds.Width,
			item.Bounds.Height,
			item.WorkArea.X,
			item.WorkArea.Y,
			item.WorkArea.Width,
			item.WorkArea.Height,
			usable,
		)
		if !rect.valid() {
			continue
		}
		if !hasFallback || item.IsPrimary {
			fallback = rect
			hasFallback = true
		}
		if pointInScreen(px, py, rect) {
			match = rect
			hasMatch = true
		}
	}
	if hasMatch {
		return match, true
	}
	if !hasFallback {
		if primary := a.desktop.Screen.GetPrimary(); primary != nil {
			fallback = screenRectFromWailsItem(
				primary.X,
				primary.Y,
				primary.Size.Width,
				primary.Size.Height,
				primary.Bounds.Width,
				primary.Bounds.Height,
				primary.WorkArea.X,
				primary.WorkArea.Y,
				primary.WorkArea.Width,
				primary.WorkArea.Height,
				usable,
			)
			hasFallback = fallback.valid()
		}
	}
	return fallback, hasFallback
}

func screenRectFromWailsItem(x int, y int, sizeW int, sizeH int, boundsW int, boundsH int, workX int, workY int, workW int, workH int, usable bool) screenRect {
	if usable {
		return wailsUsableRect(x, y, sizeW, sizeH, boundsW, boundsH, workX, workY, workW, workH)
	}
	return wailsScreenRect(x, y, sizeW, sizeH, boundsW, boundsH, workW, workH)
}

func pointInScreen(x int, y int, screen screenRect) bool {
	return x >= screen.left && x < screen.left+screen.width && y >= screen.top && y < screen.top+screen.height
}

func wailsScreenRect(x int, y int, sizeW int, sizeH int, boundsW int, boundsH int, workW int, workH int) screenRect {
	width := sizeW
	if width == 0 {
		width = boundsW
	}
	if width == 0 {
		width = workW
	}
	height := sizeH
	if height == 0 {
		height = boundsH
	}
	if height == 0 {
		height = workH
	}
	return screenRect{left: x, top: y, width: width, height: height}
}

func wailsUsableRect(x int, y int, sizeW int, sizeH int, boundsW int, boundsH int, workX int, workY int, workW int, workH int) screenRect {
	if workW > 0 && workH > 0 {
		return screenRect{left: workX, top: workY, width: workW, height: workH}
	}
	return wailsScreenRect(x, y, sizeW, sizeH, boundsW, boundsH, workW, workH)
}

// settingsWindowIsVisible 判断设置窗口是否可见
func (a *App) settingsWindowIsVisible() bool {
	if a.settingsWindow == nil {
		return false
	}
	return a.settingsWindow.IsVisible()
}
