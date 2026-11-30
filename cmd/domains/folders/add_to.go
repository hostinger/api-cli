package folders

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var AddToCmd = &cobra.Command{
	Use:     "add-to <folder-id>",
	Short:   "Add domains to folder",
	Long:    "Add domains to a domain folder.\n\nA domain is in one of your folders at a time: adding it to this folder removes it from your other folders.\nDomains that are not in your portfolio are skipped.\n\nUse this endpoint to group domains of the portfolio in a folder.",
	Example: "  hostinger domains folders add-to 1234 --domains value",
	ValidArgsFunction: utils.CompleteArgs(
		&utils.ArgSource{
			Value: "id",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				r, err := api.CompletionRequest().DomainsGetDomainFolderListV1WithResponse(ctx)
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			},
		},
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := addToBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().DomainsAddDomainsToFolderV1WithBodyWithResponse(ctx, utils.StringToInt(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(AddToCmd, utils.IntArg("folder-id"))
	AddToCmd.Flags().StringSliceP("domains", "", nil, "Domain names")
	AddToCmd.MarkFlagRequired("domains")
	AddToCmd.RegisterFlagCompletionFunc("domains", cobra.NoFileCompletions)
}

func addToBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	domainsVal, _ := cmd.Flags().GetStringSlice("domains")
	body["domains"] = domainsVal
	return body, nil
}
