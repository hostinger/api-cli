package applications

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var RunActionCmd = &cobra.Command{
	Use:     "run-action <virtual-machine-id> <project-name> <application-action>",
	Short:   "Run application action",
	Long:    "Run one action inside an installed app and get the app's answer, within about 45 seconds.\n\n- OpenClaw: `gateway.status`, `gateway.restart`, `channels.{telegram|whatsapp}.status`,\n  `channels.{telegram|whatsapp}.settings.get`, `channels.{telegram|whatsapp}.settings.update`,\n  `channels.{telegram|whatsapp}.disconnect`, `channels.telegram.pairing.list`,\n  `channels.telegram.pairing.approve` (`params.code`) and `channels.whatsapp.pairing.{start|poll|cancel}`.\n- Hermes: `gateway.status` and `channels.telegram.{status|settings.get|settings.update|disconnect}`.\n- OpenClaw and Hermes: `models.auth.openai.{start|status|cancel|logout}`, the ChatGPT sign-in.\n- n8n: `gateway.status` and `owner.reset` (`params.email`, `params.password`: the owner's new sign-in;\n  the app is redeployed with it).\n- Paperclip: `gateway.status`.\n\n`gateway.status` answers `offline` instead of an error when the virtual machine or the app is not running;\nother actions need a running virtual machine. A change waits up to 5 seconds for another change to the\nsame app to finish.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --params\n    {}",
	Example: "  hostinger managed-apps applications run-action 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f openclaw-x7k2 gateway.status",
	ValidArgsFunction: utils.CompleteArgs(
		&utils.ArgSource{
			Value: "id",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				r, err := api.CompletionRequest().ManagedAppsListVirtualMachinesV1WithResponse(ctx)
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			},
		},
		&utils.ArgSource{
			Value: "name",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				a0, err := utils.ParseIntArg(args[0])
				if err != nil {
					return nil, 0, err
				}
				r, err := api.CompletionRequest().VPSGetProjectListV1WithResponse(ctx, a0)
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			},
		},
		nil,
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := runActionBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsRunApplicationActionV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), args[1], args[2], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(RunActionCmd, utils.UUIDArg("virtual-machine-id"), utils.StringArg("project-name"), utils.StringArg("application-action"))
	RunActionCmd.Flags().StringP("params", "", "", "Action parameters, such as `code` for `channels.telegram.pairing.approve`; checked per action, unknown keys are dropped (JSON, @file or -; shape in the help above)")
	RunActionCmd.RegisterFlagCompletionFunc("params", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
}

func runActionBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("params") {
		paramsVal, _ := cmd.Flags().GetString("params")
		paramsValJSON, err := utils.JSONValue(paramsVal, "params")
		if err != nil {
			return nil, err
		}
		body["params"] = paramsValJSON
	}
	return body, nil
}
