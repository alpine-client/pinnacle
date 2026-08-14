package main

import (
	"context"
	"runtime"
	"time"

	"github.com/alpine-client/pinnacle/sentry"
	"github.com/alpine-client/pinnacle/ui"
)

var version string

func main() {
	p := &Pinnacle{
		os:      OperatingSystem(runtime.GOOS),
		arch:    Architecture(runtime.GOARCH),
		version: version,
	}

	if err := p.setup(); err != nil {
		panic(err)
	}
	defer sentry.Flush(2 * time.Second)

	p.Run()
}

func (p *Pinnacle) Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if p.isUpdateAvailable(ctx) {
		ui.NotifyNewUpdate(p.logger)
	}

	done := make(chan bool)
	defer close(done)

	type task struct {
		n stage
		j func(context.Context) error
		f func(context.Context, error) error
	}

	go func() {
		for _, t := range []task{
			{
				n: stageJava,
				j: p.checkJava,
				f: p.download,
			},
			{
				n: stageLauncher,
				j: p.checkLauncher,
				f: p.download,
			},
			{
				n: stageStart,
				j: p.startLauncher,
				f: p.error,
			},
		} {
			c := p.client.NewContext(ctx, string(t.n))
			err := t.f(c, t.j(c))
			if err != nil {
				p.cleanup(c, t.n, err)
				break
			}
		}

		ui.Close()
		done <- true
	}()

	<-done
	if p.logFile != nil {
		p.CaptureErr(ctx, p.logFile.Close())
	}
}
