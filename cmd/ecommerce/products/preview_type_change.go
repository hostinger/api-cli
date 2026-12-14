package products

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var PreviewTypeChangeCmd = &cobra.Command{
	Use:               "preview-type-change <store_id>",
	Short:             "Preview product type change",
	Long:              "Show, without changing anything, what changing products between physical, service and digital would\ndo: which are blocked and why, which become Inactive, which sales channels they leave and which data\nstays stored but unused. Call it before changing the type. Booking, subscription, print on demand,\ngift card and donation products are not supported. 402 product_type_not_allowed: the store's plan\ndoes not allow the type. Errors return the upstream code in `message`, as `[Ecommerce:<code>]\n<reason>`.",
	Example:           "  hostinger ecommerce products preview-type-change store_01J8Z5F8W9K8M4A7B3C2D1E0FG --product-ids value --type digital",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "type", []string{"physical", "service", "digital"}); err != nil {
			return err
		}
		body, err := previewTypeChangeBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommercePreviewProductTypeChangeV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(PreviewTypeChangeCmd, utils.StringArg("store_id"))
	PreviewTypeChangeCmd.Flags().StringSliceP("product-ids", "", nil, "The products to change, up to 10000.")
	PreviewTypeChangeCmd.Flags().StringP("type", "", "", "The type to change the products to. (one of: physical, service, digital)")
	PreviewTypeChangeCmd.MarkFlagRequired("product-ids")
	PreviewTypeChangeCmd.MarkFlagRequired("type")
	PreviewTypeChangeCmd.RegisterFlagCompletionFunc("product-ids", cobra.NoFileCompletions)
	PreviewTypeChangeCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"physical", "service", "digital"}, cobra.ShellCompDirectiveNoFileComp))
}

func previewTypeChangeBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	productIdsVal, _ := cmd.Flags().GetStringSlice("product-ids")
	body["product_ids"] = productIdsVal
	typeVal, _ := cmd.Flags().GetString("type")
	body["type"] = typeVal
	return body, nil
}
