package ssh

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeleteKeyCmd = &cobra.Command{
	Use:     "delete-key [username]",
	Short:   "Delete SSH key",
	Long:    "Removes an SSH public key from the hosting account, so it can no longer log in over SSH and\nSFTP. Confirm with the user before calling it, because anyone using that key, including the\nuser, loses access with it.\n\nIdentify the key with the required `name` query parameter, exactly as returned by\n`List SSH keys`. When no key has that name the call succeeds and changes nothing, so list\nthe keys first.\n\nReturns 422 on free trial plans and for demo accounts. Returns 404 when the hosting account\ndoes not exist or does not belong to the customer. Adding and deleting keys share one limit\nof 10 calls per minute per API client (429 above that).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting ssh delete-key u123456789 --name laptop",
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
		// A destructive command acts without a question only on a target that was typed.
		typed := len(args) > 0
		username, args, err := site.ResolveUsername(cmd, args, 0)
		if err != nil {
			return api.CommandError(err)
		}
		params := deleteKeyParams(cmd)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.ConfirmScoped(cmd, "Delete SSH key", append([]string{username}, args...), typed); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingDeleteSSHKeyV1WithResponse(ctx, username, params)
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
	utils.RegisterScopedArgs(DeleteKeyCmd, 1, utils.StringArg("username"))
	DeleteKeyCmd.Flags().StringP("name", "", "", "Name of the key to delete, exactly as returned by `List SSH keys`.")
	DeleteKeyCmd.MarkFlagRequired("name")
	DeleteKeyCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	DeleteKeyCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}

func deleteKeyParams(cmd *cobra.Command) *client.HostingDeleteSSHKeyV1Params {
	params := &client.HostingDeleteSSHKeyV1Params{}
	nameVal, _ := cmd.Flags().GetString("name")
	params.Name = nameVal
	return params
}
