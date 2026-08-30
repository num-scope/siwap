package desktop

import (
	"embed"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
)

// Run 创建并运行 Wails 桌面应用
func Run(assets embed.FS) error {
	service := NewApp()
	prefs := service.config.Preferences()
	dockService := dock.New()
	service.attachDockService(dockService)

	desktop := application.New(application.Options{
		Name:        "Siwap",
		Description: "Siwap desktop workspace switcher",
		Services: []application.Service{
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
			ActivationPolicy: dockActivationPolicy(),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               "siwap-main",
			OnSecondInstanceLaunch: service.handleSecondInstanceLaunch,
		},
		ShouldQuit: func() bool {
			service.rememberMainWindowSize()
			_ = service.config.Flush()
			return true
		},
	})

	desktop.Menu.Set(appMenu(service))

	minWidth, maxWidth, minHeight, maxHeight := windowLimitsFromDesktop(desktop)
	preferredWidth := prefs.WindowWidth
	if preferredWidth <= 0 {
		preferredWidth = prefs.PanelWidth
	}
	windowWidth := clampMainWindowWidth(preferredWidth, minWidth, maxWidth)
	windowHeight := clampMainWindowHeight(prefs.WindowHeight, minHeight, maxHeight)

	windowOpts := application.WebviewWindowOptions{
		Name:                       "main",
		Title:                      "Siwap",
		Width:                      windowWidth,
		Height:                     windowHeight,
		MinWidth:                   minWidth,
		MinHeight:                  minHeight,
		MaxWidth:                   maxWidth,
		MaxHeight:                  maxHeight,
		AlwaysOnTop:                false,
		UseApplicationMenu:         true,
		BackgroundColour:           windowBackgroundColour(prefs.Appearance, desktop.Env.IsDarkMode()),
		Mac:                        macWindowChrome(prefs.Appearance),
		Windows:                    windowsWindowChrome(prefs.Appearance),
		DefaultContextMenuDisabled: true,
		URL:                        "/",
	}
	windowOpts.InitialPosition = application.WindowXY
	if prefs.WindowPositionSaved {
		windowOpts.X = prefs.WindowX
		windowOpts.Y = prefs.WindowY
	} else {
		windowOpts.X = 0
		windowOpts.Y = 0
	}
	mainWindow := desktop.Window.NewWithOptions(windowOpts)
	service.attachDesktop(desktop, mainWindow)
	service.ensureStatusItem()

	mainWindow.RegisterHook(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		service.applyTheme(service.config.Preferences().Appearance)
		service.restoreMainWindowGeometry()
		service.showDockForForegroundWindow()
		service.registerShortcut(service.config.Preferences().GlobalShortcut)
		_ = service.applyLaunchAtLogin(service.config.Preferences().LaunchAtLogin)
		service.startEdgeRevealWatcher()
		service.startSessionWatcher()
	})
	desktop.Event.OnApplicationEvent(events.Common.ThemeChanged, func(*application.ApplicationEvent) {
		service.applyTheme(service.config.Preferences().Appearance)
	})
	mainWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		_ = service.HideWindow()
	})
	mainWindow.RegisterHook(events.Common.WindowDidResize, func(*application.WindowEvent) {
		service.rememberMainWindowSize()
	})
	mainWindow.RegisterHook(events.Common.WindowDidMove, func(*application.WindowEvent) {
		service.rememberMainWindowSize()
	})
	mainWindow.RegisterHook(events.Common.WindowFocus, func(*application.WindowEvent) {
		go service.handleMainWindowFocus()
	})
	mainWindow.RegisterHook(events.Common.WindowLostFocus, func(*application.WindowEvent) {
		go service.handleMainWindowLostFocus()
	})

	return desktop.Run()
}

// appMenu 构造桌面应用菜单
func appMenu(app *App) *application.Menu {
	root := application.NewMenu()
	appMenu := root.AddSubmenu("Siwap")
	showItem := appMenu.Add(app.menuText("显示主窗口", "Show Main Window"))
	if accel := wailsAccelerator(app.config.Preferences().GlobalShortcut); accel != "" {
		showItem.SetAccelerator(accel)
	}
	showItem.OnClick(func(*application.Context) { _ = app.ShowWindow() })
	appMenu.Add(app.menuText("隐藏主窗口", "Hide Main Window")).SetAccelerator("CmdOrCtrl+h").OnClick(func(*application.Context) { _ = app.HideWindow() })
	appMenu.Add(app.menuText("设置...", "Settings...")).SetAccelerator("CmdOrCtrl+,").OnClick(func(*application.Context) { _ = app.RunAction("settings") })
	appMenu.AddSeparator()
	appMenu.Add(app.menuText("退出", "Quit")).SetAccelerator("CmdOrCtrl+q").OnClick(func(*application.Context) { _ = app.Quit() })

	root.AddRole(application.EditMenu)

	sessions := root.AddSubmenu(app.menuText("会话", "Sessions"))
	sessions.Add(app.menuText("清理会话", "Clear Sessions")).SetAccelerator("CmdOrCtrl+Shift+delete").OnClick(func(*application.Context) { _ = app.ClearSessions() })

	windowMenu := root.AddSubmenu(app.menuText("窗口", "Window"))
	windowMenu.Add(app.menuText("重置位置", "Reset Position")).OnClick(func(*application.Context) { _ = app.ResetSidebarWindow() })
	return root
}
