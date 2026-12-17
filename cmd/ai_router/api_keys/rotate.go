package api_keys

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RotateCmd = &cobra.Command{
	Use:               "rotate <key-id>",
	Short:             "Rotate AI Router API key",
	Long:              "Generate a new plaintext value for a specified AI Router API key, keeping its name, limits and ID.\n\nThe current key stops working immediately: every request made with it is rejected from then on. This\ncannot be undone, and the old key cannot be restored. The response contains the new plaintext key in\n`api_key`; update every application that used the old key.\n\nUse this endpoint to replace a key that may have leaked.",
	Example:           "  hostinger ai-router api-keys rotate 42",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Rotate AI Router API key", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AiRouterRotateAIRouterAPIKeyV1WithResponse(ctx, utils.StringToInt(args[0]))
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
	utils.RegisterArgs(RotateCmd, utils.IntArg("key-id"))
	RotateCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}
