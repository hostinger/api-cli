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

var DeployCmd = &cobra.Command{
	Use:     "deploy <virtual-machine-id> <catalog-application-id>",
	Short:   "Deploy application",
	Long:    "Deploy a catalog app on a Managed apps virtual machine that has no app,\nor redeploy the installed app with a new .env.\nA virtual machine runs one app, so do not deploy a different app next to the installed one:\nto switch apps, change the virtual machine's app instead.\nA redeploy keeps the docker-compose.yaml on the virtual machine. Settings the catalog generates\nget a new value when left out, so send the full current .env on a redeploy. A hidden secret line sent\nback exactly as Get application settings returned it keeps its current value on a redeploy and is\nrefused on a new install.\n\nFollow the returned action ID until it reaches `success` or `error`.",
	Example: "  hostinger managed-apps applications deploy 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 6",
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
		nil,
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := deployBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsDeployApplicationV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(args[1]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(DeployCmd, utils.UUIDArg("virtual-machine-id"), utils.IntArg("catalog-application-id"))
	DeployCmd.Flags().StringP("environment", "", "", ".env of the app, one KEY=value per line. A setting the catalog generates, such as an access key or the time zone, gets a value when it is left out; a required setting without a value is refused. For n8n, N8N_INSTANCE_OWNER_EMAIL and N8N_INSTANCE_OWNER_PASSWORD set the owner account: the password is stored only as a hash, and both settings are removed once the app runs")
	DeployCmd.RegisterFlagCompletionFunc("environment", cobra.NoFileCompletions)
	utils.RegisterWaitFlags(DeployCmd)
}

func deployBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("environment") {
		v, _ := cmd.Flags().GetString("environment")
		body["environment"] = v
	}
	return body, nil
}
