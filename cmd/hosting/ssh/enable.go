package ssh

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var EnableCmd = &cobra.Command{
	Use:     "enable [username]",
	Short:   "Enable SSH access",
	Long:    "Turns on SSH access for the hosting account. It allows SSH and SFTP logins to the account\nfrom the internet and running commands on it, and it stays on until it is turned off with\n`Disable SSH access` or in hPanel. Confirm with the user before calling it.\n\nCheck `Get SSH access status` first and skip the call when SSH is already on: a repeated\ncall succeeds and applies the setting again. Turning SSH on closes an open terminal in\nhPanel.\n\nReturns 422 when the hosting plan has no SSH access, on free trial plans, when the account\nis disabled and for demo accounts. Returns 404 when the hosting account does not exist or\ndoes not belong to the customer. Enabling and disabling share one limit of 10 calls per\nminute per API client (429 above that).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting ssh enable u123456789",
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
			r, err := api.Request().HostingEnableSSHAccessV1WithResponse(ctx, username)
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
	utils.RegisterScopedArgs(EnableCmd, 1, utils.StringArg("username"))
}
