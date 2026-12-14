package main

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/alpine-client/pinnacle/sentry"
	"github.com/alpine-client/pinnacle/ui"
)

// launcherHost is the executable in Contents/MacOS that runs the JVM in-process. Its process belongs to
// Alpine Client.app, so the Dock shows the launcher as Alpine Client rather than as a separate "java" app.
const launcherHost = "alpine-client-launcher"

// execLauncherHost replaces Pinnacle with the bundle's JVM host. It returns only if the exec did not happen.
func (p *Pinnacle) execLauncherHost(ctx context.Context, args []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}

	host := filepath.Join(filepath.Dir(self), launcherHost)
	if !fileExists(host) {
		return &os.PathError{Op: "stat", Path: host, Err: os.ErrNotExist}
	}

	libjli := p.alpinePath("jre", "17", "extracted", "lib", "libjli.dylib")
	if !fileExists(libjli) {
		return &os.PathError{Op: "stat", Path: libjli, Err: os.ErrNotExist}
	}

	if err = os.Chdir(p.alpinePath()); err != nil {
		return err
	}

	argv := append([]string{host, libjli}, args...)
	p.Breadcrumb(ctx, "handing off to launcher host: "+host)
	ui.Close()
	sentry.Flush(2 * time.Second)

	return syscall.Exec(host, argv, os.Environ())
}
