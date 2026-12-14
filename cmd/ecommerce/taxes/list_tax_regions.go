package taxes

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListTaxRegionsCmd = &cobra.Command{
	Use:               "list-tax-regions <store_id>",
	Short:             "List tax regions",
	Long:              "List all of the store's tax regions. A tax region is a named group of countries, or of provinces\nsuch as `us-ca`, that share one tax rate; a shopper is taxed by the region covering their billing\ncountry, and shoppers outside every region pay no tax. Each region returns its countries and\n`tax_rates` (empty when no rate is set). A country or province belongs to at most one region.",
	Example:           "  hostinger ecommerce taxes list-tax-regions store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceListTaxRegionsV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(ListTaxRegionsCmd, utils.StringArg("store_id"))
}
