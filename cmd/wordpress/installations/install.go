package installations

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

var InstallCmd = &cobra.Command{
	Use:     "install [username]",
	Short:   "Install WordPress",
	Long:    "Install WordPress on an existing website.\n\nThe website must already exist before calling this endpoint. To create a new\nwebsite first, use POST /api/hosting/v1/orders/{order_id}/onboardings\n(`hosting_websites_create`) and poll GET /api/hosting/v1/onboardings\n(`hosting_websites_list-setups`) with the `domain` filter until its `status` is\n`completed`.\n\nSend `type: headless` to turn a headless website (for example one created by\n`hosting_websites_create` with `type: headless_empty`) into a headless WordPress\nwebsite: WordPress is installed into the `cms` directory with the Hostinger headless\nMU plugin and the website is marked as a headless WordPress website. `directory` is\nnot allowed with it. The target website must be an empty headless website\n(`headless_empty`): the headless install rewrites the root `.htaccess`, so any other\nwebsite, including a headless website that already has WordPress or a PocketBase\nbackend, is rejected with 422. To replace a PocketBase backend with WordPress, delete\nit first with `Delete PocketBase backend`.\n\nWhen `overwrite` is false (the default), the target directory (the document root,\n`directory` inside it, or `cms` for `type: headless`) must be empty: a directory\nholding any file other than Hostinger's placeholder `default.php` is rejected with\n422, with the error under `errors.directory`. A directory that does not exist yet\ncounts as empty and is created by the install.\n\nWARNING: `overwrite: true` replaces the directory's existing files, including an\nexisting WordPress site, and cannot be undone. Before sending it, check\nGET /api/hosting/v1/wordpress/installations (`wordpress_installations_list`)\nfiltered by username and domain to make sure nothing there needs to be kept.\n\nThis operation is asynchronous: a successful response only means the install\njob has been queued, not that WordPress is ready. Installation typically\ntakes 1-2 minutes. Poll GET /api/hosting/v1/wordpress/installations\n(`wordpress_installations_list`) filtered by username and domain to track\nprogress. When the installation appears in that list, WordPress is ready.\n\nReturns 422 when the account already uses all the databases its plan allows,\nunless `database.name` is an existing database on the account.\n\nThe hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --credentials\n    {\n      \"email\": \"owner@example.com\",\n      \"login\": \"admin\",\n      \"password\": \"********\"\n    }\n\n  --database\n    {\n      \"name\": \"mydb\",\n      \"password\": \"********\"\n    }",
	Example: "  hostinger wordpress installations install u123456789 --credentials @credentials.json --domain example.com --site-title 'My site'",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "username",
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
		username, args, err := site.ResolveUsername(cmd, args, 0)
		if err != nil {
			return api.CommandError(err)
		}
		if err := utils.EnumCheck(cmd, "auto-updates", []string{"all", "none", "minor"}); err != nil {
			return err
		}
		if err := utils.EnumCheck(cmd, "type", []string{"default", "headless"}); err != nil {
			return err
		}
		body, err := installBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingInstallWordPressV1WithBodyWithResponse(ctx, username, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(InstallCmd, 1, utils.StringArg("username"))
	InstallCmd.Flags().StringP("auto-updates", "", "", "WordPress core auto-update policy (one of: all, none, minor)")
	InstallCmd.Flags().StringP("credentials", "", "", "WordPress admin credentials (JSON, @file or -; shape in the help above)")
	InstallCmd.Flags().StringP("database", "", "", "Optional. If the named database already exists on the account, it is used for this WordPress install. Otherwise a new database is created with this name, or with a generated name when database is omitted or null. A new database gets a random database user and counts toward the plan's database limit. (JSON, @file or -; shape in the help above)")
	InstallCmd.Flags().StringP("directory", "", "", "Installation subdirectory relative to the document root; omit for the root. Not allowed with `type: headless`, which always installs into `cms`.")
	InstallCmd.Flags().StringP("domain", "", "", "Domain of the existing website where WordPress will be installed")
	InstallCmd.Flags().StringP("language", "", "", "WordPress locale. Defaults to en_US when omitted.")
	InstallCmd.Flags().BoolP("overwrite", "", false, "When false (default), installing into a directory that is not empty is rejected with 422. When true, replaces the directory contents, including an existing WordPress site; this cannot be undone.")
	InstallCmd.Flags().StringP("site-title", "", "", "Title of the WordPress site")
	InstallCmd.Flags().StringP("type", "", "", "Installation kind; `default` when omitted. `headless` installs WordPress into the `cms` directory with the Hostinger headless MU plugin and marks the website as a headless WordPress website. Accepted only for an empty headless website, e.g. one created by `POST /api/hosting/v1/orders/{order_id}/onboardings` (`hosting_websites_create`) with `type: headless_empty`; any other website, including a headless website that already has WordPress or a PocketBase backend, is rejected with 422. (one of: default, headless)")
	InstallCmd.Flags().StringP("version", "", "", "WordPress core version to install. If omitted, the latest core version compatible with the account vhost PHP version is selected.")
	InstallCmd.MarkFlagRequired("credentials")
	InstallCmd.MarkFlagRequired("domain")
	InstallCmd.MarkFlagRequired("site-title")
	InstallCmd.RegisterFlagCompletionFunc("auto-updates", cobra.FixedCompletions([]cobra.Completion{"all", "none", "minor"}, cobra.ShellCompDirectiveNoFileComp))
	InstallCmd.RegisterFlagCompletionFunc("credentials", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	InstallCmd.RegisterFlagCompletionFunc("database", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	InstallCmd.RegisterFlagCompletionFunc("directory", cobra.NoFileCompletions)
	InstallCmd.RegisterFlagCompletionFunc("domain", cobra.NoFileCompletions)
	InstallCmd.RegisterFlagCompletionFunc("language", cobra.NoFileCompletions)
	InstallCmd.RegisterFlagCompletionFunc("overwrite", cobra.FixedCompletions([]cobra.Completion{"true", "false"}, cobra.ShellCompDirectiveNoFileComp))
	InstallCmd.RegisterFlagCompletionFunc("site-title", cobra.NoFileCompletions)
	InstallCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"default", "headless"}, cobra.ShellCompDirectiveNoFileComp))
	InstallCmd.RegisterFlagCompletionFunc("version", cobra.NoFileCompletions)
}

func installBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("auto-updates") {
		v, _ := cmd.Flags().GetString("auto-updates")
		body["auto_updates"] = v
	}
	credentialsVal, _ := cmd.Flags().GetString("credentials")
	credentialsValJSON, err := utils.JSONValue(credentialsVal, "credentials")
	if err != nil {
		return nil, err
	}
	body["credentials"] = credentialsValJSON
	if cmd.Flags().Changed("database") {
		databaseVal, _ := cmd.Flags().GetString("database")
		databaseValJSON, err := utils.JSONValue(databaseVal, "database")
		if err != nil {
			return nil, err
		}
		body["database"] = databaseValJSON
	}
	if cmd.Flags().Changed("directory") {
		v, _ := cmd.Flags().GetString("directory")
		body["directory"] = v
	}
	domainVal, _ := cmd.Flags().GetString("domain")
	body["domain"] = domainVal
	if cmd.Flags().Changed("language") {
		v, _ := cmd.Flags().GetString("language")
		body["language"] = v
	}
	if cmd.Flags().Changed("overwrite") {
		v, _ := cmd.Flags().GetBool("overwrite")
		body["overwrite"] = v
	}
	siteTitleVal, _ := cmd.Flags().GetString("site-title")
	body["site_title"] = siteTitleVal
	if cmd.Flags().Changed("type") {
		v, _ := cmd.Flags().GetString("type")
		body["type"] = v
	}
	if cmd.Flags().Changed("version") {
		v, _ := cmd.Flags().GetString("version")
		body["version"] = v
	}
	return body, nil
}
