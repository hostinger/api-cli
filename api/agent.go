package api

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/hostinger/api-cli/brand"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/viper"
	"golang.org/x/term"
)

// MaxTokenLength bounds the agent and install source names sent in the
// User-Agent.
const MaxTokenLength = 32

// isTokenRune reports whether r may appear in an agent or install source name:
// a lowercase letter, a digit, '.', '_' or '-'.
func isTokenRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-'
}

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
		if b.Len() == MaxTokenLength {
			break
		}
		if isTokenRune(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// InstallSource is where the CLI was installed from: the install_source
// setting, which an install script run with <EnvPrefix>INSTALL_SOURCE stores
// through `config set`, e.g. "mcp" for the install command an MCP server
// gives. It is "" when unset or not a valid source.
func InstallSource() string {
	source := viper.GetString("install_source")
	if !ValidInstallSource(source) {
		return ""
	}
	return source
}

// ValidInstallSource reports whether source is 1 to MaxTokenLength lowercase
// letters, digits, '.', '_' and '-'.
func ValidInstallSource(source string) bool {
	return source != "" && len(source) <= MaxTokenLength &&
		!strings.ContainsFunc(source, func(r rune) bool { return !isTokenRune(r) })
}

// requestUserAgent is the User-Agent header of API requests: UserAgent plus the
// agent and, when known, the install source, e.g.
// "hostinger-cli/7.0.0 (agent=claude-code) (source=mcp)". The API reads the
// product name up to the first "/", so the comments do not change it, and the
// source is a comment of its own so that "(agent=…)" keeps its shape.
// UserAgent itself stays bare because preview reports it to the tunnel edge as
// the CLI version.
var requestUserAgent = sync.OnceValue(func() string {
	return formatRequestUserAgent(UserAgent(), Agent(), InstallSource())
})

func formatRequestUserAgent(product, agent, source string) string {
	ua := fmt.Sprintf("%s (agent=%s)", product, agent)
	if source != "" {
		ua += fmt.Sprintf(" (source=%s)", source)
	}
	return ua
}

// RequestUserAgent is the User-Agent header for requests to the API made
// outside the generated client, such as preview's owner ticket.
func RequestUserAgent() string {
	return requestUserAgent()
}
