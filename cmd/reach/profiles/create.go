package profiles

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var CreateCmd = &cobra.Command{
	Use:               "create",
	Short:             "Create profile",
	Long:              "Create a new empty profile (workspace) on one of the customer's Reach plans.\n\nTake `resource_id` from a plan in the list profiles endpoint. A plan holds at most\n`limits.profiles_limit` profiles, and the profiles on one plan share its sending limits. Use\nthis when the customer wants a separate workspace, or when every existing profile is already\nused by another site, store or sending domain. Returns the new profile's `uuid`, which the\nother Reach endpoints take as `profileUuid`.\n\nFails with forbidden when the plan is not active or the API token is limited to one profile,\nwith not found when the plan is not the customer's, and with `422` when the plan already has\nthe maximum number of profiles. The new profile has no contacts, sending domain, connected\nsite or store - connect them with the connect endpoints. Profiles cannot be deleted through\nthe API.",
	Example:           "  hostinger reach profiles create --resource-id 44340307",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := createBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachCreateProfileV1WithBodyWithResponse(ctx, "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(CreateCmd)
	CreateCmd.Flags().StringP("name", "", "", "Name shown to the customer. Without it Reach falls back to the brand name or domain.")
	CreateCmd.Flags().IntP("resource-id", "", 0, "Resource ID of the plan, as returned by the list profiles endpoint.")
	CreateCmd.MarkFlagRequired("resource-id")
	CreateCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("resource-id", cobra.NoFileCompletions)
}

func createBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("name") {
		v, _ := cmd.Flags().GetString("name")
		body["name"] = v
	}
	resourceIdVal, _ := cmd.Flags().GetInt("resource-id")
	body["resource_id"] = resourceIdVal
	return body, nil
}
