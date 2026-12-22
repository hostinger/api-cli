package catalog

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var LlmModelCmd = &cobra.Command{
	Use:               "llm-model",
	Short:             "Get LLM model list",
	Long:              "Retrieve the LLM models that can be run on a GPU instance, popular models first.\n\nEach model carries the lowest hourly price among its variants, in credit cents (100 = 1 credit).\n\nUse this endpoint to choose a model before listing its variants.",
	Example:           "  hostinger gpu catalog llm-model",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		params := llmModelParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().GPUGetLLMModelListV1WithResponse(ctx, params)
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
	utils.RegisterArgs(LlmModelCmd)
	LlmModelCmd.Flags().StringP("locale", "", "en_US", "Language of the returned `description` fields, as language_COUNTRY. A description without a translation is returned in English.")
	LlmModelCmd.RegisterFlagCompletionFunc("locale", cobra.NoFileCompletions)
}

func llmModelParams(cmd *cobra.Command) *client.GPUGetLLMModelListV1Params {
	params := &client.GPUGetLLMModelListV1Params{}
	if cmd.Flags().Changed("locale") {
		v, _ := cmd.Flags().GetString("locale")
		params.Locale = &v
	}
	return params
}
