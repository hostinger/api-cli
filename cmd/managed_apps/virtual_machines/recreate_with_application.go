package virtual_machines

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

var RecreateWithApplicationCmd = &cobra.Command{
	Use:     "recreate-with-application <virtual-machine-id>",
	Short:   "Recreate virtual machine with application",
	Long:    "Change the app of a Managed apps virtual machine: the virtual machine is wiped, booted again for the\ncatalog app and the app is deployed. The IP addresses and the domain stay; every file, app and the\nsnapshot on the virtual machine are removed and cannot be restored. Also works for the app it already runs.\n\nReturns the recreate action. Follow it with its ID until it reaches `success` or `error`; the app deploy\nruns as a second action after it, listed in the virtual machine's actions.",
	Example: "  hostinger managed-apps virtual-machines recreate-with-application 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --catalog-application-id 6",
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
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := recreateWithApplicationBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		// Last step before the request: every input check has passed. Name
		// the target, which may have come from the link.
		if err := utils.Confirm(cmd, "Recreate virtual machine with application", args); err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsRecreateVirtualMachineWithApplicationV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(RecreateWithApplicationCmd, utils.UUIDArg("virtual-machine-id"))
	RecreateWithApplicationCmd.Flags().IntP("catalog-application-id", "", 0, "Catalog app to deploy on the recreated virtual machine; may be the app it already runs")
	RecreateWithApplicationCmd.Flags().StringP("environment", "", "", ".env of the app, one KEY=value per line. A setting the catalog generates, such as an access key or the time zone, gets a value when it is left out; a required setting without a value, or a hidden secret copied from Get application settings, is refused. For n8n, N8N_INSTANCE_OWNER_EMAIL and N8N_INSTANCE_OWNER_PASSWORD create the owner account: the password is stored only as a hash, and both settings are removed once the app runs")
	RecreateWithApplicationCmd.MarkFlagRequired("catalog-application-id")
	RecreateWithApplicationCmd.RegisterFlagCompletionFunc("catalog-application-id", cobra.NoFileCompletions)
	RecreateWithApplicationCmd.RegisterFlagCompletionFunc("environment", cobra.NoFileCompletions)
	RecreateWithApplicationCmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
	utils.RegisterWaitFlags(RecreateWithApplicationCmd)
}

func recreateWithApplicationBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	catalogApplicationIdVal, _ := cmd.Flags().GetInt("catalog-application-id")
	body["catalog_application_id"] = catalogApplicationIdVal
	if cmd.Flags().Changed("environment") {
		v, _ := cmd.Flags().GetString("environment")
		body["environment"] = v
	}
	return body, nil
}
