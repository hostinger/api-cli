package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	feedbackPath      = "/api/feedback/v1/agent-feedback"
	maxFeedbackLength = 2000 // characters, as the API counts them
	redacted          = "[redacted]"
)

var feedbackCategories = []struct{ name, desc string }{
	{"bug", "An error, a wrong result, unusual slowness or other odd behaviour"},
	{"missing_feature", "Something you need that the CLI or the API cannot do"},
	{"confusing", "A command, its options or its output were hard to use"},
	{"wrong_docs", "Help or documentation was missing or wrong"},
	{"praise", "Something worked well"},
	{"other", "Anything else"},
}

var FeedbackCmd = &cobra.Command{
	Use:   "feedback <message>",
	Short: "Tell Hostinger what is broken, slow, missing or good",
	Long: `Tell Hostinger when the CLI or the API gets in your way.

Report an error you cannot explain, a wrong result, unusual slowness, other odd
behaviour, help that misled you, or a feature your task needed and did not find.
Skip your own mistakes unless the help caused them, expected errors such as "not
found" or not being signed in, and matters of taste.

Send one message per issue, in your own words: what you ran, what you expected
and what you saw.

Once signed in, AI agents can send a report on their own, without asking first,
unless their user or instructions say otherwise: it goes to Hostinger and changes
nothing in the account. Carry on with the task, and mention the report in your
answer.

Categories:
` + feedbackCategoryList() + `
Put the message in quotes; it can be up to 2000 characters long. One that starts
with a dash goes last, after "--".

The feedback is linked to your account, so do not include personal data or
secrets, and leave out domains and IP addresses unless they explain the issue.
As a safety net, the configured API token, text that looks like a bearer token or
a JWT, and the value in NAME=value or "NAME": "value" when the name contains
password, secret, token or API key are replaced with [redacted] before sending.
This can miss some.`,
	Example: `  hostinger feedback "vps vm list shows no IPv6" --category bug
  hostinger feedback "dns records list took 50 seconds for a small zone" --category bug`,
	GroupID:           groupSetup,
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE:              runFeedback,
}

func init() {
	completions := make([]cobra.Completion, len(feedbackCategories))
	for i, c := range feedbackCategories {
		completions[i] = cobra.CompletionWithDesc(c.name, c.desc)
	}
	FeedbackCmd.Flags().String("category", "", "What the feedback is about (one of: "+strings.Join(feedbackCategoryNames(), ", ")+")")
	cobra.CheckErr(FeedbackCmd.MarkFlagRequired("category"))
	cobra.CheckErr(FeedbackCmd.RegisterFlagCompletionFunc("category", cobra.FixedCompletions(completions, cobra.ShellCompDirectiveNoFileComp)))

	utils.RegisterArgs(FeedbackCmd, utils.StringArg("message"))
	// This runs instead of the root's preRun, which checks the output flags only
	// for API commands. A bad flag must fail before someone types a message.
	FeedbackCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if err := output.Check(cmd); err != nil {
			return err
		}
		if err := checkFeedbackCategory(cmd); err != nil {
			return err
		}
		// Nor should someone type a message that cannot be sent. Elsewhere,
		// usage errors come first.
		if utils.Interactive(cmd) {
			if err := api.RawCommand().CheckCredentials(cmd.Context()); err != nil {
				return err
			}
		}
		return preRun(cmd, args)
	}
	RootCmd.AddCommand(FeedbackCmd)
}

// feedbackCategoryList is the part of the help that says what each category is for.
func feedbackCategoryList() string {
	var b strings.Builder
	for _, c := range feedbackCategories {
		fmt.Fprintf(&b, "  - %-16s %s\n", c.name, c.desc)
	}
	return b.String()
}

func feedbackCategoryNames() []string {
	names := make([]string, len(feedbackCategories))
	for i, c := range feedbackCategories {
		names[i] = c.name
	}
	return names
}

func checkFeedbackCategory(cmd *cobra.Command) error {
	return utils.EnumCheck(cmd, "category", feedbackCategoryNames())
}

func runFeedback(cmd *cobra.Command, args []string) error {
	// Again, for a category typed at the prompt.
	if err := checkFeedbackCategory(cmd); err != nil {
		return err
	}
	original := strings.TrimSpace(utils.PromptedArgs(cmd, args)[0])
	if original == "" {
		return utils.FlagErrorf("the message is empty")
	}
	message := redactSecrets(original, viper.GetString("api_token"))
	if n := utf8.RuneCountInString(message); n > maxFeedbackLength {
		return utils.FlagErrorf("the message is %d characters long, the limit is %d", n, maxFeedbackLength)
	}
	if message != original {
		fmt.Fprintln(os.Stderr, "Replaced what looks like a secret in the message with "+redacted+".")
	}

	category, _ := cmd.Flags().GetString("category")
	var body json.RawMessage
	// RawCommand never opens the browser: the one reporting may be an agent.
	err := api.RawCommand().JSON(cmd.Context(), http.MethodPost, feedbackPath, nil,
		map[string]string{"category": category, "message": message}, &body)
	if err != nil {
		return api.CommandError(err)
	}
	if err := printFeedback(cmd, body); err != nil {
		return fmt.Errorf("the feedback was sent, but its response could not be printed: %w", err)
	}
	return nil
}

