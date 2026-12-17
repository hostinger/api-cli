package ssh

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListKeysCmd = &cobra.Command{
	Use:     "list-keys [username]",
	Short:   "List SSH keys",
	Long:    "Lists the SSH public keys that can log in to the hosting account over SSH and SFTP, with the\nname each key is deleted by. These are login keys for the account, not the deploy key of\n`Get Git SSH public key`.\n\nKeys found on the server that were not added through hPanel or the API are listed too,\nnamed `Default-1`, `Default-2` and so on, with `created_at` null. Logging in with a key also\nneeds SSH access to be on: check `Get SSH access status`.\n\nReturns 404 when the hosting account does not exist or does not belong to the customer.\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting ssh list-keys u123456789",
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
			r, err := api.Request().HostingListSSHKeysV1WithResponse(ctx, username)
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
	utils.RegisterScopedArgs(ListKeysCmd, 1, utils.StringArg("username"))
}
