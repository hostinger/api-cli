package websites

import (
	"context"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var ImageGenerationResultCmd = &cobra.Command{
	Use:     "image-generation-result [domain] <generation_id>",
	Short:   "Get website image generation result",
	Long:    "Get the state and result of an AI image generation started for a website of the hosting\naccount with\nPOST /api/hosting/v1/accounts/{username}/websites/{domain}/content/images/generate.\nIt works for any website of the account, with or without WordPress.\n\nWhile the generation is still running only `status: in-progress` is returned and `result`\nis `null`; poll every few seconds. Once `completed`, `result` holds temporary image URLs\ntogether with the time they expire, so download the images before then. Each image comes\nwith its real `width` and `height`; only a logo's differ from the requested size. A `failed`\ngeneration has no `result`; start a new one. Unknown or expired generation IDs return\n404: a result is kept for about 10 minutes after the generation finishes. Polling is not\nsubject to the 10 requests per minute limit of starting a generation.\n\nUse the same hosting account username and website domain the generation was started\nwith.\n\nThe website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting websites image-generation-result mydomain.tld 9d4f8a1e-2b3c-4d5e-8f6a-7b8c9d0e1f2a",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "domain",
		Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
			r, err := api.CompletionRequest().HostingListWebsitesV1WithResponse(ctx, nil)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		},
	}),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		username, domain, args, err := site.Resolve(cmd, args, 1)
		if err != nil {
			return api.CommandError(err)
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingGetWebsiteImageGenerationResultV1WithResponse(ctx, username, domain, uuid.MustParse(args[0]))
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
	utils.RegisterScopedArgs(ImageGenerationResultCmd, 2, utils.StringArg("username"), utils.StringArg("domain"), utils.UUIDArg("generation_id"))
}
