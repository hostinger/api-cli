package backups

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListRestoresCmd = &cobra.Command{
	Use:     "list-restores [username]",
	Short:   "List account backup restores",
	Long:    "Returns the 10 most recent backup restores of the hosting account, newest first, in any\nstatus. Use it to check whether a restore is still `processing`, has `completed`, or has\n`failed`; a failed restore gives the reason in `error` and `error_code` when one was\nrecorded. A restore of the account is running when any listed restore is `processing`.\n\nEach restore says what it restored: `domain` for a website, `paths` for files and\n`database_name` for a database. Website and WordPress restores list their files and\ndatabase steps under `children`, each with its own status.\n\nUse `types` to list only restores of some types, e.g. `types=files,databases`.\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting backups list-restores u123456789",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "username",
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
		username, args, err := site.ResolveUsername(cmd, args, 0)
		if err != nil {
			return api.CommandError(err)
		}
		params := listRestoresParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingListAccountBackupRestoresV1WithResponse(ctx, username, params)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		return output.Format(cmd, respBody, status)
	},
}

func init() {
	utils.RegisterScopedArgs(ListRestoresCmd, 1, utils.StringArg("username"))
	ListRestoresCmd.Flags().StringSliceP("types", "", nil, "Filter by restore type, e.g. files,databases. Accepts a comma-separated list. When omitted, restores of every type are listed. (one of: files, databases, websites, wordpress)")
	ListRestoresCmd.RegisterFlagCompletionFunc("types", cobra.FixedCompletions([]cobra.Completion{"files", "databases", "websites", "wordpress"}, cobra.ShellCompDirectiveNoFileComp))
}

func listRestoresParams(cmd *cobra.Command) *client.HostingListAccountBackupRestoresV1Params {
	params := &client.HostingListAccountBackupRestoresV1Params{}
	if cmd.Flags().Changed("types") {
		v, _ := cmd.Flags().GetStringSlice("types")
		params.Types = &v
	}
	return params
}
