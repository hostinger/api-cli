package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/viper"
)

// RawClient calls API paths directly, configured like the typed client, so
// hand-written commands don't depend on generated method names.
type RawClient struct {
	server  string
	doer    client.HttpRequestDoer
	editors []client.RequestEditorFn
	noLogin bool
}

// Raw ignores --dry-run: hand-written commands look up the website, account or
// order with it before the request --dry-run prints, so those lookups are sent.
// Under --dry-run they use a token or a stored sign-in but never start a login,
// so a dry run without credentials fails at once instead of waiting on a browser.
func Raw() *RawClient {
	return newRaw(!viper.GetBool("dry_run"), false)
}

// RawCommand is Raw for the request a command exists to make: --dry-run prints
// it instead of sending it, and needs no credentials. It uses a token or a
// stored sign-in, refreshed as usual, but never opens the browser to sign in.
func RawCommand() *RawClient {
	r := newRaw(true, viper.GetBool("dry_run"))
	r.noLogin = true
	return r
}

type noLoginKey struct{}

// loginForbidden reports whether ctx belongs to a request that must fail
// rather than open the browser.
func loginForbidden(ctx context.Context) bool { return ctx.Value(noLoginKey{}) != nil }

func newRaw(interactive, dryRun bool) *RawClient {
	apiURL, opts := clientOptions(interactive, dryRun)
	c, err := client.NewClient(apiURL, opts...)
	if err != nil {
		log.Fatal(err)
	}
	return &RawClient{server: strings.TrimRight(c.Server, "/"), doer: c.Client, editors: c.RequestEditors}
}

// NewRawClient has no authentication (tests).
func NewRawClient(server string, doer client.HttpRequestDoer) *RawClient {
	if doer == nil {
		doer = http.DefaultClient
	}
	return &RawClient{server: strings.TrimRight(server, "/"), doer: doer}
}

// CommandError gives an API error from a raw call the exit code and hints the
// generated commands give theirs; other errors pass through.
func CommandError(err error) error {
	var raw *Error
	if errors.As(err, &raw) {
		return utils.NewAPIError(raw.Status, raw.Body)
	}
	return err
}

type Error struct {
	Method string
	Path   string
	Status int
	Body   []byte
}

func (e *Error) Error() string {
	msg := strings.TrimSpace(string(e.Body))
	var parsed struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(e.Body, &parsed) == nil && parsed.Message != "" {
		msg = parsed.Message
	}
	return fmt.Sprintf("%s (HTTP %d from %s %s)", msg, e.Status, e.Method, e.Path)
}

// CheckCredentials obtains the token a request would use, refreshing a stored
// sign-in when needed, so a command can fail before it asks for input.
func (r *RawClient) CheckCredentials(ctx context.Context) error {
	req, err := r.newRequest(ctx, http.MethodGet, r.server, nil)
	if err != nil {
		return err
	}
	return r.edit(req)
}

func (r *RawClient) newRequest(ctx context.Context, method, url string, body io.Reader) (*http.Request, error) {
	if r.noLogin {
		ctx = context.WithValue(ctx, noLoginKey{}, true)
	}
	return http.NewRequestWithContext(ctx, method, url, body)
}

func (r *RawClient) edit(req *http.Request) error {
	for _, edit := range r.editors {
		if err := edit(req.Context(), req); err != nil {
			return err
		}
	}
	return nil
}

// JSON decodes a 2xx response into out (may be nil); other statuses are *Error.
func (r *RawClient) JSON(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	var reader io.Reader
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	u := r.server + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := r.newRequest(ctx, method, u, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
		req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(raw)), nil }
	}
	req.Header.Set("Accept", "application/json")
	if err := r.edit(req); err != nil {
		return err
	}
	resp, err := r.doer.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &Error{Method: method, Path: path, Status: resp.StatusCode, Body: data}
	}
	if out == nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%s %s: decoding response: %w", method, path, err)
	}
	return nil
}
