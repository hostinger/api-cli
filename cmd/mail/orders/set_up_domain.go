package orders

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

var SetUpDomainCmd = &cobra.Command{
	Use:     "set-up-domain [order-id]",
	Short:   "Set up order domain",
	Long:    "Attach a domain to a mail order that is waiting for setup, which activates the\norder. A mail plan bought through the billing endpoints starts in the\n`pending_setup` status without a domain, and mailboxes cannot be created until\nthis step is done.\n\nFind the order with the list orders endpoint (`GET /api/mail/v1/orders`) filtered\nby `status=pending_setup`; a newly purchased order can take a short while to\nappear. Once this call succeeds the order is `active` and mailboxes can be created\nwith the create mailbox endpoint (`POST /api/mail/v1/orders/{orderId}/mailboxes`).\nThe domain of an order cannot be changed through the API afterwards, so confirm\nthe order and the domain with the user before calling this endpoint.\n\nThe domain must be in your Hostinger account or have its ownership proven. A\ndomain that is neither returns 422 with `ERR_DOMAIN_PENDING_VERIFICATION`: use\nthe verify domain ownership endpoint (`POST /api/mail/v1/domains/verify-ownership`)\nto get the DNS records to add, then retry once the domain is verified.\n\nReturns 404 when the order does not exist or is not accessible to you, and 409\nwhen the order already has a domain (`ERR_ORDER_SETUP_ALREADY_COMPLETED`) or the\ndomain is already used by another active email service (`ERR_ORDER_EXISTS`).\n\nThe order can be given as [order-id] or left out, in which case it comes from --order-id, HOSTINGER_ORDER_ID, the .hostinger/site.json written by `hostinger up` or `hostinger link` (hosting orders), or a prompt when run in a terminal (the only order is used without asking).",
	Example: "  hostinger mail orders set-up-domain OR1a2b3c4d5e6f7g --domain example.com",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "id",
		Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
			r, err := api.CompletionRequest().MailListOrdersV1WithResponse(ctx, nil)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		},
	}),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		orderID, args, err := site.ResolveOrder(cmd, args, 0, "mail")
		if err != nil {
			return api.CommandError(err)
		}
		body, err := setUpDomainBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().MailSetUpOrderDomainV1WithBodyWithResponse(ctx, orderID, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(SetUpDomainCmd, 1, utils.StringArg("order-id"))
	SetUpDomainCmd.Flags().StringP("domain", "", "", "Domain to attach to the order. Mailboxes of the order get addresses on this domain.")
	SetUpDomainCmd.MarkFlagRequired("domain")
	SetUpDomainCmd.RegisterFlagCompletionFunc("domain", cobra.NoFileCompletions)
}

func setUpDomainBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	domainVal, _ := cmd.Flags().GetString("domain")
	body["domain"] = domainVal
	return body, nil
}
