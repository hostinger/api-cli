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

var SetupCmd = &cobra.Command{
	Use:     "setup <virtual-machine-id>",
	Short:   "Setup virtual machine",
	Long:    "Set up a new Managed apps virtual machine, one that is waiting for setup, in a data center. With a catalog\napp, the app is deployed once the virtual machine is running, settings the catalog generates are filled in,\nand the time zone comes from the data center.\n\nLeave `catalog_application_id` out to get a virtual machine running Debian 13 with Docker and no app, to use\nover SSH; `environment` is refused without it. A catalog app can be deployed onto it later.\n\nReturns the create action. Follow it with its ID until it reaches `success` or `error`; when an app is\ngiven, the app deploy runs as a second action after it, listed in the virtual machine's actions.",
	Example: "  hostinger managed-apps virtual-machines setup 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --data-center-id 11",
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
		body, err := setupBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsSetupVirtualMachineV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(SetupCmd, utils.UUIDArg("virtual-machine-id"))
	SetupCmd.Flags().IntP("catalog-application-id", "", 0, "Catalog app to deploy once the virtual machine is running. Leave it out for a virtual machine running Debian 13 with Docker and no app; a catalog app can be deployed onto it later")
	SetupCmd.Flags().IntP("data-center-id", "", 0, "Data center to create the virtual machine in")
	SetupCmd.Flags().StringP("environment", "", "", ".env of the app, one KEY=value per line. A setting the catalog generates, such as an access key or the time zone, gets a value when it is left out; a required setting without a value, or a hidden secret copied from Get application settings, is refused. For n8n, N8N_INSTANCE_OWNER_EMAIL and N8N_INSTANCE_OWNER_PASSWORD create the owner account: the password is stored only as a hash, and both settings are removed once the app runs. Only with catalog_application_id")
	SetupCmd.MarkFlagRequired("data-center-id")
	SetupCmd.RegisterFlagCompletionFunc("catalog-application-id", cobra.NoFileCompletions)
	SetupCmd.RegisterFlagCompletionFunc("data-center-id", cobra.NoFileCompletions)
	SetupCmd.RegisterFlagCompletionFunc("environment", cobra.NoFileCompletions)
	utils.RegisterWaitFlags(SetupCmd)
}

func setupBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("catalog-application-id") {
		v, _ := cmd.Flags().GetInt("catalog-application-id")
		body["catalog_application_id"] = v
	}
	dataCenterIdVal, _ := cmd.Flags().GetInt("data-center-id")
	body["data_center_id"] = dataCenterIdVal
	if cmd.Flags().Changed("environment") {
		v, _ := cmd.Flags().GetString("environment")
		body["environment"] = v
	}
	return body, nil
}
