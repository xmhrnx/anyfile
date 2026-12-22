package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/xmhrnx/giode/autoupdate"
	"net/http"
	"time"

	"github.com/xmhrnx/anyfile/internal/platform"
	"github.com/xmhrnx/giode/v2/system/update"
	"github.com/xmhrnx/giode/v2/ui/components/button"
)

const (
	// releasesURL is the page with the latest downloads.
	releasesURL = "https://github.com/xmhrnx/anyfile/releases/latest"
	latestAPI   = "https://api.github.com/repos/xmhrnx/anyfile/releases/latest"
)

type updateState int

const (
	updIdle updateState = iota
	updChecking
	updLatest
	updAvailable
	updFailed
)

// updates checks GitHub for a newer release. Copies from the Mac App
// Store or Microsoft Store use the metadata-only background check.
type updates struct {
	u      *UI
	state  updateState
	latest string // the newest release's tag
	err    string

	check, get *button.Button
}

// enabled reports whether this copy updates itself from GitHub rather
// than through a store.
func (up *updates) enabled() bool {
	return !autoupdate.Managed() && !platform.Sandboxed() && !platform.Packaged()
}

// run asks GitHub for the latest release. A check the user didn't ask
// for stays quiet unless it finds one.
func (up *updates) run(manual bool) {
	if up.state == updChecking {
		return
	}
	up.state, up.err = updChecking, ""
	go func() {
		tag, err := latestRelease()
		up.u.app.Post(func() {
			switch {
			case err != nil:
				up.state, up.err = updFailed, err.Error()
			case update.Newer(tag, up.u.version):
				up.state, up.latest = updAvailable, tag
				if !manual {
					up.u.toast("ok", tr("AnyFile {version} is available. Download it from Settings.", "version", tag))
				}
			default:
				up.state, up.latest = updLatest, tag
			}
		})
	}()
}

// latestRelease returns the tag of the newest GitHub release.
func latestRelease() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestAPI, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "AnyFile")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var rel struct {
		Tag string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", err
	}
	if rel.Tag == "" {
		return "", errors.New("GitHub listed no release")
	}
	return rel.Tag, nil
}
