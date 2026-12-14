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

var CreateZoneCmd = &cobra.Command{
	Use:               "create-zone <store_id>",
	Short:             "Create a shipping zone",
	Long:              "Create a shipping zone for countries or provinces no zone of the store covers yet, with one flat\nrate at `price` charged in the store's default currency. Omit `provinces` to cover the whole\ncountry. Other zones are not changed. A country or province can belong to only one zone: one already\ncovered returns 409 shipping_zone_country_taken and nothing is created; list the shipping zones to\nsee which zone covers it. Errors return the upstream code in `message`, as `[Ecommerce:<code>]\n<reason>`.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --countries\n    [\n      {\n        \"country_code\": \"de\",\n        \"provinces\": [\n          \"ca-bc\"\n        ]\n      }\n    ]",
	Example:           "  hostinger ecommerce shipping create-zone store_01J8Z5F8W9K8M4A7B3C2D1E0FG --countries '[{\"country_code\":\"de\",\"provinces\":[\"ca-bc\"]}]' --name Europe --price 500",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := createZoneBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceCreateAShippingZoneV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(CreateZoneCmd, utils.StringArg("store_id"))
	CreateZoneCmd.Flags().StringP("countries", "", "", "Countries the zone ships to. A country or province can belong to only one zone of the store. (JSON, @file or -; shape in the help above)")
	CreateZoneCmd.Flags().StringP("name", "", "", "Zone name the store owner sees in the admin.")
	CreateZoneCmd.Flags().IntP("price", "", 0, "Price of the zone's first flat rate in the smallest currency unit (e.g. cents). 0 is free shipping.")
	CreateZoneCmd.MarkFlagRequired("countries")
	CreateZoneCmd.MarkFlagRequired("name")
	CreateZoneCmd.MarkFlagRequired("price")
	CreateZoneCmd.RegisterFlagCompletionFunc("countries", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	CreateZoneCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	CreateZoneCmd.RegisterFlagCompletionFunc("price", cobra.NoFileCompletions)
}

func createZoneBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	countriesVal, _ := cmd.Flags().GetString("countries")
	countriesValJSON, err := utils.JSONValue(countriesVal, "countries")
	if err != nil {
		return nil, err
	}
	body["countries"] = countriesValJSON
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	priceVal, _ := cmd.Flags().GetInt("price")
	body["price"] = priceVal
	return body, nil
}
