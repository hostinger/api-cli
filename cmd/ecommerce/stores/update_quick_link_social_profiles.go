package stores

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var UpdateQuickLinkSocialProfilesCmd = &cobra.Command{
	Use:               "update-quick-link-social-profiles <store_id>",
	Short:             "Update Quick Link social profiles",
	Long:              "Add, change or clear the Facebook, Instagram and TikTok links on the store's Quick Link page. Send a\nfull HTTP or HTTPS profile URL, or null to remove a link; omitted networks keep their links. Returns\nall three saved values. 403: the store has no Quick Link, or delegated access cannot change store\ndetails.",
	Example:           "  hostinger ecommerce stores update-quick-link-social-profiles store_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := updateQuickLinkSocialProfilesBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceUpdateQuickLinkSocialProfilesV1WithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateQuickLinkSocialProfilesCmd, utils.StringArg("store_id"))
	UpdateQuickLinkSocialProfilesCmd.Flags().StringP("facebook", "", "", "Full profile URL, or null to remove the link.")
	UpdateQuickLinkSocialProfilesCmd.Flags().StringP("instagram", "", "", "Full profile URL, or null to remove the link.")
	UpdateQuickLinkSocialProfilesCmd.Flags().StringP("tiktok", "", "", "Full profile URL, or null to remove the link.")
	UpdateQuickLinkSocialProfilesCmd.RegisterFlagCompletionFunc("facebook", cobra.NoFileCompletions)
	UpdateQuickLinkSocialProfilesCmd.RegisterFlagCompletionFunc("instagram", cobra.NoFileCompletions)
	UpdateQuickLinkSocialProfilesCmd.RegisterFlagCompletionFunc("tiktok", cobra.NoFileCompletions)
}

func updateQuickLinkSocialProfilesBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("facebook") {
		v, _ := cmd.Flags().GetString("facebook")
		body["facebook"] = v
	}
	if cmd.Flags().Changed("instagram") {
		v, _ := cmd.Flags().GetString("instagram")
		body["instagram"] = v
	}
	if cmd.Flags().Changed("tiktok") {
		v, _ := cmd.Flags().GetString("tiktok")
		body["tiktok"] = v
	}
	return body, nil
}
