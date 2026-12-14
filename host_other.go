//go:build !darwin

package main

import (
	"context"
	"errors"
)

func (p *Pinnacle) execLauncherHost(_ context.Context, _ []string) error {
	return errors.ErrUnsupported
}
