package profiles

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var SendingDomainSpfStatusCmd = &cobra.Command{
	Use:               "sending-domain-spf-status <profile-uuid>",
	Short:             "Get sending domain SPF status",
	Long:              "Look up the live SPF record of the profile's connected sending domain and explain what is\nwrong with it.\n\nEvery `include` and `redirect` is followed. `is_valid` is `false` whenever `errors` is not\nempty; each error and warning is a machine `code` (for example `spf.multiple_records`,\n`spf.lookup_limit_exceeded`, `spf.include_no_record`) with the `params` needed to explain it,\nsuch as the offending domain. `total_lookups` counts the DNS lookups the record needs against\nthe SPF limit in `lookup_limit`, and `tree` is the expanded record, for pointing at the include\nthat causes a problem.\n\nUse it when the DNS status endpoint reports SPF as not valid, to explain why. The fix itself\nis the suggested SPF value from the DNS status, which replaces the current record. Returns\n`422` (`DOMAIN_NOT_FOUND`) when no domain is connected. Read-only: it changes no DNS record\nand does not check MX, DKIM or DMARC.",
	Example:           "  hostinger reach profiles sending-domain-spf-status 550e8400-e09b-41d4-a716-400055000000",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ReachGetSendingDomainSPFStatusV1WithResponse(ctx, args[0])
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
	utils.RegisterArgs(SendingDomainSpfStatusCmd, utils.StringArg("profile-uuid"))
}
