package shipping

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListProvidersCmd = &cobra.Command{
	Use:               "list-providers <store_id>",
	Short:             "List shipping providers",
	Long:              "List who can deliver a shipping rate of this store: `manual` (the store's own rate) and the carriers\navailable for the store's country, e.g. Omniva or LP Express. Pass an `id` as `provider_id` when\ncreating or updating a shipping rate. Connecting a carrier account is done in the store admin.",
	Example:           "  hostinger ecommerce shipping list-providers store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceListShippingProvidersV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(ListProvidersCmd, utils.StringArg("store_id"))
}
