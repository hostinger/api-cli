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

var RenameCmd = &cobra.Command{
	Use:               "rename <profile-uuid>",
	Short:             "Rename profile",
	Long:              "Rename a profile (workspace).\n\nTake `profileUuid` from the list profiles endpoint. The name is only a label shown to the\ncustomer: it does not change the profile's sending domain, brand details, connected sites,\nstore or contacts. To change the brand details use the update profile settings endpoint.\nFails with not found when the profile is not the customer's.",
	Example:           "  hostinger reach profiles rename 550e8400-e09b-41d4-a716-400055000000 --name 'Summer shop'",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := renameBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachRenameProfileV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(RenameCmd, utils.StringArg("profile-uuid"))
	RenameCmd.Flags().StringP("name", "", "", "")
	RenameCmd.MarkFlagRequired("name")
	RenameCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
}

func renameBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	return body, nil
}
