package websites

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/site"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GenerateImagesCmd = &cobra.Command{
	Use:     "generate-images [domain]",
	Short:   "Generate website images",
	Long:    "Start generating one or more images from a prompt and an image type with the Hostinger\nAI image generator, for any website of the hosting account, whatever its type. WordPress\ndoes not need to be installed on the website. Use it to get original images for a website\nyou are building.\n\nThe generation runs asynchronously: the response is returned right away with\n`status: in-progress` and a `generation_id`. Poll\nGET /api/hosting/v1/accounts/{username}/websites/{domain}/content/generations/{generation_id}\nevery few seconds until `status` is `completed` or `failed`.\n\nA completed generation returns temporary image URLs together with the time they expire;\ndownload the images before then. Images are returned at exactly the requested size.\nLogos are transparent images cropped to the mark and ignore the requested size. The\nresult gives the real `width` and `height` of each image.\n\nOnly one image generation can run per website at a time. A request sent while one is\nrunning returns 409 and starts nothing. The 409 does not include the ID of the running\ngeneration: if you have its `generation_id`, keep polling it; if you do not, wait for it\nto finish (up to a few minutes) and then send the request again. Do not retry a 409 right\naway. To get several images of the same kind, set `num_of_images` instead of sending\nseveral requests.\n\nStarting a generation is limited to 10 requests per minute; above that the endpoint\nreturns 429. Polling the result does not count towards this limit.\n\nProvide the hosting account username and the website domain in the path. Both can be\nobtained from GET /api/hosting/v1/websites (the `username` and `domain` fields). A domain\nthat is not a website of that account returns 404.\n\nThe website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger hosting websites generate-images mydomain.tld --image-type hero --prompt 'A cozy artisan bakery interior at sunrise with fresh bread on wooden shelves'",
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
		username, domain, args, err := site.Resolve(cmd, args, 0)
		if err != nil {
			return api.CommandError(err)
		}
		if err := utils.EnumCheck(cmd, "image-type", []string{"hero", "background", "inline", "gallery", "product", "logo"}); err != nil {
			return err
		}
		body, err := generateImagesBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingGenerateWebsiteImagesV1WithBodyWithResponse(ctx, username, domain, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(GenerateImagesCmd, 2, utils.StringArg("username"), utils.StringArg("domain"))
	GenerateImagesCmd.Flags().StringP("color-guidance", "", "", "Colour direction for the logo type only. It is not rendered as text.")
	GenerateImagesCmd.Flags().IntP("height", "", 0, "Output height in pixels. Defaults per image type and is ignored for the logo type.")
	GenerateImagesCmd.Flags().StringP("image-type", "", "", "Kind of image to generate. It sets the default size and cropping. (one of: hero, background, inline, gallery, product, logo)")
	GenerateImagesCmd.Flags().IntP("num-of-images", "", 1, "How many images to generate")
	GenerateImagesCmd.Flags().StringP("prompt", "", "", "What the image should show. For the logo type, the wordmark and mark to render.")
	GenerateImagesCmd.Flags().StringP("style", "", "", "Style tokens appended to photographic prompts. Ignored for the logo type.")
	GenerateImagesCmd.Flags().IntP("width", "", 0, "Output width in pixels. Defaults per image type and is ignored for the logo type.")
	GenerateImagesCmd.MarkFlagRequired("image-type")
	GenerateImagesCmd.MarkFlagRequired("prompt")
	GenerateImagesCmd.RegisterFlagCompletionFunc("color-guidance", cobra.NoFileCompletions)
	GenerateImagesCmd.RegisterFlagCompletionFunc("height", cobra.NoFileCompletions)
	GenerateImagesCmd.RegisterFlagCompletionFunc("image-type", cobra.FixedCompletions([]cobra.Completion{"hero", "background", "inline", "gallery", "product", "logo"}, cobra.ShellCompDirectiveNoFileComp))
	GenerateImagesCmd.RegisterFlagCompletionFunc("num-of-images", cobra.NoFileCompletions)
	GenerateImagesCmd.RegisterFlagCompletionFunc("prompt", cobra.NoFileCompletions)
	GenerateImagesCmd.RegisterFlagCompletionFunc("style", cobra.NoFileCompletions)
	GenerateImagesCmd.RegisterFlagCompletionFunc("width", cobra.NoFileCompletions)
}

func generateImagesBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("color-guidance") {
		v, _ := cmd.Flags().GetString("color-guidance")
		body["color_guidance"] = v
	}
	if cmd.Flags().Changed("height") {
		v, _ := cmd.Flags().GetInt("height")
		body["height"] = v
	}
	imageTypeVal, _ := cmd.Flags().GetString("image-type")
	body["image_type"] = imageTypeVal
	if cmd.Flags().Changed("num-of-images") {
		v, _ := cmd.Flags().GetInt("num-of-images")
		body["num_of_images"] = v
	}
	promptVal, _ := cmd.Flags().GetString("prompt")
	body["prompt"] = promptVal
	if cmd.Flags().Changed("style") {
		v, _ := cmd.Flags().GetString("style")
		body["style"] = v
	}
	if cmd.Flags().Changed("width") {
		v, _ := cmd.Flags().GetInt("width")
		body["width"] = v
	}
	return body, nil
}
