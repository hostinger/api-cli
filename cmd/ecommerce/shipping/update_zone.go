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

var UpdateZoneCmd = &cobra.Command{
	Use:               "update-zone <store_id> <zone_id>",
	Short:             "Update a shipping zone",
	Long:              "Rename a shipping zone, replace its countries, or both; its rates stay unchanged. `countries`\nreplaces the zone's whole list: a country or province left out stops shipping through this zone, and\nshoppers there can no longer check out unless another zone covers it. Send the zone's current\ncountries with the change applied. A country or province another zone covers returns 409\nshipping_zone_country_taken and nothing changes; remove it from that zone first. Errors return the\nupstream code in `message`, as `[Ecommerce:<code>] <reason>`.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --countries\n    [\n      {\n        \"country_code\": \"de\",\n        \"provinces\": [\n          \"ca-bc\"\n        ]\n      }\n    ]",
	Example:           "  hostinger ecommerce shipping update-zone store_01J8Z5F8W9K8M4A7B3C2D1E0FG reg_01K4A6J01SV40DT2NJM1H4CEV8",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := updateZoneBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceUpdateAShippingZoneV1WithBodyWithResponse(ctx, args[0], args[1], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateZoneCmd, utils.StringArg("store_id"), utils.StringArg("zone_id"))
	UpdateZoneCmd.Flags().StringP("countries", "", "", "The zone's full country list. It replaces the current one: a country or province left out stops shipping through this zone. Omit to only rename. (JSON, @file or -; shape in the help above)")
	UpdateZoneCmd.Flags().StringP("name", "", "", "New zone name. Omit to keep it.")
	UpdateZoneCmd.RegisterFlagCompletionFunc("countries", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	UpdateZoneCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
}

func updateZoneBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("countries") {
		countriesVal, _ := cmd.Flags().GetString("countries")
		countriesValJSON, err := utils.JSONValue(countriesVal, "countries")
		if err != nil {
			return nil, err
		}
		body["countries"] = countriesValJSON
	}
	if cmd.Flags().Changed("name") {
		v, _ := cmd.Flags().GetString("name")
		body["name"] = v
	}
	return body, nil
}
