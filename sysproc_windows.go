//go:build windows

package main

import "syscall"

func launcherSysProcAttr() *syscall.SysProcAttr {
	return nil
}
