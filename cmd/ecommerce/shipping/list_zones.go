package shipping

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListZonesCmd = &cobra.Command{
	Use:               "list-zones <store_id>",
	Short:             "List shipping zones",
	Long:              "List the store's shipping zones, oldest first: the countries each ships to and its rates with price,\nsubtotal and weight conditions and default selection. Use it to see where the store ships and at\nwhat cost, and to get zone and rate IDs. A rate with a non-null `managed_by` from a provider the\nshipping providers list does not return is changed only in the store admin. Amounts are in the\nsmallest currency unit.",
	Example:           "  hostinger ecommerce shipping list-zones store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		params := listZonesParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceListShippingZonesV1WithResponse(ctx, args[0], params)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		if all, _ := cmd.Flags().GetBool("all"); all {
			call = utils.AllPages(call, func(page int) { params.Page = &page })
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		return output.Format(cmd, respBody, status)
	},
}

func init() {
	utils.RegisterArgs(ListZonesCmd, utils.StringArg("store_id"))
	ListZonesCmd.Flags().IntP("page", "", 0, "Page number")
	ListZonesCmd.RegisterFlagCompletionFunc("page", cobra.NoFileCompletions)
	ListZonesCmd.Flags().Bool("all", false, "Fetch every page and print all items")
	ListZonesCmd.MarkFlagsMutuallyExclusive("all", "page")
}

func listZonesParams(cmd *cobra.Command) *client.EcommerceListShippingZonesV1Params {
	params := &client.EcommerceListShippingZonesV1Params{}
	if cmd.Flags().Changed("page") {
		v, _ := cmd.Flags().GetInt("page")
		params.Page = &v
	}
	return params
}
