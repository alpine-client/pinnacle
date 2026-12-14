//go:build unix

package main

import "syscall"

// launcherSysProcAttr starts the launcher in its own session so it is detached from the controlling terminal.
func launcherSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