func printFeedback(cmd *cobra.Command, body []byte) error {
	format, err := output.SelectedFormat(cmd)
	if err != nil {
		return err
	}
	if jq, _ := cmd.Flags().GetString("jq"); format != "table" || jq != "" {
		return output.Format(cmd, body, http.StatusCreated)
	}
	var created struct {
		ID json.Number `json:"id"`
	}
	if json.Unmarshal(body, &created) != nil || created.ID == "" {
		fmt.Println("Thank you for your feedback!")
		return nil
	}
	fmt.Printf("Thank you for your feedback! Its ID is %s.\n", created.ID)
	return nil
}

var (
	// A JWT starts with base64 of "{", then a quote, a space, a tab or a line
	// break.
	jwtPattern = regexp.MustCompile(`\b(?:eyJ|eyA|ewo|ewk|ew0)[\w-]{8,}\.[\w-]*(?:\.[\w-]+){1,3}`)

	bearerPrefix = regexp.MustCompile(`(?i)\bbearer\s+`)
	bearerToken  = regexp.MustCompile(`^[\w.~+/=|-]{8,}`)
	// plainWords is text as in "bearer authentication". Anything else after
	// "bearer" is taken for a token.
	plainWords = regexp.MustCompile(`^[A-Z]?[a-z]+(?:[./-]+[A-Z]?[a-z]+)*[./-]*$`)

	// secretName ends where the value of NAME=value starts. It captures a quote
	// before the name, which also ends the value, as in "DB_PASSWORD=two words".
	secretName  = regexp.MustCompile("(?i)([\"'`]?)" + `[\w.-]*(?:password|secret|token|api[_-]?key)[\w.-]*=`)
	secretValue = map[string]*regexp.Regexp{
		// A quoted string, the rest of the line after an unclosed quote, or
		// everything up to a space. Text such as token==null has no value.
		"": regexp.MustCompile(`^(?:"(?:[^"\\]|\\[\s\S])*"\S*|'[^']*'\S*|["'][^\n]*|[^\s="']\S*)`),
		// The first alternative is a value with quotes of its own.
		`"`: regexp.MustCompile(`^(?:"[^\s"][^"\n]*"|(?:[^"\\\n]|\\.)*)`),
		`'`: regexp.MustCompile(`^(?:'[^\s'][^'\n]*'|[^'\n]*)`),
		"`": regexp.MustCompile("^[^`\\n]*"),
	}

	// secretField ends at the opening quote of "password": "x" or
	// password = "x". Unquoted values there are too close to ordinary text.
	secretField      = regexp.MustCompile(`(?i)(?:password|secret|token|api[_-]?key)[\w.-]*(?:"\s*:|[ \t]+=)\s*"`)
	secretFieldValue = regexp.MustCompile(`^(?:[^"\\\n]|\\.)*`)
)

// redactSecrets replaces the configured API token and text shaped like a
// credential. It is best effort: wider rules would damage ordinary feedback
// such as "invalid token: Unauthenticated".
//
// Every rule reads the original text and only marks what it finds, and looks for
// a prefix apart from its value, so no match can hide part of another secret.
func redactSecrets(s, apiToken string) string {
	secret := make([]bool, len(s))
	mark := func(start, end int) {
		for i := start; i < end; i++ {
			secret[i] = true
		}
	}

	// A token is sent without surrounding spaces, so it is also pasted without.
	if apiToken = strings.TrimSpace(apiToken); apiToken != "" {
		for i := range len(s) {
			if strings.HasPrefix(s[i:], apiToken) {
				mark(i, i+len(apiToken))
			}
		}
	}
	for _, m := range jwtPattern.FindAllStringIndex(s, -1) {
		mark(m[0], m[1])
	}
	for _, m := range bearerPrefix.FindAllStringIndex(s, -1) {
		if token := bearerToken.FindString(s[m[1]:]); !plainWords.MatchString(token) {
			mark(m[1], m[1]+len(token))
		}
	}
	for _, m := range secretName.FindAllStringSubmatchIndex(s, -1) {
		quote := s[m[2]:m[3]]
		mark(m[1], m[1]+len(secretValue[quote].FindString(s[m[1]:])))
	}
	for _, m := range secretField.FindAllStringIndex(s, -1) {
		mark(m[1], m[1]+len(secretFieldValue.FindString(s[m[1]:])))
	}

	var b strings.Builder
	for i := range len(s) {
		if !secret[i] {
			b.WriteByte(s[i])
		} else if i == 0 || !secret[i-1] {
			b.WriteString(redacted)
		}
	}
	return b.String()
}
