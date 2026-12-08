package service_notices

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/client"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ListCmd = &cobra.Command{
	Use:               "list",
	Short:             "List service notices",
	Long:              "Returns the restrictions and suspensions on the Web and Cloud hosting plans the authenticated\nclient owns or has full access to. It answers why a website is down, unreachable, suspended or\nshowing a visitor check (captcha), and every parameter is optional.\n\nEach item has a `type`: `recaptcha` (visitors pass a check before the website opens),\n`temporary_block` (requests are answered with HTTP 408 for a while), `ip_drop` (traffic to the\nserver IP is dropped), `database_restriction` (the database's users cannot connect for a while)\nor `suspension` (one website or the whole plan is suspended). `scope` tells what it applies to,\n`is_in_effect` whether it applies right now, and `note` carries the message from Hostinger about\nit; for a suspension it explains the reason when there is a message for it.\n\nItems in effect come first, then the newest. Ended ones are included; suspensions are listed\nfrom November 2026. Use `website_domains` to get what affects the given websites: their own\nitems and the plan-wide ones (whole plan, account, server IP, database).",
	Example:           "  hostinger hosting service-notices list",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		params := listParams(cmd)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingListServiceNoticesV1WithResponse(ctx, params)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		if all, _ := cmd.Flags().GetBool("all"); all {
			call = utils.AllPages(call, func(page int) { params.Page = &page })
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
	ListCmd.Flags().IntP("page", "", 0, "Page number")
	ListCmd.Flags().IntP("per-page", "", 25, "Number of items per page")
	ListCmd.Flags().IntSliceP("order-ids", "", nil, "Only notices of these orders")
	ListCmd.Flags().StringSliceP("types", "", nil, "Only notices of these types (one of: recaptcha, temporary_block, ip_drop, suspension, database_restriction)")
	ListCmd.Flags().StringSliceP("website-domains", "", nil, "Only what affects these websites: the notices on them and every notice of their plans (whole plan, account, server IP and database ones). Exact domains, a leading www. is ignored. At most 10.")
	ListCmd.Flags().BoolP("is-in-effect", "", false, "When true, returns only the notices that apply right now. When false, only the others. When omitted, all.")
	ListCmd.RegisterFlagCompletionFunc("page", cobra.NoFileCompletions)
	ListCmd.RegisterFlagCompletionFunc("per-page", cobra.NoFileCompletions)
	ListCmd.RegisterFlagCompletionFunc("order-ids", cobra.NoFileCompletions)
	ListCmd.RegisterFlagCompletionFunc("types", cobra.FixedCompletions([]cobra.Completion{"recaptcha", "temporary_block", "ip_drop", "suspension", "database_restriction"}, cobra.ShellCompDirectiveNoFileComp))
	ListCmd.RegisterFlagCompletionFunc("website-domains", cobra.NoFileCompletions)
	ListCmd.RegisterFlagCompletionFunc("is-in-effect", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	ListCmd.Flags().Bool("all", false, "Fetch every page and print all items")
	ListCmd.MarkFlagsMutuallyExclusive("all", "page")
}

func listParams(cmd *cobra.Command) *client.HostingListServiceNoticesV1Params {
	params := &client.HostingListServiceNoticesV1Params{}
	if cmd.Flags().Changed("page") {
		v, _ := cmd.Flags().GetInt("page")
		params.Page = &v
	}
	if cmd.Flags().Changed("per-page") {
		v, _ := cmd.Flags().GetInt("per-page")
		params.PerPage = &v
	}
	if cmd.Flags().Changed("order-ids") {
		v, _ := cmd.Flags().GetIntSlice("order-ids")
		params.OrderIds = &v
	}
	if cmd.Flags().Changed("types") {
		v, _ := cmd.Flags().GetStringSlice("types")
		params.Types = &v
	}
	if cmd.Flags().Changed("website-domains") {
		v, _ := cmd.Flags().GetStringSlice("website-domains")
		params.WebsiteDomains = &v
	}
	if cmd.Flags().Changed("is-in-effect") {
		v, _ := cmd.Flags().GetBool("is-in-effect")
		params.IsInEffect = &v
	}
	return params
}
