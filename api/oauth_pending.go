package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// A sign-in in progress is kept on disk, so that `auth login --callback-url`
// can finish it when the browser cannot reach the loopback callback (it runs
// on another machine), even if the process that started it is gone.

const (
	// pendingTTL matches how long the auth server accepts an authorization code.
	pendingTTL = time.Hour

	pendingPrefix = "sign-in-"
)

// pendingPollInterval is how often a waiting login checks whether another
// process finished it. It is a var so tests can shorten it.
var pendingPollInterval = time.Second

// errFinishedElsewhere ends the wait for a sign-in another process completed.
var errFinishedElsewhere = errors.New("sign-in finished by another process")

// statePattern is the shape of randomState. The state comes from a pasted URL
// and names a file, so nothing else may reach the path.
var statePattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// pendingLogin is what the token exchange needs besides the authorization code.
type pendingLogin struct {
	ClientID    string `json:"client_id"`
	Verifier    string `json:"code_verifier"`
	RedirectURI string `json:"redirect_uri"`
}

func (s *OAuthService) pendingPath(state string) string {
	return filepath.Join(filepath.Dir(s.credPath), pendingPrefix+state+".json")
}

// savePending stores p under its state and removes sign-ins too old to finish.
func (s *OAuthService) savePending(state string, p pendingLogin) error {
	stale, _ := filepath.Glob(s.pendingPath("*"))
	for _, path := range stale {
		if pendingExpired(path) {
			_ = os.Remove(path)
		}
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return writePrivateFile(s.pendingPath(state), data)
}

func pendingExpired(path string) bool {
	info, err := os.Stat(path)
	return err == nil && time.Since(info.ModTime()) > pendingTTL
}

// CompleteLogin finishes a sign-in started on this machine by Login, given the
// full address the browser was redirected to.
func (s *OAuthService) CompleteLogin(ctx context.Context, callbackURL string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u, err := url.Parse(strings.TrimSpace(callbackURL))
	if err != nil {
		return "", errors.New("the callback URL is not a valid address")
	}
	q := u.Query()
	state := q.Get("state")
	if !statePattern.MatchString(state) || (q.Get("code") == "" && q.Get("error") == "") {
		return "", errors.New("the callback URL is incomplete: copy the full address from the browser, starting with http://127.0.0.1, and put it in quotes")
	}

	path := s.pendingPath(state)
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	var p pendingLogin
	if err != nil || pendingExpired(path) || json.Unmarshal(data, &p) != nil {
		return "", errors.New("no sign-in is waiting for this callback URL: it was already used, has expired, or was started on another machine")
	}
	if e := q.Get("error"); e != "" {
		return "", fmt.Errorf("authorization failed: %s", oauthErrorCode(e))
	}

	token, err := s.exchangeCode(ctx, p.ClientID, q.Get("code"), p.Verifier, p.RedirectURI)
	if err != nil {
		return "", err
	}
	// After the tokens are saved: a waiting login reads them once this is gone.
	return token, os.Remove(path)
}

// watchLogin runs while login waits for the callback. It reports a browser
// launcher that failed, and calls finished when another process completed the
// sign-in. It returns when ctx ends.
func (s *OAuthService) watchLogin(ctx context.Context, state string, launched <-chan error, launchFailed func(), finished func()) {
	ticker := time.NewTicker(pendingPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case err := <-launched:
			launched = nil // receive once; a nil channel never fires again
			if err != nil {
				launchFailed()
			}
		case <-ticker.C:
			if _, err := os.Stat(s.pendingPath(state)); errors.Is(err, os.ErrNotExist) {
				finished()
				return
			}
		}
	}
}
