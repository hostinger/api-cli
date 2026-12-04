package api

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/hostinger/api-cli/brand"
	"github.com/hostinger/api-cli/utils"
	"golang.org/x/term"
)

const maxAgentLength = 32

var stdinIsTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// Agent names what runs the CLI, for analytics on API requests: the
// <EnvPrefix>AGENT override, a known AI coding agent, the AI_AGENT value, "ci",
// "human" at a terminal, or "script". It is never empty, so a request without
// it comes from an older CLI.
func Agent() string {
	if name := sanitizeAgent(os.Getenv(utils.EnvPrefix + "AGENT")); name != "" {
		return name
	}
	if name := brand.KnownAgent(); name != "" {
		return name
	}
	if name := sanitizeAgent(os.Getenv("AI_AGENT")); name != "" {
		return name
	}
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		return "ci"
	}
	if stdinIsTerminal() {
		return "human"
	}
	return "script"
}

// sanitizeAgent lowercases a user-supplied name and keeps it to a short
// header-safe token: letters, digits, '.', '_' and '-', anything else as '-'.
func sanitizeAgent(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range name {
		if b.Len() == maxAgentLength {
			break
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// requestUserAgent is the User-Agent header of API requests: UserAgent plus the
// agent, e.g. "hostinger-cli/7.0.0 (agent=claude-code)". The API reads the
// product name up to the first "/", so the suffix does not change it.
// UserAgent itself stays bare because preview reports it to the tunnel edge as
// the CLI version.
var requestUserAgent = sync.OnceValue(func() string {
	return fmt.Sprintf("%s (agent=%s)", UserAgent(), Agent())
})

// RequestUserAgent is the User-Agent header for requests to the API made
// outside the generated client, such as preview's owner ticket.
func RequestUserAgent() string {
	return requestUserAgent()
}
