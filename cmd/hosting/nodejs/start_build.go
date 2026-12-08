package nodejs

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

var StartBuildCmd = &cobra.Command{
	Use:     "start-build [domain]",
	Short:   "Start Node.js build",
	Long:    "Start a Node.js build process using files already present on the website's file storage.\n\nWARNING: on success this overwrites the website's existing contents and cannot be\nundone — verify this is intended before calling this endpoint.\n\nWith `source_type` `archive`, `source_options.archive_path` must point to an existing\narchive file on the server (relative to the website document root). Use the\n`Generate Upload URL` endpoint to obtain credentials and upload the archive first. To\nauto-detect build settings from an archive before starting, first call the\n`Get Node.js Build Settings from Archive` endpoint. Send `source_options.message` with a\nshort summary of what changed; it labels the deployment in the website's deployment\nhistory, which otherwise shows only the archive file name.\n\nWith `source_type` `git`, `source_options` carries `owner`, `repository`, `branch` and\n`installation_uuid`. Take the installation from `List Git installations` and the owner and\nrepository from `List Git installation repositories`; the branch is cloned at its current\nhead. The installation must belong to the same customer as the website.\n\nThe returned build `uuid` can be used to poll progress and retrieve logs via\nthe `Get Node.js Build Logs` endpoint.\n\nThe website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --source-options\n    {\n      \"archive_path\": \"example.zip\",\n      \"branch\": \"main\",\n      \"installation_uuid\": \"018f5e2a-1234-7890-abcd-1234567890ab\",\n      \"message\": \"Add contact form and fix mobile navigation\",\n      \"owner\": \"octocat\",\n      \"repository\": \"my-site\"\n    }",
	Example: "  hostinger hosting nodejs start-build mydomain.tld --app-type vite --build-script build --node-version 20 --output-directory dist --root-directory webapp --source-options @source-options.json --source-type archive",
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
		if err := utils.EnumCheck(cmd, "app-type", []string{"create-react-app", "gatsby", "vite", "angular", "react", "vue", "parcel", "next", "nuxt", "nest", "express", "fastify", "astro", "svelte", "svelte-kit", "hono", "react-router", "nitro", "other"}); err != nil {
			return err
		}
		if err := utils.EnumCheck(cmd, "package-manager", []string{"npm", "yarn", "pnpm", "bun"}); err != nil {
			return err
		}
		if err := utils.EnumCheck(cmd, "runtime", []string{"node", "bun"}); err != nil {
			return err
		}
		if err := utils.EnumCheck(cmd, "source-type", []string{"archive", "git"}); err != nil {
			return err
		}
		body, err := startBuildBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().HostingStartNodeJsBuildV1WithBodyWithResponse(ctx, username, domain, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(StartBuildCmd, 2, utils.StringArg("username"), utils.StringArg("domain"))
	StartBuildCmd.Flags().StringP("app-type", "", "", "Node.js application type (one of: create-react-app, gatsby, vite, angular, react, vue, parcel, next, nuxt, nest, express, fastify, astro, svelte, svelte-kit, hono, react-router, nitro, other)")
	StartBuildCmd.Flags().StringP("build-script", "", "", "Build script that will be ran to build the application")
	StartBuildCmd.Flags().StringP("entry-file", "", "", "The main entry point file for the application. It can be JavaScript (`.js`, `.mjs`, `.cjs`) or TypeScript (`.ts`, `.mts`, `.tsx`). A TypeScript entry file needs the `bun` runtime, because Node.js can't reliably run TypeScript.")
	StartBuildCmd.Flags().IntP("node-version", "", 0, "Node.js version (one of: 18, 20, 22, 24)")
	StartBuildCmd.Flags().StringP("output-directory", "", "", "Build output directory relative to the root directory")
	StartBuildCmd.Flags().StringP("package-manager", "", "", "Package manager (one of: npm, yarn, pnpm, bun)")
	StartBuildCmd.Flags().StringP("root-directory", "", "", "Application root directory (where package.json is located) relative to public_html")
	StartBuildCmd.Flags().StringP("runtime", "", "", "JavaScript runtime that runs the application. Install and build steps still use Node.js. Omit it to keep the runtime stored in the build settings (node when none are stored). Use bun for a TypeScript entry file. (one of: node, bun)")
	StartBuildCmd.Flags().StringP("source-options", "", "", "Source-specific options. For `archive` send `archive_path` and a `message` describing the change. For `git` send `owner`, `repository`, `branch` and `installation_uuid`, taken from `List Git installations` and `List Git installation repositories`. (JSON, @file or -; shape in the help above)")
	StartBuildCmd.Flags().StringP("source-type", "", "", "Where the files come from: `archive` (an uploaded archive on the website) or `git` (a branch of a repository reachable through a Git installation). (one of: archive, git)")
	StartBuildCmd.MarkFlagRequired("app-type")
	StartBuildCmd.MarkFlagRequired("build-script")
	StartBuildCmd.MarkFlagRequired("node-version")
	StartBuildCmd.MarkFlagRequired("output-directory")
	StartBuildCmd.MarkFlagRequired("root-directory")
	StartBuildCmd.MarkFlagRequired("source-options")
	StartBuildCmd.MarkFlagRequired("source-type")
	StartBuildCmd.RegisterFlagCompletionFunc("app-type", cobra.FixedCompletions([]cobra.Completion{"create-react-app", "gatsby", "vite", "angular", "react", "vue", "parcel", "next", "nuxt", "nest", "express", "fastify", "astro", "svelte", "svelte-kit", "hono", "react-router", "nitro", "other"}, cobra.ShellCompDirectiveNoFileComp))
	StartBuildCmd.RegisterFlagCompletionFunc("build-script", cobra.NoFileCompletions)
	StartBuildCmd.RegisterFlagCompletionFunc("entry-file", cobra.NoFileCompletions)
	StartBuildCmd.RegisterFlagCompletionFunc("node-version", cobra.FixedCompletions([]cobra.Completion{"18", "20", "22", "24"}, cobra.ShellCompDirectiveNoFileComp))
	StartBuildCmd.RegisterFlagCompletionFunc("output-directory", cobra.NoFileCompletions)
	StartBuildCmd.RegisterFlagCompletionFunc("package-manager", cobra.FixedCompletions([]cobra.Completion{"npm", "yarn", "pnpm", "bun"}, cobra.ShellCompDirectiveNoFileComp))
	StartBuildCmd.RegisterFlagCompletionFunc("root-directory", cobra.NoFileCompletions)
	StartBuildCmd.RegisterFlagCompletionFunc("runtime", cobra.FixedCompletions([]cobra.Completion{"node", "bun"}, cobra.ShellCompDirectiveNoFileComp))
	StartBuildCmd.RegisterFlagCompletionFunc("source-options", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	StartBuildCmd.RegisterFlagCompletionFunc("source-type", cobra.FixedCompletions([]cobra.Completion{"archive", "git"}, cobra.ShellCompDirectiveNoFileComp))
}

func startBuildBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	appTypeVal, _ := cmd.Flags().GetString("app-type")
	body["app_type"] = appTypeVal
	buildScriptVal, _ := cmd.Flags().GetString("build-script")
	body["build_script"] = buildScriptVal
	if cmd.Flags().Changed("entry-file") {
		v, _ := cmd.Flags().GetString("entry-file")
		body["entry_file"] = v
	}
	nodeVersionVal, _ := cmd.Flags().GetInt("node-version")
	body["node_version"] = nodeVersionVal
	outputDirectoryVal, _ := cmd.Flags().GetString("output-directory")
	body["output_directory"] = outputDirectoryVal
	if cmd.Flags().Changed("package-manager") {
		v, _ := cmd.Flags().GetString("package-manager")
		body["package_manager"] = v
	}
	rootDirectoryVal, _ := cmd.Flags().GetString("root-directory")
	body["root_directory"] = rootDirectoryVal
	if cmd.Flags().Changed("runtime") {
		v, _ := cmd.Flags().GetString("runtime")
		body["runtime"] = v
	}
	sourceOptionsVal, _ := cmd.Flags().GetString("source-options")
	sourceOptionsValJSON, err := utils.JSONValue(sourceOptionsVal, "source-options")
	if err != nil {
		return nil, err
	}
	body["source_options"] = sourceOptionsValJSON
	sourceTypeVal, _ := cmd.Flags().GetString("source-type")
	body["source_type"] = sourceTypeVal
	return body, nil
}
