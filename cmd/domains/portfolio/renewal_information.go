package portfolio

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RenewalInformationCmd = &cobra.Command{
	Use:     "renewal-information [domain]",
	Short:   "Get domain renewal information",
	Long:    "Retrieve renewal information for a specified domain, including its status, current\nexpiration date, whether it can be renewed, whether it is in its grace or redemption period,\nand when each of those periods ends.\n\nOnly domains registered at Hostinger have renewal information. A domain registered elsewhere,\neven one used by a Hostinger website or DNS zone, returns 404 `Domain is not registered at\nHostinger`. Call `Get domain list` first to see which domains are in the portfolio.\n\nUse this endpoint to build renewal automation and expiry monitoring for a single domain.\n\nThe domain can be given as [domain] or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link` when that website's domain belongs to the account, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger domains portfolio renewal-information mydomain.tld",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "domain",
		Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
			r, err := api.CompletionRequest().DomainsGetDomainListV1WithResponse(ctx)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		},
	}),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		domain, args, err := site.ResolveDomain(cmd, args, 0, "domains")
		if err != nil {
			return api.CommandError(err)
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().DomainsGetDomainRenewalInformationV1WithResponse(ctx, domain)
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
	utils.RegisterScopedArgs(RenewalInformationCmd, 1, utils.StringArg("domain"))
}
