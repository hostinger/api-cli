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

var AddCmd = &cobra.Command{
	Use:     "add [domain]",
	Short:   "Add DNS record",
	Long:    "Add one DNS record to the selected domain.\n\nThis endpoint only adds. Other values with the same name and type (for example SPF and verification\n`TXT` records at `@`) are kept. `name` may be `@`, a subdomain such as `www`, or the full name\n(`www.example.com`), in any letter case.\n\nAll values with the same name and type share one TTL: `ttl`, when given, changes it for all of them;\nwhen omitted, the existing TTL is kept (a new name and type gets the default TTL for its type).\n\nAdding a mail record (`MX`, or an SPF or DKIM `TXT`) to a domain without real mail records also removes\nthe placeholder anti-spoofing records Hostinger adds to such domains (a null `MX` and a reject-all SPF\nand DMARC), because they would block the new mail setup.\n\nThe domain must have a DNS zone at Hostinger. If it has none, for example because its DNS is hosted\nby another provider, the response is `404` and nothing changes.\n\nTo change one existing value, use the update one DNS record endpoint. To remove one, use the\ndelete DNS records endpoint with `content`.\n\nUse this endpoint to add a record such as a verification `TXT`, an `MX` or a subdomain `A` record.\n\nThe domain can be given as [domain] or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link` when that website's domain belongs to the account, default_domain in the config file, or a prompt when run in a terminal.",
	Example: "  hostinger dns records add mydomain.tld --content google-site-verification=abc123 --name @ --type TXT",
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
		body, err := addBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().DNSAddDNSRecordV1WithBodyWithResponse(ctx, domain, "application/json", bytes.NewReader(payload))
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
	utils.RegisterScopedArgs(AddCmd, 1, utils.StringArg("domain"))
	AddCmd.Flags().StringP("content", "", "", "Value of the record to add, e.g. an IP address for `A` or the text for `TXT`")
	AddCmd.Flags().StringP("name", "", "", "Name of the record: `@` for the domain itself, or a subdomain such as `www`. The full name (`www.example.com`) also works")
	AddCmd.Flags().IntP("ttl", "", 0, "TTL (Time-To-Live) in seconds for every value of this name and type. Kept when omitted")
	AddCmd.Flags().StringP("type", "", "", "Type of the record (one of: A, AAAA, CNAME, ALIAS, MX, TXT, NS, SOA, SRV, CAA)")
	AddCmd.MarkFlagRequired("content")
	AddCmd.MarkFlagRequired("name")
	AddCmd.MarkFlagRequired("type")
	AddCmd.RegisterFlagCompletionFunc("content", cobra.NoFileCompletions)
	AddCmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)
	AddCmd.RegisterFlagCompletionFunc("ttl", cobra.NoFileCompletions)
	AddCmd.RegisterFlagCompletionFunc("type", cobra.FixedCompletions([]cobra.Completion{"A", "AAAA", "CNAME", "ALIAS", "MX", "TXT", "NS", "SOA", "SRV", "CAA"}, cobra.ShellCompDirectiveNoFileComp))
}

func addBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	contentVal, _ := cmd.Flags().GetString("content")
	body["content"] = contentVal
	nameVal, _ := cmd.Flags().GetString("name")
	body["name"] = nameVal
	if cmd.Flags().Changed("ttl") {
		v, _ := cmd.Flags().GetInt("ttl")
		body["ttl"] = v
	}
	typeVal, _ := cmd.Flags().GetString("type")
	body["type"] = typeVal
	return body, nil
}
