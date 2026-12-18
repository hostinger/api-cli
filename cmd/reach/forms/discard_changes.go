package forms

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var DiscardChangesCmd = &cobra.Command{
	Use:     "discard-changes <profile-uuid> <form-uuid>",
	Short:   "Discard form changes",
	Long:    "Drop the saved design changes of an `active` form that are not published yet.\n\nVisitors keep getting the published design, and the form details report `has_unpublished_changes` as\nfalse afterwards. The dropped changes cannot be restored.\n\nFails with `409` (`FORM_NOT_ACTIVE`) for a `draft` or `paused` form and leaves its status unchanged, and\nwith `409` (`FORM_WAS_NEVER_PUBLISHED`) when the form has no published design to go back to.",
	Example: "  hostinger reach forms discard-changes 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000",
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
			r, err := api.Request().ReachDiscardFormChangesV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(DiscardChangesCmd, utils.StringArg("profile-uuid"), utils.StringArg("form-uuid"))
}
