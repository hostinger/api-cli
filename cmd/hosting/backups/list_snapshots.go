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

var ListSnapshotsCmd = &cobra.Command{
	Use:     "list-snapshots [username]",
	Short:   "List backup snapshots",
	Long:    "Returns the snapshots of the hosting account's backups from the last 49 days, newest first.\nA backup is taken of the whole account at a point in time; each snapshot of it holds the\nfiles of the account or one database. Use it to tell which backups exist, of which type and\nfrom when.\n\nUse `types` to list only snapshots of some types, e.g. `types=files,databases`. The list\nholds no download links.\n\nTo restore from a snapshot, pass its `archive_id` and `snapshot_id` to `Restore files from\nbackup` or `Restore database from backup`.\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting backups list-snapshots u123456789",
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
		params := listSnapshotsParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingListBackupSnapshotsV1WithResponse(ctx, username, params)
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
	utils.RegisterScopedArgs(ListSnapshotsCmd, 1, utils.StringArg("username"))
	ListSnapshotsCmd.Flags().StringSliceP("types", "", nil, "Filter by snapshot type, e.g. files,databases. Accepts a comma-separated list. When omitted, snapshots of every type are listed. (one of: files, databases)")
	ListSnapshotsCmd.RegisterFlagCompletionFunc("types", cobra.FixedCompletions([]cobra.Completion{"files", "databases"}, cobra.ShellCompDirectiveNoFileComp))
}

func listSnapshotsParams(cmd *cobra.Command) *client.HostingListBackupSnapshotsV1Params {
	params := &client.HostingListBackupSnapshotsV1Params{}
	if cmd.Flags().Changed("types") {
		v, _ := cmd.Flags().GetStringSlice("types")
		params.Types = &v
	}
	return params
}
