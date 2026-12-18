package forms

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var PublishCmd = &cobra.Command{
	Use:     "publish <profile-uuid> <form-uuid>",
	Short:   "Publish form",
	Long:    "Make the latest saved design of an `active` form the one visitors get.\n\nThe form stays `active` and keeps accepting submissions during the call. A form whose latest design is\nalready published is left as it is. Use it after saving a design with the update form template\noperation while the form is live, or when the form details report `has_unpublished_changes`.\n\nFails with `409` (`FORM_NOT_ACTIVE`) for a `draft` or `paused` form and leaves its status unchanged; to\ntake such a form live, set its status to `active` with the update form operation, which also publishes\nits latest design. Fails with `409` (`FORM_HAS_NO_LATEST_TEMPLATE`) when the form has no saved design,\nand with `422` when the design is incomplete or the popup settings are invalid.",
	Example: "  hostinger reach forms publish 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000",
	ValidArgsFunction: utils.CompleteArgs(
		nil,
		&utils.ArgSource{
			Value: "uuid",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				r, err := api.CompletionRequest().ReachListFormsV1WithResponse(ctx, args[0], nil)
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
			r, err := api.Request().ReachPublishFormV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(PublishCmd, utils.StringArg("profile-uuid"), utils.StringArg("form-uuid"))
}
