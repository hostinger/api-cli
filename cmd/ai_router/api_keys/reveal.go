package api_keys

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RevealCmd = &cobra.Command{
	Use:               "reveal <key-id>",
	Short:             "Reveal AI Router API key",
	Long:              "Retrieve the plaintext value of a specified AI Router API key in `api_key`.\n\nReturns 404 when the key does not exist or its plaintext value is not stored. A key without a stored\nplaintext value has `masked_api_key` set to `null` in the key list; rotate it to get a new plaintext value.\n\nUse this endpoint to copy an existing key into another application or integration.",
	Example:           "  hostinger ai-router api-keys reveal 42",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().AiRouterRevealAIRouterAPIKeyV1WithResponse(ctx, utils.StringToInt(args[0]))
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
	utils.RegisterArgs(RevealCmd, utils.IntArg("key-id"))
}
