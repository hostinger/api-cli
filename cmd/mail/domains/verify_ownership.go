package domains

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var VerifyOwnershipCmd = &cobra.Command{
	Use:               "verify-ownership",
	Short:             "Verify mail domain ownership",
	Long:              "Check whether you own a domain before attaching it to a mail order, and get the\nDNS records that prove ownership when you do not own it yet.\n\nA domain registered in your Hostinger account, or one whose ownership was proven\nbefore, returns `is_verified: true` and needs nothing else. For any other domain\nthe response has `is_verified: false` together with a TXT record and a list of\nnameservers: add the TXT record to the domain's DNS zone, or point the domain to\nthe nameservers, then call this endpoint again. Each call re-checks the domain.\nDNS changes take time to propagate, so wait about a minute between calls.\n\nOnce the domain is verified, attach it to the order with the set up order domain\nendpoint (`POST /api/mail/v1/orders/{orderId}/setup`).",
	Example:           "  hostinger mail domains verify-ownership --domain example.com",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := verifyOwnershipBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().MailVerifyMailDomainOwnershipV1WithBodyWithResponse(ctx, "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(VerifyOwnershipCmd)
	VerifyOwnershipCmd.Flags().StringP("domain", "", "", "Domain to verify ownership of. A subdomain is resolved to its registrable domain.")
	VerifyOwnershipCmd.MarkFlagRequired("domain")
	VerifyOwnershipCmd.RegisterFlagCompletionFunc("domain", cobra.NoFileCompletions)
}

func verifyOwnershipBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	domainVal, _ := cmd.Flags().GetString("domain")
	body["domain"] = domainVal
	return body, nil
}
