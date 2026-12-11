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

var SaveSettingsCmd = &cobra.Command{
	Use:     "save-settings <virtual-machine-id> <project-name>",
	Short:   "Save application settings",
	Long:    "Save an installed app's docker-compose.yaml, .env or both, and redeploy the app with them.\nRead both with Get application settings first and send each file whole, with hidden secret lines\nexactly as returned.\nThe virtual machine must be running.\n\nAll containers are recreated, so the app is down for a few seconds; data volumes keep their data.\nFollow the returned action ID until it reaches `success` or `error`: on `error` the files are\nsaved but the deploy failed, and the app's logs say why.",
	Example: "  hostinger managed-apps applications save-settings 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f openclaw-x7k2",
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
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := saveSettingsBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsSaveApplicationSettingsV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), args[1], "application/json", bytes.NewReader(payload))
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		var waitErr error
		if wait, _ := cmd.Flags().GetBool("wait"); wait && status < 300 {
			respBody, status, waitErr = utils.Wait(cmd, respBody, utils.WaitSpec{
				IDField:    "id",
				StateField: "state",
				Done:       []string{"success"},
				Failed:     []string{"error"},
			}, func(ctx context.Context, id string) ([]byte, int, error) {
				r, err := api.Request().ManagedAppsGetActionV1WithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(id))
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			})
			if respBody == nil {
				return waitErr
			}
		}
		if err := output.Format(cmd, respBody, status); err != nil {
			return err
		}
		return waitErr
	},
}

func init() {
	utils.RegisterArgs(SaveSettingsCmd, utils.UUIDArg("virtual-machine-id"), utils.StringArg("project-name"))
	SaveSettingsCmd.Flags().StringP("content", "", "", "The whole docker-compose.yaml. It must parse as YAML, and the first published port must give its container port as a number (`\"8080:3000\"`); that service gets public port 80")
	SaveSettingsCmd.Flags().StringP("environment", "", "", "The whole .env, one KEY=value per line, written as sent: keys left out are removed. A hidden secret line sent back exactly as Get application settings returned it keeps its current value")
	SaveSettingsCmd.RegisterFlagCompletionFunc("content", cobra.NoFileCompletions)
	SaveSettingsCmd.RegisterFlagCompletionFunc("environment", cobra.NoFileCompletions)
	utils.RegisterWaitFlags(SaveSettingsCmd)
}

func saveSettingsBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("content") {
		v, _ := cmd.Flags().GetString("content")
		body["content"] = v
	}
	if cmd.Flags().Changed("environment") {
		v, _ := cmd.Flags().GetString("environment")
		body["environment"] = v
	}
	return body, nil
}
