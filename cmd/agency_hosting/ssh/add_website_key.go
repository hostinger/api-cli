package ssh

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var AddWebsiteKeyCmd = &cobra.Command{
	Use:               "add-website-key <website_uid>",
	Short:             "Add website SSH key",
	Long:              "Authorizes an SSH public key to connect to the Agency Plan website over SSH and SFTP without\na password, and returns the stored key. Confirm with the user before calling it, because\nwhoever holds the matching private key gets shell access to the website and its files.\n\nSend only the public key (one line, as in a `.pub` file). Never ask the user for, send or\nshow a private key. Only ssh-ed25519, ecdsa-sha2-nistp256 and ssh-rsa of at least 3072 bits\nare accepted. Connecting with the key also needs remote access to be on: check\n`remote_access.mode` of `List Agency Plan websites`.\n\nReturns 422 when the key is not a valid or strong enough public key, when the website\nalready has the same key or a key with the same name, or already has 10 keys. Returns 403\nwhen the website is suspended or locked.",
	Example:           "  hostinger agency-hosting ssh add-website-key zpwlGlp19 --name laptop --public-key 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIKMcVjq/WUmoq/4O1Y40FqVueFOw9pgVT4Bdv86/bO9G user@laptop'",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := addWebsiteKeyBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AgencyHostingAddWebsiteSSHKeyV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(AddWebsiteKeyCmd, utils.StringArg("website_uid"))
	AddWebsiteKeyCmd.Flags().StringP("name", "", "", "Name for the key, unique within the website.")
	AddWebsiteKeyCmd.Flags().StringP("public-key", "", "", "SSH public key in OpenSSH format on one line, as in a `.pub` file: ssh-ed25519, ecdsa-sha2-nistp256 or ssh-rsa of at least 3072 bits. Never send a private key.")
	AddWebsiteKeyCmd.MarkFlagRequired("name")
	AddWebsiteKeyCmd.MarkFlagRequired("public-key")
	AddWebsiteKeyCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	AddWebsiteKeyCmd.RegisterFlagCompletionFunc("public-key", cobra.NoFileCompletions)
}

func addWebsiteKeyBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	publicKeyVal, _ := cmd.Flags().GetString("public-key")
	body["public_key"] = publicKeyVal
	return body, nil
}
