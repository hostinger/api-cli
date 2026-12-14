package taxes

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListTaxRegionCountriesCmd = &cobra.Command{
	Use:               "list-tax-region-countries <store_id>",
	Short:             "List tax region countries",
	Long:              "List the countries a tax region can contain, each with the province codes to send for it. For a\ncountry with a non-empty `provinces` list send the province codes the region covers; otherwise send\n`provinces: []`. The list does not exclude countries another region already covers.",
	Example:           "  hostinger ecommerce taxes list-tax-region-countries store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceListTaxRegionCountriesV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(ListTaxRegionCountriesCmd, utils.StringArg("store_id"))
}
