package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// pendingAuthServer registers clients and redeems the code "good" when the
// request carries what the sign-in stored.
func pendingAuthServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch {
		case r.URL.Path == registerPath:
			writeJSON(w, 200, map[string]any{"client_id": "c1"})
		case r.URL.Path == tokenPath && r.Form.Get("code") == "good" && r.Form.Get("client_id") == "c1" &&
			r.Form.Get("code_verifier") != "" && strings.HasPrefix(r.Form.Get("redirect_uri"), "http://127.0.0.1:"):
			writeJSON(w, 200, tokenResponse{AccessToken: "at", RefreshToken: "rt", ExpiresIn: 3600})
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// stubBrowser replaces the launcher and returns the authorize URLs it is given.
func stubBrowser(t *testing.T, result error) <-chan *url.URL {
	t.Helper()
	opened := make(chan *url.URL, 1)
	orig, interval := openBrowser, pendingPollInterval
	pendingPollInterval = 5 * time.Millisecond
	openBrowser = func(raw string) error {
		u, err := url.Parse(raw)
		if err != nil {
			t.Errorf("authorize URL: %v", err)
		}
		opened <- u
		return result
	}
	t.Cleanup(func() { openBrowser, pendingPollInterval = orig, interval })
	return opened
}

func callbackFor(authorize *url.URL, params string) string {
	q := authorize.Query()
	return q.Get("redirect_uri") + "?state=" + q.Get("state") + "&" + params
}

func pendingFiles(t *testing.T, s *OAuthService) []string {
	t.Helper()
	files, err := filepath.Glob(s.pendingPath("*"))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// A cloud agent's launcher fails and its browser cannot reach the callback:
// a second process finishes the sign-in and the waiting one returns too.
func TestCompleteLogin_EndsAWaitingLogin(t *testing.T) {
	srv := pendingAuthServer(t)
	opened := stubBrowser(t, errors.New("exit status 3"))
	waiting := newTestService(t, srv.URL)
	second := &OAuthService{issuer: srv.URL, credPath: waiting.credPath, httpClient: &http.Client{}}

	type result struct {
		token string
		err   error
	}
	done := make(chan result, 1)
	go func() {
		token, err := waiting.Login(context.Background())
		done <- result{token, err}
	}()

	token, err := second.CompleteLogin(context.Background(), callbackFor(<-opened, "code=good"))
	if err != nil || token != "at" {
		t.Fatalf("CompleteLogin = %q, %v", token, err)
	}
	select {
	case res := <-done:
		if res.err != nil || res.token != "at" {
			t.Errorf("waiting Login = %q, %v", res.token, res.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the waiting login did not end")
	}
	if files := pendingFiles(t, waiting); len(files) != 0 {
		t.Errorf("pending sign-ins left behind: %v", files)
	}
}

// Agents often kill a command that waits; the sign-in must survive that.
func TestCompleteLogin_AfterTheLoginProcessEnded(t *testing.T) {
	srv := pendingAuthServer(t)
	opened := stubBrowser(t, nil)
	s := newTestService(t, srv.URL)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := s.Login(ctx); !errors.Is(err, ErrLoginTimeout) {
		t.Fatalf("Login error = %v, want ErrLoginTimeout", err)
	}
	callback := callbackFor(<-opened, "code=good")

	// A failed exchange keeps the sign-in, so the right address still works.
	if _, err := s.CompleteLogin(context.Background(), strings.Replace(callback, "code=good", "code=bad", 1)); err == nil {
		t.Fatal("a rejected code signed in")
	}
	if token, err := s.CompleteLogin(context.Background(), callback); err != nil || token != "at" {
		t.Fatalf("CompleteLogin = %q, %v", token, err)
	}
	creds, _ := s.loadCredentials()
	if creds.AccessToken != "at" || creds.RefreshToken != "rt" || creds.ClientID != "c1" {
		t.Errorf("stored credentials = %+v", creds)
	}
	if _, err := s.CompleteLogin(context.Background(), callback); err == nil {
		t.Error("the same callback URL worked twice")
	}
}

func TestLogin_RemovesPendingAfterANormalCallback(t *testing.T) {
	srv := pendingAuthServer(t)
	opened := stubBrowser(t, nil)
	s := newTestService(t, srv.URL)
	go func() {
		if resp, err := http.Get(callbackFor(<-opened, "code=good")); err == nil {
			resp.Body.Close()
		}
	}()
	if token, err := s.Login(context.Background()); err != nil || token != "at" {
		t.Fatalf("Login = %q, %v", token, err)
	}
	if files := pendingFiles(t, s); len(files) != 0 {
		t.Errorf("pending sign-ins left behind: %v", files)
	}
}

func TestCompleteLogin_Rejects(t *testing.T) {
	const state = "0123456789abcdef0123456789abcdef"
	s := newTestService(t, "http://127.0.0.1:1") // nothing here may reach the server
	if err := s.savePending(state, pendingLogin{ClientID: "c1", Verifier: "v", RedirectURI: "http://127.0.0.1:2"}); err != nil {
		t.Fatal(err)
	}
	const base = "http://127.0.0.1:2/oauth/callback?"
	for name, tc := range map[string]struct{ url, want string }{
		"empty":           {"", "incomplete"},
		"cut at the &":    {base + "code=x", "incomplete"},
		"no code":         {base + "state=" + state, "incomplete"},
		"path in state":   {base + "code=x&state=../credentials", "incomplete"},
		"unknown state":   {base + "code=x&state=" + strings.Repeat("f", 32), "no sign-in is waiting"},
		"denied":          {base + "error=access_denied&state=" + state, "authorization failed: access_denied"},
		"untrusted error": {base + "error=evil&state=" + state, "authorization failed: unknown_error"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := s.CompleteLogin(context.Background(), tc.url)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestPendingLogin_ExpiresAndIsPruned(t *testing.T) {
	const old, fresh = "0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210"
	s := newTestService(t, "http://127.0.0.1:1")
	p := pendingLogin{ClientID: "c1", Verifier: "v", RedirectURI: "http://127.0.0.1:2"}
	if err := s.savePending(old, p); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-pendingTTL - time.Minute)
	if err := os.Chtimes(s.pendingPath(old), past, past); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CompleteLogin(context.Background(), "http://127.0.0.1:2/oauth/callback?code=x&state="+old); err == nil ||
		!strings.Contains(err.Error(), "no sign-in is waiting") {
		t.Errorf("expired sign-in: error = %v", err)
	}
	if err := s.savePending(fresh, p); err != nil {
		t.Fatal(err)
	}
	if files := pendingFiles(t, s); len(files) != 1 || files[0] != s.pendingPath(fresh) {
		t.Errorf("pending files = %v, want only the fresh one", files)
	}
}
