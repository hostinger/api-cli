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

var RemoveFromCmd = &cobra.Command{
	Use:     "remove-from <folder-id>",
	Short:   "Remove domains from folder",
	Long:    "Remove domains from a domain folder.\n\nThe domains stay in your portfolio. Domains that are not in the folder are skipped.\n\nUse this endpoint to take domains out of a folder.",
	Example: "  hostinger domains folders remove-from 1234 --domains value",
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
		body, err := removeFromBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Remove domains from folder", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().DomainsRemoveDomainsFromFolderV1WithBodyWithResponse(ctx, utils.StringToInt(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(RemoveFromCmd, utils.IntArg("folder-id"))
	RemoveFromCmd.Flags().StringSliceP("domains", "", nil, "Domain names")
	RemoveFromCmd.MarkFlagRequired("domains")
	RemoveFromCmd.RegisterFlagCompletionFunc("domains", cobra.NoFileCompletions)
	RemoveFromCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}

func removeFromBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	domainsVal, _ := cmd.Flags().GetStringSlice("domains")
	body["domains"] = domainsVal
	return body, nil
}
