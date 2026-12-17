package ssh

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var AddKeyCmd = &cobra.Command{
	Use:     "add-key [username]",
	Short:   "Add SSH key",
	Long:    "Authorizes an SSH public key to log in to the hosting account over SSH and SFTP without a\npassword, and returns the stored key. Confirm with the user before calling it, because\nwhoever holds the matching private key gets shell access to the account and its files.\n\nSend only the public key (one line, as in a `.pub` file). Never ask the user for, send or\nshow a private key. Only ssh-ed25519, ecdsa-sha2-nistp256 and ssh-rsa of at least 3072 bits\nare accepted; DSA keys and shorter RSA keys are refused. Logging in with the key also needs\nSSH access to be on: check `Get SSH access status`.\n\nReturns 422 when the key is not a valid or strong enough public key, when the account\nalready has the same key or a key with the same name, on free trial plans, when the account\nis disabled and for demo accounts. Returns 404 when the hosting account does not exist or\ndoes not belong to the customer. Adding and deleting keys share one limit of 10 calls per\nminute per API client (429 above that).\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting ssh add-key u123456789 --name laptop --public-key 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIKMcVjq/WUmoq/4O1Y40FqVueFOw9pgVT4Bdv86/bO9G user@laptop'",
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
		body, err := addKeyBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingAddSSHKeyV1WithBodyWithResponse(ctx, username, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(AddKeyCmd, 1, utils.StringArg("username"))
	AddKeyCmd.Flags().StringP("name", "", "", "Name for the key, unique within the hosting account (compared without case).")
	AddKeyCmd.Flags().StringP("public-key", "", "", "SSH public key in OpenSSH format on one line, as in a `.pub` file: ssh-ed25519, ecdsa-sha2-nistp256 or ssh-rsa of at least 3072 bits. Never send a private key.")
	AddKeyCmd.MarkFlagRequired("name")
	AddKeyCmd.MarkFlagRequired("public-key")
	AddKeyCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	AddKeyCmd.RegisterFlagCompletionFunc("public-key", cobra.NoFileCompletions)
}

func addKeyBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	publicKeyVal, _ := cmd.Flags().GetString("public-key")
	body["public_key"] = publicKeyVal
	return body, nil
}
