package backups

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var CreateCmd = &cobra.Command{
	Use:     "create [username]",
	Short:   "Create account backup",
	Long:    "Requests a new backup of the whole hosting account: its files and databases. Use it to\ntake a fresh backup before changing a website, such as updating WordPress or its plugins.\n\nThe backup is created in the background: the response returns right away with the backup\nrequest in `status: pending`. Poll\nGET /api/hosting/v1/accounts/{username}/backups/requests every minute or so and find the\nrequest by its `id`: it becomes `completed` with the `archive_id` of the new backup, or\n`failed` with the reason in `error`. Requests are listed for a few hours only.\n\nOnly one backup of an account can be created at a time: while one is pending the endpoint\nreturns 409 with its `backup_request_id`; follow that request instead of retrying.\n\nA backup cannot be requested within 24 hours of the previous manual backup, or within\n1 hour of an automatic one: the endpoint then returns 429 with a `Retry-After` header\ngiving the seconds to wait. Do not retry before then.\n\nReturns 422 when the hosting plan does not include manual backups: they come with Business\nand higher plans, not with Starter, Premium or free trial plans.\nProvide the hosting account username in the path; it can be obtained from\nGET /api/hosting/v1/websites (the `username` field).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting backups create u123456789",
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
			r, err := api.Request().HostingCreateAccountBackupV1WithResponse(ctx, username)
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
	utils.RegisterScopedArgs(CreateCmd, 1, utils.StringArg("username"))
}
