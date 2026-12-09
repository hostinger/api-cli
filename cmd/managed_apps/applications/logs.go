package applications

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var LogsCmd = &cobra.Command{
	Use:     "logs <virtual-machine-id> <project-name>",
	Short:   "Get application logs",
	Long:    "Read the last 300 log lines of every container of an installed app, grouped by container and oldest first.\nWhen the logs are too large, a container keeps only its most recent lines behind a truncation notice;\nwhen Docker could not read them, an `[error]` item says why.\nThe virtual machine must be running.\n\nUse this endpoint to find out why an app does not start or misbehaves.",
	Example: "  hostinger managed-apps applications logs 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f openclaw-x7k2",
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
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsGetApplicationLogsV1WithResponse(ctx, uuid.MustParse(args[0]), args[1])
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
	utils.RegisterArgs(LogsCmd, utils.UUIDArg("virtual-machine-id"), utils.StringArg("project-name"))
}
