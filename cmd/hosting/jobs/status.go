package jobs

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var StatusCmd = &cobra.Command{
	Use:               "status <job_id>",
	Short:             "Get job status",
	Long:              "Get the status of a queued operation by its `job_id`. An endpoint that queues an\noperation, such as `Update WordPress core` or `Toggle maintenance mode`, returns the\n`job_id` in its 202 response, or in its 409 response when the same operation is already\nqueued or running.\n\n`status` moves from `queued` to `running`, then ends as `succeeded` or `failed`. Poll\nevery few seconds until it is `succeeded` or `failed`. A `failed` job carries the reason\nin `error.message`.\n\nThe status stays available for a limited time after the operation finishes. After that,\nand for an unknown job ID, the endpoint returns 404.",
	Example:           "  hostinger hosting jobs status 01920f3e-7c4b-7a1e-9f3d-2b6c8e4a1d57",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingGetJobStatusV1WithResponse(ctx, uuid.MustParse(args[0]))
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
	utils.RegisterArgs(StatusCmd, utils.UUIDArg("job_id"))
}
