package desktop

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.design/x/hotkey"

	"siwap/internal/domain"
)

// registerShortcut 注册全局呼出快捷键
func (a *App) registerShortcut(shortcut string) {
	if a.desktop == nil {
		return
	}
	// Carbon 注册会 dispatch_sync 到主线程，必须在后台调用以免死锁
	gen := a.hotkeyGeneration.Add(1)
	go a.applyShortcut(shortcut, gen)
}

// applyShortcut 在后台线程注册全局快捷键
func (a *App) applyShortcut(shortcut string, gen uint64) {
	mods, key, ok := parseShortcut(shortcut)
	a.hotkeyMu.Lock()
	defer a.hotkeyMu.Unlock()
	if gen != a.hotkeyGeneration.Load() {
		return
	}
	if !ok {
		a.unregisterShortcutLocked()
		return
	}
	if a.hotkey != nil && a.hotkeyShortcut == shortcut {
		return
	}
	a.unregisterShortcutLocked()
	hk := hotkey.New(mods, key)
	if err := hk.Register(); err != nil {
		a.emit("shortcut:updated", domain.ActionResult{OK: false, Status: "failed", Message: err.Error()})
		return
	}
	if gen != a.hotkeyGeneration.Load() {
		_ = hk.Unregister()
		return
	}
	stop := make(chan struct{})
	a.hotkey = hk
	a.hotkeyStop = stop
	a.hotkeyShortcut = shortcut
	a.emit("shortcut:updated", domain.ActionResult{OK: true, Status: "registered", Message: shortcut})
	a.refreshStatusItemMenu()
	go func(hk *hotkey.Hotkey, stop chan struct{}) {
		for {
			select {
			case <-hk.Keydown():
				application.InvokeAsync(func() {
					_ = a.summonWindow()
				})
			case <-stop:
				return
			}
		}
	}(hk, stop)
}

// unregisterShortcut 注销当前全局快捷键
func (a *App) unregisterShortcut() {
	a.hotkeyGeneration.Add(1)
	a.hotkeyMu.Lock()
	defer a.hotkeyMu.Unlock()
	a.unregisterShortcutLocked()
}

// unregisterShortcutLocked 在持锁状态下注销全局快捷键
func (a *App) unregisterShortcutLocked() {
	if a.hotkeyStop != nil {
		close(a.hotkeyStop)
		a.hotkeyStop = nil
	}
	if a.hotkey != nil {
		_ = a.hotkey.Unregister()
		a.hotkey = nil
	}
	a.hotkeyShortcut = ""
}

// parseShortcut 将配置字符串解析为快捷键组合
func parseShortcut(shortcut string) ([]hotkey.Modifier, hotkey.Key, bool) {
	parts := strings.FieldsFunc(shortcut, func(r rune) bool {
		return r == '+' || r == ' ' || r == '-'
	})
	var mods []hotkey.Modifier
	var key hotkey.Key
	hasKey := false
	for _, part := range parts {
		token := strings.ToLower(strings.TrimSpace(part))
		if token == "" {
			continue
		}
		if mod, ok := shortcutModifier(token); ok {
			mods = append(mods, mod)
			continue
		}
		parsed, ok := shortcutKey(token)
		if !ok || hasKey {
			return nil, 0, false
		}
		key = parsed
		hasKey = true
	}
	return mods, key, hasKey
}

// shortcutKey 将按键名称转换为 hotkey 键值
func shortcutKey(token string) (hotkey.Key, bool) {
	keys := map[string]hotkey.Key{
		"a": hotkey.KeyA, "b": hotkey.KeyB, "c": hotkey.KeyC, "d": hotkey.KeyD,
		"e": hotkey.KeyE, "f": hotkey.KeyF, "g": hotkey.KeyG, "h": hotkey.KeyH,
		"i": hotkey.KeyI, "j": hotkey.KeyJ, "k": hotkey.KeyK, "l": hotkey.KeyL,
		"m": hotkey.KeyM, "n": hotkey.KeyN, "o": hotkey.KeyO, "p": hotkey.KeyP,
		"q": hotkey.KeyQ, "r": hotkey.KeyR, "s": hotkey.KeyS, "t": hotkey.KeyT,
		"u": hotkey.KeyU, "v": hotkey.KeyV, "w": hotkey.KeyW, "x": hotkey.KeyX,
		"y": hotkey.KeyY, "z": hotkey.KeyZ, "0": hotkey.Key0, "1": hotkey.Key1,
		"2": hotkey.Key2, "3": hotkey.Key3, "4": hotkey.Key4, "5": hotkey.Key5,
		"6": hotkey.Key6, "7": hotkey.Key7, "8": hotkey.Key8, "9": hotkey.Key9,
		"space": hotkey.KeySpace, "f1": hotkey.KeyF1, "f2": hotkey.KeyF2,
		"f3": hotkey.KeyF3, "f4": hotkey.KeyF4, "f5": hotkey.KeyF5,
		"f6": hotkey.KeyF6, "f7": hotkey.KeyF7, "f8": hotkey.KeyF8,
		"f9": hotkey.KeyF9, "f10": hotkey.KeyF10, "f11": hotkey.KeyF11,
		"f12": hotkey.KeyF12,
	}
	key, ok := keys[token]
	return key, ok
}

// wailsAccelerator 将偏好快捷键转换为菜单加速键
func wailsAccelerator(shortcut string) string {
	parts := strings.FieldsFunc(shortcut, func(r rune) bool {
		return r == '+' || r == ' ' || r == '-'
	})
	var mods []string
	var key string
	for _, part := range parts {
		token := strings.ToLower(strings.TrimSpace(part))
		if token == "" {
			continue
		}
		switch token {
		case "option", "alt":
			mods = append(mods, "Alt")
		case "ctrl", "control":
			mods = append(mods, "Ctrl")
		case "shift":
			mods = append(mods, "Shift")
		case "cmd", "command", "meta", "super", "win", "windows":
			mods = append(mods, "Cmd")
		default:
			if key != "" {
				return ""
			}
			key = token
		}
	}
	if key == "" || len(mods) == 0 {
		return ""
	}
	return strings.Join(append(mods, key), "+")
}
