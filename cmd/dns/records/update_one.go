package records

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

var UpdateOneCmd = &cobra.Command{
	Use:     "update-one [domain]",
	Short:   "Update one DNS record",
	Long:    "Replace the value of exactly one DNS record of the selected domain.\n\nThe record is found by `name`, `type` and its current value in `content`, and its value is replaced\nwith `new_content`. Every other value with the same name and type is kept. If no record matches,\nnothing changes and the response is `404`. `content` is matched the way the zone records list shows\nit; a trailing dot on `CNAME`, `MX`, `NS` and `SRV` targets and quotes around `TXT` values are optional,\nand names and targets are compared in any letter case (`TXT` text is compared exactly).\n\nIf any value with this name and type is disabled, the response is `409` and nothing changes, because\nwriting the set back would enable it. Change such records with the update DNS records endpoint.\n\nThe record set is read and then written back, which is not atomic: a change made to the same\nname and type in between is overwritten. Do not change the same name and type in parallel.\n\nTo add a value, use the add DNS record endpoint. To remove one, use the delete DNS records endpoint\nwith `content`.\n\nUse this endpoint to change one record, such as an `A` record's IP address or one `TXT` value.\n\nThe domain can be given as [domain] or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link` when that website's domain belongs to the account, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger dns records update-one mydomain.tld --content google-site-verification=abc123 --name @ --new-content google-site-verification=def456 --type TXT",
	ValidArgsFunction: utils.CompleteArgs(&utils.ArgSource{
		Value: "domain",
		Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
			r, err := api.CompletionRequest().DomainsGetDomainListV1WithResponse(ctx)
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		},
	}),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		domain, args, err := site.ResolveDomain(cmd, args, 0, "dns")
		if err != nil {
			return api.CommandError(err)
		}
		if err := utils.EnumCheck(cmd, "type", []string{"A", "AAAA", "CNAME", "ALIAS", "MX", "TXT", "NS", "SOA", "SRV", "CAA"}); err != nil {
			return err
		}
		body, err := updateOneBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().DNSUpdateOneDNSRecordV1WithBodyWithResponse(ctx, domain, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(UpdateOneCmd, 1, utils.StringArg("domain"))
	UpdateOneCmd.Flags().StringP("content", "", "", "Current value of the one record to change, as returned by the zone records list")
	UpdateOneCmd.Flags().StringP("name", "", "", "Name of the record: `@` for the domain itself, or a subdomain such as `www`")
	UpdateOneCmd.Flags().StringP("new-content", "", "", "Value that replaces `content`")
	UpdateOneCmd.Flags().IntP("ttl", "", 0, "TTL (Time-To-Live) in seconds for every value of this name and type. Kept when omitted")
	UpdateOneCmd.Flags().StringP("type", "", "", "Type of the record (one of: A, AAAA, CNAME, ALIAS, MX, TXT, NS, SOA, SRV, CAA)")
	UpdateOneCmd.MarkFlagRequired("content")
	UpdateOneCmd.MarkFlagRequired("name")
	UpdateOneCmd.MarkFlagRequired("new-content")
	UpdateOneCmd.MarkFlagRequired("type")
	UpdateOneCmd.RegisterFlagCompletionFunc("content", cobra.NoFileCompletions)
	UpdateOneCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	UpdateOneCmd.RegisterFlagCompletionFunc("new-content", cobra.NoFileCompletions)
	UpdateOneCmd.RegisterFlagCompletionFunc("ttl", cobra.NoFileCompletions)
	UpdateOneCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"A", "AAAA", "CNAME", "ALIAS", "MX", "TXT", "NS", "SOA", "SRV", "CAA"}, cobra.ShellCompDirectiveNoFileComp))
}

func updateOneBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	contentVal, _ := cmd.Flags().GetString("content")
	body["content"] = contentVal
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	newContentVal, _ := cmd.Flags().GetString("new-content")
	body["new_content"] = newContentVal
	if cmd.Flags().Changed("ttl") {
		v, _ := cmd.Flags().GetInt("ttl")
		body["ttl"] = v
	}
	typeVal, _ := cmd.Flags().GetString("type")
	body["type"] = typeVal
	return body, nil
}
