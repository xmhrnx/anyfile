package ui

import (
	"context"

	"github.com/xmhrnx/anyfile/internal/selfupdate"
	"github.com/xmhrnx/giode/v2/ui/components/button"
)

type updates struct {
	u                *UI
	checking, failed bool
	status           string
	check            *button.Button
}

func (up *updates) run() {
	if up.checking {
		return
	}
	up.checking = true
	go func() {
		status, err := selfupdate.Updates.Check(context.Background())
		up.u.app.Post(func() { up.checking = false; up.status = status; up.failed = err != nil })
	}()
}
