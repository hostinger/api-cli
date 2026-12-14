package stores

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var SetTaxModelCmd = &cobra.Command{
	Use:               "set-tax-model <store_id>",
	Short:             "Set store tax model",
	Long:              "Set how the store collects tax: `included_in_product_price` (the shopper pays the product price and\nthe tax is part of it) or `calculated_on_top` (tax is added as a separate line at checkout). It\napplies to the rates of the store's tax regions; shoppers outside every region pay no tax either\nway. Open checkouts pick up the change when their items, address, discounts or shipping change;\nplaced orders keep their totals. Returns the store details after the change. 403: delegated access\ncannot change the tax model.",
	Example:           "  hostinger ecommerce stores set-tax-model store_01J8Z5F8W9K8M4A7B3C2D1E0FG --tax-model included_in_product_price",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "tax-model", []string{"included_in_product_price", "calculated_on_top"}); err != nil {
			return err
		}
		body, err := setTaxModelBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceSetStoreTaxModelV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SetTaxModelCmd, utils.StringArg("store_id"))
	SetTaxModelCmd.Flags().StringP("tax-model", "", "", "`included_in_product_price`: the tax is part of the product price. `calculated_on_top`: tax is added as a separate line at checkout. (one of: included_in_product_price, calculated_on_top)")
	SetTaxModelCmd.MarkFlagRequired("tax-model")
	SetTaxModelCmd.RegisterFlagCompletionFunc("tax-model", cobra.FixedCompletions([]cobra.Completion{"included_in_product_price", "calculated_on_top"}, cobra.ShellCompDirectiveNoFileComp))
}

func setTaxModelBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	taxModelVal, _ := cmd.Flags().GetString("tax-model")
	body["tax_model"] = taxModelVal
	return body, nil
}
