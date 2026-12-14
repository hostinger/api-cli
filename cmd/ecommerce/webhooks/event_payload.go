package webhooks

import (
	"context"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var EventPayloadCmd = &cobra.Command{
	Use:               "event-payload <store_id> <event_id>",
	Short:             "Get an ecommerce webhook event payload",
	Long:              "Return the full event envelope captured when the event happened, byte for byte as stored. For a truncated\ndelivery this is the full payload its pointer refers to. Never rebuilt from current product or order\nstate. Payloads are kept for 30 days after the event; reading does not extend that. 404\nwebhook_event_not_found. 410 webhook_payload_expired: the 30-day retention has ended. 503\nwebhook_payload_unavailable: retry later. Errors return the upstream code in `message`, as\n`[Ecommerce:<code>] <reason>`.",
	Example:           "  hostinger ecommerce webhooks event-payload store_01J8Z5F8W9K8M4A7B3C2D1E0FG msg_01J8Z5F8W9K8M4A7B3C2D1E0FG",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().EcommerceGetAnEcommerceWebhookEventPayloadV1WithResponse(ctx, args[0], args[1])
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
	utils.RegisterArgs(EventPayloadCmd, utils.StringArg("store_id"), utils.StringArg("event_id"))
}
