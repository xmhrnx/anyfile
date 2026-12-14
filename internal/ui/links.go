package ui

import (
	"context"

	"github.com/xmhrnx/giode/v2/system/open"
)

// openURL opens a web page in the browser, off the UI goroutine.
func (u *UI) openURL(url string) {
	go func() {
		if err := open.URL(context.Background(), u.app, url); err != nil {
			u.app.Post(func() { u.toast("error", tr("Could not open {url}: {err}", "url", url, "err", err)) })
		}
	}()
}
