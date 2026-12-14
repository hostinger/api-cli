package integrations

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListPrintfulProductSuggestionsCmd = &cobra.Command{
	Use:               "list-printful-product-suggestions <store_id>",
	Short:             "List Printful product suggestions",
	Long:              "List up to three of Printful's bestselling catalog products, one per category, with their image,\ncolors and sizes. The list is empty when the store has not connected Printful or Printful cannot be\nreached. Products cannot be designed or added through the API: the owner designs them in Printful,\nthen a Printful product sync brings them into the store.",
	Example:           "  hostinger ecommerce integrations list-printful-product-suggestions store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceListPrintfulProductSuggestionsV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(ListPrintfulProductSuggestionsCmd, utils.StringArg("store_id"))
}
