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

var SortAllCmd = &cobra.Command{
	Use:               "sort-all <store_id>",
	Short:             "Sort all products",
	Long:              "Set how the store's All products list (the whole catalogue, not one category) is ordered: `sort`\npicks a sort (title, price, inventory, date added or bestsellers) or `custom` for the hand-arranged\norder, and `moves` place products right after another one. Choosing a sort keeps the hand-arranged\norder, so `custom` brings it back. `moves` act on the order currently shown (the sent `sort`, else\nthe store's sort, else the hand-arranged order), save the result as the new hand-arranged order and\nswitch the list to `custom`. Returns the sort now in effect.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --moves\n    [\n      {\n        \"after_id\": \"string\",\n        \"id\": \"prod_01K4A6J01SV40DT2NJM1H4CEV8\"\n      }\n    ]",
	Example:           "  hostinger ecommerce products sort-all store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "sort", []string{"custom", "bestsellers-desc", "title-asc", "title-desc", "price-asc", "price-desc", "inventory-asc", "inventory-desc", "created-desc", "created-asc"}); err != nil {
			return err
		}
		body, err := sortAllBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceSortAllProductsV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SortAllCmd, utils.StringArg("store_id"))
	SortAllCmd.Flags().StringP("moves", "", "", "Up to 1000 moves, applied in request order to the order currently shown. Moves save the result as the hand-arranged order and switch the list to `custom`. IDs not in the list are ignored. (JSON, @file or -; shape in the help above)")
	SortAllCmd.Flags().StringP("sort", "", "", "Sort as `<field>-<asc|desc>`; bestsellers counts units sold in the last 90 days. The hand-arranged order is kept, and `custom` shows it again. (one of: custom, bestsellers-desc, title-asc, title-desc, price-asc, price-desc, inventory-asc, inventory-desc, created-desc, created-asc)")
	SortAllCmd.RegisterFlagCompletionFunc("moves", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	SortAllCmd.RegisterFlagCompletionFunc("sort", cobra.FixedCompletions([]cobra.Completion{"custom", "bestsellers-desc", "title-asc", "title-desc", "price-asc", "price-desc", "inventory-asc", "inventory-desc", "created-desc", "created-asc"}, cobra.ShellCompDirectiveNoFileComp))
}

func sortAllBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("moves") {
		movesVal, _ := cmd.Flags().GetString("moves")
		movesValJSON, err := utils.JSONValue(movesVal, "moves")
		if err != nil {
			return nil, err
		}
		body["moves"] = movesValJSON
	}
	if cmd.Flags().Changed("sort") {
		v, _ := cmd.Flags().GetString("sort")
		body["sort"] = v
	}
	return body, nil
}
