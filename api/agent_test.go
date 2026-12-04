package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/hostinger/api-cli/utils"
)

// clearAgentEnv unsets every variable Agent reads, so the runner's own
// environment (CI, an agent shell) does not leak into a test.
func clearAgentEnv(t *testing.T, terminal bool) {
	t.Helper()
	for _, env := range []string{
		utils.EnvPrefix + "AGENT", "AI_AGENT", "CI", "GITHUB_ACTIONS",
		"CLAUDECODE", "CURSOR_AGENT", "GEMINI_CLI", "CODEX_THREAD_ID", "CODEX_SANDBOX", "CODEX_SANDBOX_NETWORK_DISABLED",
	} {
		t.Setenv(env, "")
	}
	old := stdinIsTerminal
	stdinIsTerminal = func() bool { return terminal }
	t.Cleanup(func() { stdinIsTerminal = old })
}

func TestAgent(t *testing.T) {
	cases := []struct {
		name     string
		env      map[string]string
		terminal bool
		want     string
	}{
		{"human at a terminal", nil, true, "human"},
		{"script without a terminal", nil, false, "script"},
		{"ci", map[string]string{"CI": "true"}, false, "ci"},
		{"github actions", map[string]string{"GITHUB_ACTIONS": "true"}, false, "ci"},
		{"claude code", map[string]string{"CLAUDECODE": "1"}, true, "claude-code"},
		{"cursor", map[string]string{"CURSOR_AGENT": "1"}, false, "cursor"},
		{"gemini cli", map[string]string{"GEMINI_CLI": "1"}, false, "gemini-cli"},
		{"codex", map[string]string{"CODEX_SANDBOX": "seatbelt"}, false, "codex"},
		{"codex thread", map[string]string{"CODEX_THREAD_ID": "019a-thread"}, false, "codex"},
		{"codex without network", map[string]string{"CODEX_SANDBOX_NETWORK_DISABLED": "1"}, false, "codex"},
		{"agent wins over ci", map[string]string{"CLAUDECODE": "1", "CI": "true"}, false, "claude-code"},
		{"ai_agent value", map[string]string{"AI_AGENT": "Amp"}, false, "amp"},
		{"override wins", map[string]string{utils.EnvPrefix + "AGENT": "n8n", "CLAUDECODE": "1"}, false, "n8n"},
		{"blank override ignored", map[string]string{utils.EnvPrefix + "AGENT": " ) ", "CI": "1"}, false, "ci"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearAgentEnv(t, tc.terminal)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if got := Agent(); got != tc.want {
				t.Errorf("Agent() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSanitizeAgent(t *testing.T) {
	cases := map[string]string{
		"Claude Code":                         "claude-code",
		"my_bot.v2":                           "my_bot.v2",
		"x); DROP":                            "x---drop",
		"(evil)":                              "evil",
		"café":                                "caf",
		"café bot":                            "caf--bot",
		"":                                    "",
		strings.Repeat("a", maxAgentLength+5): strings.Repeat("a", maxAgentLength),
	}
	for in, want := range cases {
		if got := sanitizeAgent(in); got != want {
			t.Errorf("sanitizeAgent(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAddUserAgentAppendsAgent(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://api.example.com/v1/items", nil)
	if err := addUserAgent(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	got := req.Header.Get("User-Agent")
	if !strings.HasPrefix(got, UserAgent()+" (agent=") || !strings.HasSuffix(got, ")") {
		t.Errorf("User-Agent = %q, want %q followed by the agent", got, UserAgent())
	}
	if RequestUserAgent() != got {
		t.Errorf("RequestUserAgent() = %q, want the header %q", RequestUserAgent(), got)
	}
	if strings.Contains(UserAgent(), "agent=") {
		t.Errorf("UserAgent() = %q, want it without the agent", UserAgent())
	}
}
