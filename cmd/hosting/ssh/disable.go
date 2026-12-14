package ssh

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DisableCmd = &cobra.Command{
	Use:     "disable [username]",
	Short:   "Disable SSH access",
	Long:    "Turns off SSH access for the hosting account. SSH and SFTP logins to the account and\nrunning commands on it stop working until SSH is turned on again. Confirm with the user\nbefore calling it, because their own SSH and SFTP connections stop working too.\n\nCheck `Get SSH access status` first and skip the call when SSH is already off: a repeated\ncall succeeds and applies the setting again. Turning SSH off closes an open terminal in\nhPanel.\n\nReturns 422 on free trial plans and for demo accounts. Returns 404 when the hosting account\ndoes not exist or does not belong to the customer. Enabling and disabling share one limit\nof 10 calls per minute per API client (429 above that).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting ssh disable u123456789",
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
			r, err := api.Request().HostingDisableSSHAccessV1WithResponse(ctx, username)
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
	utils.RegisterScopedArgs(DisableCmd, 1, utils.StringArg("username"))
}
