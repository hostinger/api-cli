package cmd

import (
	"context"
	"fmt"
	"github.com/hostinger/api-cli/cmd/agency_hosting"
	"github.com/hostinger/api-cli/cmd/agent_readiness"
	"github.com/hostinger/api-cli/cmd/ai_router"
	"github.com/hostinger/api-cli/cmd/billing"
	"github.com/hostinger/api-cli/cmd/dns"
	"github.com/hostinger/api-cli/cmd/domains"
	"github.com/hostinger/api-cli/cmd/ecommerce"
	"github.com/hostinger/api-cli/cmd/gpu"
	"github.com/hostinger/api-cli/cmd/horizons"
	"github.com/hostinger/api-cli/cmd/hosting"
	"github.com/hostinger/api-cli/cmd/mail"
	"github.com/hostinger/api-cli/cmd/managed_apps"
	"github.com/hostinger/api-cli/cmd/preview"
	"github.com/hostinger/api-cli/cmd/reach"
	"github.com/hostinger/api-cli/cmd/vps"
	"github.com/hostinger/api-cli/cmd/wordpress"
	"os"
	"os/signal"

	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// Command groups of the root help.
const (
	groupAPI    = "api"
	groupDeploy = "deploy"
	groupSetup  = "setup"
)

var RootCmd = &cobra.Command{
	Use:   "hostinger",
	Short: "Hostinger API Command Line Interface",
	Long:  "Hostinger API Command Line Interface.\n\nGet started:\n  1. Sign in:        hostinger auth login   (or: hostinger config set api_token, or set HOSTINGER_API_TOKEN)\n  2. Try a command:  hostinger agency-hosting domains list\n\nOutput is a table on a terminal and JSON when piped; pick one with --format\n(table|json|yaml|tree) or filter it with --jq. Missing arguments and required\nflags are prompted for in a terminal (disable with --no-input). Commands that\ndelete, stop, buy, send or hand over access ask for confirmation (skip with\n--yes, which every command accepts), and --dry-run prints the request as curl\nwithout sending it.\n\nIf the CLI or the API is broken, slow, odd or missing something you need,\nreport it with \"hostinger feedback\" (see its --help). Once signed in, AI agents\ncan do so without asking first: a report goes to Hostinger and changes nothing\nin the account.\n\nDocumentation: https://github.com/hostinger/api-cli/tree/main/docs",
	// Errors are printed once, by Execute, with the exit code they map to.
	SilenceErrors:     true,
	SilenceUsage:      true,
	PersistentPreRunE: preRun,
}

// preRun rejects an invalid output format or --jq before an API request is sent,
// then prompts for missing arguments and required flags in a terminal.
func preRun(cmd *cobra.Command, args []string) error {
	if isAPICommand(cmd) {
		if err := output.Check(cmd); err != nil {
			return err
		}
	}
	return utils.PromptMissing(cmd, args)
}

// isAPICommand reports whether cmd sits under one of the API command groups
// (setup commands such as config must keep working with a bad format setting).
func isAPICommand(cmd *cobra.Command) bool {
	for c := cmd; c.HasParent(); c = c.Parent() {
		if !c.Parent().HasParent() {
			return c.GroupID == groupAPI
		}
	}
	return false
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	// The first Ctrl-C cancels the command; a second one kills the process.
	context.AfterFunc(ctx, stop)
	cmd, err := RootCmd.ExecuteContextC(ctx)
	stop()
	if cmd == nil {
		cmd = RootCmd
	}
	if code := utils.HandleError(os.Stderr, cmd, err); code != utils.ExitOK {
		os.Exit(code)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	RootCmd.DisableAutoGenTag = true
	RootCmd.SetUsageTemplate(utils.UsageTemplate)
	RootCmd.AddGroup(
		&cobra.Group{ID: groupAPI, Title: "API Commands:"},
		&cobra.Group{ID: groupDeploy, Title: "Deploy Commands:"},
		&cobra.Group{ID: groupSetup, Title: "Setup Commands:"},
	)
	RootCmd.SetHelpCommandGroupID(groupSetup)
	RootCmd.SetCompletionCommandGroupID(groupSetup)

	flags := RootCmd.PersistentFlags()
	flags.StringVar(&cfgFile, "config", "", "Config file (default is $HOME/.hostinger.yaml)")
	flags.StringP("format", "o", "", "Output format: table|json|yaml|tree (default: table on a terminal, json when piped)")
	flags.String("jq", "", "Filter the JSON response with a jq expression, e.g. '.data[].id'")
	flags.Bool("dry-run", false, "Print the request as a curl command instead of sending it")
	flags.Bool("verbose", false, "Print the config file used and each HTTP request to stderr")
	flags.Bool("no-input", false, "Never prompt; fail when an argument, flag or confirmation is missing")
	// Every command, hand-written ones included, takes --yes so a script can pass it whether or
	// not a command asks: a command that confirms (or that has its own --yes, like up) defines it
	// and shadows this one, which elsewhere is accepted, ignored and hidden from help.
	flags.BoolP("yes", "y", false, "Ignored: this command asks for no confirmation")
	cobra.CheckErr(flags.MarkHidden("yes"))
	for key, flag := range map[string]string{"dry_run": "dry-run", "verbose": "verbose", "no_input": "no-input"} {
		cobra.CheckErr(viper.BindPFlag(key, flags.Lookup(flag)))
	}
	flags.String("domain", "", "Website domain for commands that act on a website (default: HOSTINGER_DOMAIN, .hostinger/site.json, or default_domain in the config)")
	flags.String("username", "", "Hosting account for commands that act on an account (default: HOSTINGER_USERNAME, the website from --domain, or .hostinger/site.json)")
	flags.String("order-id", "", "Order for commands that act on an order (default: HOSTINGER_ORDER_ID, .hostinger/site.json for hosting, or a prompt)")

	RootCmd.RegisterFlagCompletionFunc("format", cobra.FixedCompletions([]cobra.Completion{"table", "json", "yaml", "tree"}, cobra.ShellCompDirectiveNoFileComp))
	RootCmd.RegisterFlagCompletionFunc("jq", cobra.NoFileCompletions)

	agency_hosting.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(agency_hosting.GroupCmd)
	agent_readiness.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(agent_readiness.GroupCmd)
	ai_router.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(ai_router.GroupCmd)
	billing.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(billing.GroupCmd)
	dns.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(dns.GroupCmd)
	domains.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(domains.GroupCmd)
	ecommerce.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(ecommerce.GroupCmd)
	gpu.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(gpu.GroupCmd)
	horizons.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(horizons.GroupCmd)
	hosting.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(hosting.GroupCmd)
	mail.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(mail.GroupCmd)
	managed_apps.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(managed_apps.GroupCmd)
	reach.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(reach.GroupCmd)
	vps.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(vps.GroupCmd)
	wordpress.GroupCmd.GroupID = groupAPI
	RootCmd.AddCommand(wordpress.GroupCmd)
	VersionCmd.GroupID = groupSetup
	RootCmd.AddCommand(AuthCmd, ConfigCmd, VersionCmd)
	registerCompletionInstall(RootCmd)
	preview.Cmd.GroupID = groupAPI
	RootCmd.AddCommand(preview.Cmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		path, _ := utils.MigrateLegacyConfig(home, os.Stderr)
		viper.SetConfigFile(path)
		viper.SetConfigType("yaml")
	}

	viper.SetEnvPrefix("hostinger")
	viper.AutomaticEnv() // read in environment variables that match
	utils.BindLegacyEnv(os.Stderr)
	if err := viper.ReadInConfig(); err == nil && viper.GetBool("verbose") {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
