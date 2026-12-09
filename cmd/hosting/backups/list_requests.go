package backups

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListRequestsCmd = &cobra.Command{
	Use:     "list-requests [username]",
	Short:   "List account backup requests",
	Long:    "Returns the recent backup requests of the hosting account, newest first. Use it to follow a\nbackup requested with POST /api/hosting/v1/accounts/{username}/backups: find the request by\nits `id`. It stays `pending` while the backup is created, then becomes `completed` with the\n`archive_id` of the new backup, or `failed` with the reason in `error`.\n\nBackups requested through this API have the type `create`. The list can also contain\n`download_prepare` requests, which follow a backup being prepared for download in hPanel.\n\nRequests are listed for a few hours only; a request that no longer appears is not running.\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting backups list-requests u123456789",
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
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingListAccountBackupRequestsV1WithResponse(ctx, username)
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
	utils.RegisterScopedArgs(ListRequestsCmd, 1, utils.StringArg("username"))
}
