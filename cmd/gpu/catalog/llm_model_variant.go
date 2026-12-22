package catalog

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var LlmModelVariantCmd = &cobra.Command{
	Use:               "llm-model-variant <llm-model-id>",
	Short:             "Get LLM model variant list",
	Long:              "Retrieve the variants of a specified LLM model, ordered by parameter count.\n\nEach variant lists the GPU groups it is sold on, cheapest first, with whether it can be booked there\nright now and the lowest hourly price in credit cents (100 = 1 credit).\n\nUse this endpoint to pick a model size and the GPU to run it on.",
	Example:           "  hostinger gpu catalog llm-model-variant 7",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		params := llmModelVariantParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().GPUGetLLMModelVariantListV1WithResponse(ctx, utils.StringToInt(args[0]), params)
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
	utils.RegisterArgs(LlmModelVariantCmd, utils.IntArg("llm-model-id"))
	LlmModelVariantCmd.Flags().StringP("locale", "", "en_US", "Language of the returned `description` fields, as language_COUNTRY. A description without a translation is returned in English.")
	LlmModelVariantCmd.RegisterFlagCompletionFunc("locale", cobra.NoFileCompletions)
}

func llmModelVariantParams(cmd *cobra.Command) *client.GPUGetLLMModelVariantListV1Params {
	params := &client.GPUGetLLMModelVariantListV1Params{}
	if cmd.Flags().Changed("locale") {
		v, _ := cmd.Flags().GetString("locale")
		params.Locale = &v
	}
	return params
}
