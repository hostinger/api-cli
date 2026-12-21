package ssh

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DeleteWebsiteKeyCmd = &cobra.Command{
	Use:               "delete-website-key <website_uid> <key_uuid>",
	Short:             "Delete website SSH key",
	Long:              "Removes an SSH public key from the Agency Plan website, so it can no longer connect over SSH\nand SFTP. The website's other keys keep working. Confirm with the user before calling it,\nbecause anyone using that key, including the user, loses access with it.\n\nIdentify the key by its `uuid` from `List website SSH keys`. When the website has no key\nwith that `uuid` the call succeeds and changes nothing.\n\nReturns 403 when the website is suspended or locked.",
	Example:           "  hostinger agency-hosting ssh delete-website-key zpwlGlp19 01931d6f-68f5-7b72-8d9e-09c6e1e6aa0e",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Delete website SSH key", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AgencyHostingDeleteWebsiteSSHKeyV1WithResponse(ctx, args[0], uuid.MustParse(args[1]))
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
	utils.RegisterArgs(DeleteWebsiteKeyCmd, utils.StringArg("website_uid"), utils.UUIDArg("key_uuid"))
	DeleteWebsiteKeyCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
