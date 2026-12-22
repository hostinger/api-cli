package instances

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var CreateLlmCmd = &cobra.Command{
	Use:               "create-llm",
	Short:             "Create LLM instance",
	Long:              "Create a new GPU instance with a preinstalled LLM.\n\nPick `llm_model_variant_id` from the LLM model variant list and `pool_group_id` from the `pool_groups` of\nthat variant. The instance runs on the cheapest available instance type in the group. Your account must\nhave enough credits to run the instance for its first hour.\n\nThe instance is created asynchronously: a successful request returns immediately, and the instance\nappears in the instance list while its `status` moves from `created` through `creating` to `running`.\n\nThe model is installed after the instance reaches `running`; the instance is ready once its `action_lock`\nis `unlocked`. The services of the model are exposed automatically on randomly assigned public ports, so\nget their `hostname` and `external_port` from the exposed services list. If the service is Open WebUI,\nsign up right away: the first account created on it becomes the administrator.\n\nUse this endpoint to deploy a ready-to-use LLM on a GPU.",
	Example:           "  hostinger gpu instances create-llm --llm-model-variant-id 42 --name my-llm-1 --pool-group-id 232",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := createLlmBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().GPUCreateLLMInstanceV1WithBodyWithResponse(ctx, "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(CreateLlmCmd)
	CreateLlmCmd.Flags().IntP("llm-model-variant-id", "", 0, "LLM model variant ID from the LLM model variant list")
	CreateLlmCmd.Flags().StringP("name", "", "", "Instance name, unique among your instances. Letters, numbers, dashes and underscores only")
	CreateLlmCmd.Flags().IntP("pool-group-id", "", 0, "GPU pool group ID from the `pool_groups` of the selected variant")
	CreateLlmCmd.Flags().StringSliceP("public-keys", "", nil, "SSH public keys to add to the instance")
	CreateLlmCmd.MarkFlagRequired("llm-model-variant-id")
	CreateLlmCmd.MarkFlagRequired("name")
	CreateLlmCmd.MarkFlagRequired("pool-group-id")
	CreateLlmCmd.RegisterFlagCompletionFunc("llm-model-variant-id", cobra.NoFileCompletions)
	CreateLlmCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	CreateLlmCmd.RegisterFlagCompletionFunc("pool-group-id", cobra.NoFileCompletions)
	CreateLlmCmd.RegisterFlagCompletionFunc("public-keys", cobra.NoFileCompletions)
}

func createLlmBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	llmModelVariantIdVal, _ := cmd.Flags().GetInt("llm-model-variant-id")
	body["llm_model_variant_id"] = llmModelVariantIdVal
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	poolGroupIdVal, _ := cmd.Flags().GetInt("pool-group-id")
	body["pool_group_id"] = poolGroupIdVal
	if cmd.Flags().Changed("public-keys") {
		v, _ := cmd.Flags().GetStringSlice("public-keys")
		body["public_keys"] = v
	}
	return body, nil
}
