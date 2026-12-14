package stores

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var QuickLinkSocialProfilesCmd = &cobra.Command{
	Use:               "quick-link-social-profiles <store_id>",
	Short:             "Get Quick Link social profiles",
	Long:              "Get the public Facebook, Instagram and TikTok profile URLs shown on the store's Quick Link page.\n`social_profiles` is null when the store has no Quick Link.",
	Example:           "  hostinger ecommerce stores quick-link-social-profiles store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceGetQuickLinkSocialProfilesV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(QuickLinkSocialProfilesCmd, utils.StringArg("store_id"))
}
