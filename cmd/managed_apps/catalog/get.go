package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GetCmd = &cobra.Command{
	Use:     "get <virtual-machine-id> <catalog-application-id>",
	Short:   "Get catalog app",
	Long:    "Retrieve a catalog app with the variables its .env takes. Each variable's `default` is the value generated\nfor this virtual machine, such as a fresh access key, or the catalog default.\n\nUse this endpoint to see which variables an app needs before deploying it.",
	Example: "  hostinger managed-apps catalog get 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 6",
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
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsGetCatalogAppV1WithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(args[1]))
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
	utils.RegisterArgs(GetCmd, utils.UUIDArg("virtual-machine-id"), utils.IntArg("catalog-application-id"))
}
