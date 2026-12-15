package profiles

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var UpdateSendingDomainCmd = &cobra.Command{
	Use:               "update-sending-domain <profile-uuid>",
	Short:             "Update sending domain",
	Long:              "Change which host campaigns are sent from, within the domain already connected to the profile.\n\n`domain` must be the connected domain itself or one of its subdomains, for example from\n`example.com` to `mail.example.com`, or back. Sending the current value changes nothing. It\ncannot switch to a different domain: disconnect the domain, then connect the new one.\n\nThe change applies at once to everything that sends: the sender address of draft and scheduled\ncampaigns, and of published automation and double opt-in emails, moves onto the new host in\nthe background, keeping the part before the `@`, and new DNS records are set up for it. Until\nthe customer adds the records the new host needs, scheduled campaigns and running automations\ncan fail the sending checks. Confirm the new host with the customer before calling, then check\nthe DNS status endpoint for the records to add. Calling it again with the previous host moves\neverything back.\n\nReturns `422` when no domain is connected (`DOMAIN_NOT_FOUND`), the connected domain is not\nactive (`DOMAIN_BLOCKED`), the new host is already connected elsewhere\n(`DOMAIN_ALREADY_EXISTS`), or it is outside the connected domain.",
	Example:           "  hostinger reach profiles update-sending-domain 550e8400-e09b-41d4-a716-400055000000 --domain mail.example.com",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := updateSendingDomainBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachUpdateSendingDomainV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateSendingDomainCmd, utils.StringArg("profile-uuid"))
	UpdateSendingDomainCmd.Flags().StringP("domain", "", "", "The connected domain itself, or one of its subdomains")
	UpdateSendingDomainCmd.MarkFlagRequired("domain")
	UpdateSendingDomainCmd.RegisterFlagCompletionFunc("domain", cobra.NoFileCompletions)
}

func updateSendingDomainBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	domainVal, _ := cmd.Flags().GetString("domain")
	body["domain"] = domainVal
	return body, nil
}
