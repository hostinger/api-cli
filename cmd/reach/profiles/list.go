package profiles

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListCmd = &cobra.Command{
	Use:               "list",
	Short:             "List Profiles",
	Long:              "This endpoint returns the client's Reach plans (subscriptions), not profiles. Each plan lists its\nprofiles, from zero up to `limits.profiles_limit`, in its `profiles` array. The plan's `status`\n(`active`, `suspended` or `deleted`) applies to every profile in that plan; profiles have no status\nof their own. To count profiles, add up the lengths of the `profiles` arrays across all plans.\n\nTo add a profile to a plan, use the create profile endpoint with the plan's `resource_id`; to\nrename one, use the rename profile endpoint.",
	Example:           "  hostinger reach profiles list",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachListProfilesV1WithResponse(ctx)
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
	utils.RegisterArgs(ListCmd)
}
