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

var ChangeTypeCmd = &cobra.Command{
	Use:               "change-type <store_id>",
	Short:             "Change product type",
	Long:              "Change existing products between physical, service and digital, keeping their ID, name, description,\nmedia, prices and links. Changes all listed products or none: if any is blocked (more than one\nvariant to digital, a free price to physical or service) nothing changes and 400\nproduct_type_change_blocked is returned; preview the change first to see the reasons per product.\nProducts leave sales channels that do not sell the new type, and a product turning digital without a\nfile becomes Inactive. Booking, subscription, print on demand, gift card and donation products are\nnot supported. 402 product_type_not_allowed: the store's plan does not allow the type. 409\nproduct_type_change_conflict: a product changed type at the same time; retry. Errors return the\nupstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce products change-type store_01J8Z5F8W9K8M4A7B3C2D1E0FG --product-ids value --type digital",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "type", []string{"physical", "service", "digital"}); err != nil {
			return err
		}
		body, err := changeTypeBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceChangeProductTypeV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(ChangeTypeCmd, utils.StringArg("store_id"))
	ChangeTypeCmd.Flags().StringSliceP("product-ids", "", nil, "The products to change, up to 10000.")
	ChangeTypeCmd.Flags().StringP("type", "", "", "The type to change the products to. (one of: physical, service, digital)")
	ChangeTypeCmd.MarkFlagRequired("product-ids")
	ChangeTypeCmd.MarkFlagRequired("type")
	ChangeTypeCmd.RegisterFlagCompletionFunc("product-ids", cobra.NoFileCompletions)
	ChangeTypeCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"physical", "service", "digital"}, cobra.ShellCompDirectiveNoFileComp))
}

func changeTypeBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	productIdsVal, _ := cmd.Flags().GetStringSlice("product-ids")
	body["product_ids"] = productIdsVal
	typeVal, _ := cmd.Flags().GetString("type")
	body["type"] = typeVal
	return body, nil
}
