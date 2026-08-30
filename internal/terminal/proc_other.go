//go:build !windows

package terminal

import "os/exec"

func applyWindowsProcAttr(*exec.Cmd) {}
