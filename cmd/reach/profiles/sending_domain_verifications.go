package profiles

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var SendingDomainVerificationsCmd = &cobra.Command{
	Use:               "sending-domain-verifications <profile-uuid>",
	Short:             "Get sending domain verifications",
	Long:              "List the domain ownership verifications of the customer's account, grouped into `pending` and\n`verified`.\n\nUse it after connecting a sending domain returned `409` because its ownership is not verified\nyet. For a pending domain, the customer adds a TXT record at the root of the domain (name `@`)\nwhose value is the `records` entry of the verification with `type` `TXT`; other verification\ntypes can be ignored. Once the domain is listed under `verified`, connect it again with the\nsame domain. DNS changes can take a while to propagate, so a domain still pending right after\nthe record was added may only need another check later. Verification works on the registrable\ndomain, so `mail.example.com` is listed as `example.com`.\n\nThe list covers the whole account, not only this profile, and is empty when the token's\naccess is limited to some of the account's services. It does not start a verification\n(connecting the domain does) and does not check the sending records; use the DNS status\nendpoint for those.",
	Example:           "  hostinger reach profiles sending-domain-verifications 550e8400-e09b-41d4-a716-400055000000",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachGetSendingDomainVerificationsV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(SendingDomainVerificationsCmd, utils.StringArg("profile-uuid"))
}
