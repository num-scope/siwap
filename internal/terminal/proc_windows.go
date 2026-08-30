//go:build windows

package terminal

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// applyWindowsProcAttr 隐藏启动器控制台，避免 GUI 进程拉起 wt/cmd 时多出一个窗口
func applyWindowsProcAttr(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
