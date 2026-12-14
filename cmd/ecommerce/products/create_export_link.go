package products

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var CreateExportLinkCmd = &cobra.Command{
	Use:               "create-export-link <store_id>",
	Short:             "Create product export link",
	Long:              "Create a download link for a CSV of every product in the store, in any status or type, with one row\nper variant, for a backup, a spreadsheet copy or moving the catalogue elsewhere. The export always\ncovers the whole store and cannot be filtered; editing the file changes nothing in the store. The\nlink works for 15 minutes and at most 3 downloads. 429 product_export_cooldown: an export link was\ncreated moments ago or an export is downloading; try again later instead of retrying in a loop.\nErrors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce products create-export-link store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceCreateProductExportLinkV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(CreateExportLinkCmd, utils.StringArg("store_id"))
}
