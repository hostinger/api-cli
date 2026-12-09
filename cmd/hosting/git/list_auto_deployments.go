package git

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListAutoDeploymentsCmd = &cobra.Command{
	Use:     "list-auto-deployments [domain]",
	Short:   "List Git auto-deployments",
	Long:    "Lists the Git auto-deployments of the website, newest first. Saving the auto-deployment\nsettings with `is_enabled` true starts one, and so does every push to the configured branch.\nA deployment is listed once it starts, which can take a few minutes.\n\n`state` is `deploying`, then `completed` or `failed` with `error_message`;\n`Get Git auto-deployment logs` returns its log. Match a push by `details.commit.hash`. A\ndeployment started by saving the settings has no commit: match it by `created_at`.\n\nNode.js websites, including headless ones with build settings, and Website Builder websites\nget no auto-deployments. On Node.js a push starts a build instead: see `List NodeJS builds`.\n\nThe website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting git list-auto-deployments mydomain.tld",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "domain",
		Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
			r, err := api.CompletionRequest().HostingListWebsitesV1WithResponse(ctx, nil)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		},
	}),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		username, domain, args, err := site.Resolve(cmd, args, 0)
		if err != nil {
			return api.CommandError(err)
		}
		params := listAutoDeploymentsParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingListGitAutoDeploymentsV1WithResponse(ctx, username, domain, params)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		if all, _ := cmd.Flags().GetBool("all"); all {
			call = utils.AllPages(call, func(page int) { params.Page = &page })
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		return output.Format(cmd, respBody, status)
	},
}

func init() {
	utils.RegisterScopedArgs(ListAutoDeploymentsCmd, 2, utils.StringArg("username"), utils.StringArg("domain"))
	ListAutoDeploymentsCmd.Flags().IntP("page", "", 0, "Page number")
	ListAutoDeploymentsCmd.Flags().IntP("per-page", "", 25, "Number of items per page")
	ListAutoDeploymentsCmd.Flags().StringSliceP("states", "", nil, "Only deployments in these states. Accepts a comma-separated list. (one of: deploying, completed, failed)")
	ListAutoDeploymentsCmd.RegisterFlagCompletionFunc("page", cobra.NoFileCompletions)
	ListAutoDeploymentsCmd.RegisterFlagCompletionFunc("per-page", cobra.NoFileCompletions)
	ListAutoDeploymentsCmd.RegisterFlagCompletionFunc("states", cobra.FixedCompletions([]cobra.Completion{"deploying", "completed", "failed"}, cobra.ShellCompDirectiveNoFileComp))
	ListAutoDeploymentsCmd.Flags().Bool("all", false, "Fetch every page and print all items")
	ListAutoDeploymentsCmd.MarkFlagsMutuallyExclusive("all", "page")
}

func listAutoDeploymentsParams(cmd *cobra.Command) *client.HostingListGitAutoDeploymentsV1Params {
	params := &client.HostingListGitAutoDeploymentsV1Params{}
	if cmd.Flags().Changed("page") {
		v, _ := cmd.Flags().GetInt("page")
		params.Page = &v
	}
	if cmd.Flags().Changed("per-page") {
		v, _ := cmd.Flags().GetInt("per-page")
		params.PerPage = &v
	}
	if cmd.Flags().Changed("states") {
		v, _ := cmd.Flags().GetStringSlice("states")
		params.States = &v
	}
	return params
}
