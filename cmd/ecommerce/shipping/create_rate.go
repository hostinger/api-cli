package shipping

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var CreateRateCmd = &cobra.Command{
	Use:               "create-rate <store_id> <zone_id>",
	Short:             "Create a shipping rate",
	Long:              "Add a flat shipping rate to a shipping zone. Shoppers in the zone's countries can pick it at\ncheckout. Amounts are in the smallest unit of the zone currency and weights in grams. Limit the rate\nto a cart subtotal range or a cart weight range, not both. `preselected: true` makes it the default\nand clears the default from other rates whose subtotal range overlaps. Carrier rates use a\n`provider_id` from the shipping providers list; prices calculated by a carrier at checkout are not\nsupported. 400 codes: shipping_rate_provider_unavailable. 404: shipping_zone_not_found. 409:\nshipping_rate_limit_reached (a zone holds at most 25 rates). Errors return the upstream code in\n`message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce shipping create-rate store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8 --amount 500",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := createRateBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceCreateAShippingRateV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(CreateRateCmd, utils.StringArg("store_id"), utils.StringArg("zone_id"))
	CreateRateCmd.Flags().IntP("amount", "", 0, "Price in the smallest unit of the zone currency (e.g. cents). 0 is free shipping.")
	CreateRateCmd.Flags().IntP("max-subtotal", "", 0, "Offer the rate below this cart subtotal (exclusive), in the smallest currency unit. 0 or null: no maximum.")
	CreateRateCmd.Flags().IntP("max-weight", "", 0, "Offer the rate below this total cart weight in grams (exclusive). 0 or null: no maximum.")
	CreateRateCmd.Flags().IntP("min-subtotal", "", 0, "Offer the rate from this cart subtotal (inclusive), in the smallest currency unit. 0 or null: no minimum. Use subtotal or weight conditions, not both.")
	CreateRateCmd.Flags().IntP("min-weight", "", 0, "Offer the rate from this total cart weight in grams (inclusive). 0 or null: no minimum.")
	CreateRateCmd.Flags().StringP("name", "", "", "Name shoppers see at checkout. Required for a `manual` rate; a carrier rate takes the carrier's name.")
	CreateRateCmd.Flags().BoolP("preselected", "", false, "Select this rate by default at checkout. Clears the default from other rates of the zone whose subtotal range overlaps.")
	CreateRateCmd.Flags().StringP("provider-id", "", "", "Who delivers: `manual` (default) for the store's own rate, or a carrier `id` from the shipping providers list.")
	CreateRateCmd.MarkFlagRequired("amount")
	CreateRateCmd.RegisterFlagCompletionFunc("amount", cobra.NoFileCompletions)
	CreateRateCmd.RegisterFlagCompletionFunc("max-subtotal", cobra.NoFileCompletions)
	CreateRateCmd.RegisterFlagCompletionFunc("max-weight", cobra.NoFileCompletions)
	CreateRateCmd.RegisterFlagCompletionFunc("min-subtotal", cobra.NoFileCompletions)
	CreateRateCmd.RegisterFlagCompletionFunc("min-weight", cobra.NoFileCompletions)
	CreateRateCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	CreateRateCmd.RegisterFlagCompletionFunc("preselected", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	CreateRateCmd.RegisterFlagCompletionFunc("provider-id", cobra.NoFileCompletions)
}

func createRateBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	amountVal, _ := cmd.Flags().GetInt("amount")
	body["amount"] = amountVal
	if cmd.Flags().Changed("max-subtotal") {
		v, _ := cmd.Flags().GetInt("max-subtotal")
		body["max_subtotal"] = v
	}
	if cmd.Flags().Changed("max-weight") {
		v, _ := cmd.Flags().GetInt("max-weight")
		body["max_weight"] = v
	}
	if cmd.Flags().Changed("min-subtotal") {
		v, _ := cmd.Flags().GetInt("min-subtotal")
		body["min_subtotal"] = v
	}
	if cmd.Flags().Changed("min-weight") {
		v, _ := cmd.Flags().GetInt("min-weight")
		body["min_weight"] = v
	}
	if cmd.Flags().Changed("name") {
		v, _ := cmd.Flags().GetString("name")
		body["name"] = v
	}
	if cmd.Flags().Changed("preselected") {
		v, _ := cmd.Flags().GetBool("preselected")
		body["preselected"] = v
	}
	if cmd.Flags().Changed("provider-id") {
		v, _ := cmd.Flags().GetString("provider-id")
		body["provider_id"] = v
	}
	return body, nil
}
