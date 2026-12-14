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

var UpdateRateCmd = &cobra.Command{
	Use:               "update-rate <store_id> <zone_id> <rate_id>",
	Short:             "Update a shipping rate",
	Long:              "Change a rate of a shipping zone. Omitted fields keep their value. The subtotal and weight\nconditions are replaced as a whole when any of them is sent: send every condition the rate should\nkeep, because an omitted one is removed and the rate is then offered to more carts. Amounts are in\nthe smallest currency unit, weights in grams. 400 codes: shipping_rate_provider_unavailable,\nshipping_rate_name_required (moving a carrier rate to `manual` without a name). 404:\nshipping_zone_not_found, shipping_rate_not_found. 409: shipping_rate_provider_managed (the rate\nbelongs to a provider changed only in the store admin). Errors return the upstream code in\n`message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce shipping update-rate store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8 so_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := updateRateBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceUpdateAShippingRateV1WithBodyWithResponse(ctx, args[0], args[1], args[2], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateRateCmd, utils.StringArg("store_id"), utils.StringArg("zone_id"), utils.StringArg("rate_id"))
	UpdateRateCmd.Flags().IntP("amount", "", 0, "New price in the smallest unit of the zone currency. 0 is free shipping.")
	UpdateRateCmd.Flags().IntP("max-subtotal", "", 0, "Offer the rate below this cart subtotal (exclusive), in the smallest currency unit. 0 or null: no maximum.")
	UpdateRateCmd.Flags().IntP("max-weight", "", 0, "Offer the rate below this total cart weight in grams (exclusive). 0 or null: no maximum.")
	UpdateRateCmd.Flags().IntP("min-subtotal", "", 0, "Offer the rate from this cart subtotal (inclusive), in the smallest currency unit. 0 or null: no minimum. Use subtotal or weight conditions, not both.")
	UpdateRateCmd.Flags().IntP("min-weight", "", 0, "Offer the rate from this total cart weight in grams (inclusive). 0 or null: no minimum.")
	UpdateRateCmd.Flags().StringP("name", "", "", "Omit to keep the name. Required when moving a carrier rate to `manual`.")
	UpdateRateCmd.Flags().BoolP("preselected", "", false, "Select this rate by default at checkout. Clears the default from other rates of the zone whose subtotal range overlaps.")
	UpdateRateCmd.Flags().StringP("provider-id", "", "", "Omit to keep the rate's provider. `manual` for the store's own rate, or a carrier `id` from the shipping providers list.")
	UpdateRateCmd.RegisterFlagCompletionFunc("amount", cobra.NoFileCompletions)
	UpdateRateCmd.RegisterFlagCompletionFunc("max-subtotal", cobra.NoFileCompletions)
	UpdateRateCmd.RegisterFlagCompletionFunc("max-weight", cobra.NoFileCompletions)
	UpdateRateCmd.RegisterFlagCompletionFunc("min-subtotal", cobra.NoFileCompletions)
	UpdateRateCmd.RegisterFlagCompletionFunc("min-weight", cobra.NoFileCompletions)
	UpdateRateCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	UpdateRateCmd.RegisterFlagCompletionFunc("preselected", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	UpdateRateCmd.RegisterFlagCompletionFunc("provider-id", cobra.NoFileCompletions)
}

func updateRateBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("amount") {
		v, _ := cmd.Flags().GetInt("amount")
		body["amount"] = v
	}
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
