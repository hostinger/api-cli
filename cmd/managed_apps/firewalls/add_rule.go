package firewalls

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/hostinger/api-cli/api"
	"github.com/hostinger/api-cli/output"
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var AddRuleCmd = &cobra.Command{
	Use:     "add-rule <virtual-machine-id> <firewall-id>",
	Short:   "Add firewall rule",
	Long:    "Add an allow rule to a firewall of a Managed apps virtual machine, up to 100 rules. On an enabled firewall the\nrule is not applied until you sync the firewalls.\n\nReturns the firewall with its rules.",
	Example: "  hostinger managed-apps firewalls add-rule 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 3 --protocol TCP --source custom",
	ValidArgsFunction: utils.CompleteArgs(
		&utils.ArgSource{
			Value: "id",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				r, err := api.CompletionRequest().ManagedAppsListVirtualMachinesV1WithResponse(ctx)
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			},
		},
		&utils.ArgSource{
			Value: "id",
			Fetch: func(ctx context.Context, args []string) ([]byte, int, error) {
				a0, err := utils.ParseUUIDArg(args[0])
				if err != nil {
					return nil, 0, err
				}
				r, err := api.CompletionRequest().ManagedAppsListFirewallsV1WithResponse(ctx, a0)
				if err != nil {
					return nil, 0, err
				}
				return r.Body, r.StatusCode(), nil
			},
		},
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "protocol", []string{"TCP", "UDP", "ICMP", "ICMPv6", "GRE", "ESP", "AH", "any", "SSH", "HTTP", "HTTPS", "MySQL", "PostgreSQL"}); err != nil {
			return err
		}
		if err := utils.EnumCheck(cmd, "source", []string{"any", "custom"}); err != nil {
			return err
		}
		body, err := addRuleBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsAddFirewallRuleV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(args[1]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(AddRuleCmd, utils.UUIDArg("virtual-machine-id"), utils.IntArg("firewall-id"))
	AddRuleCmd.Flags().StringP("port", "", "", "`any`, a port (`22`) or a range (`1000:2000`). Required for TCP and UDP; for SSH, HTTP, HTTPS, MySQL and PostgreSQL leave it out or send their port; for other protocols leave it out or send `any`")
	AddRuleCmd.Flags().StringP("protocol", "", "", "SSH, HTTP, HTTPS, MySQL and PostgreSQL are stored by name with their port and applied as TCP (one of: TCP, UDP, ICMP, ICMPv6, GRE, ESP, AH, any, SSH, HTTP, HTTPS, MySQL, PostgreSQL)")
	AddRuleCmd.Flags().StringP("source", "", "", "(one of: any, custom)")
	AddRuleCmd.Flags().StringP("source-detail", "", "", "IPv4 or IPv6 address or CIDR, required when `source` is `custom`; ICMP takes IPv4 only, ICMPv6 IPv6 only")
	AddRuleCmd.MarkFlagRequired("protocol")
	AddRuleCmd.MarkFlagRequired("source")
	AddRuleCmd.RegisterFlagCompletionFunc("port", cobra.NoFileCompletions)
	AddRuleCmd.RegisterFlagCompletionFunc("protocol", cobra.FixedCompletions([]cobra.Completion{"TCP", "UDP", "ICMP", "ICMPv6", "GRE", "ESP", "AH", "any", "SSH", "HTTP", "HTTPS", "MySQL", "PostgreSQL"}, cobra.ShellCompDirectiveNoFileComp))
	AddRuleCmd.RegisterFlagCompletionFunc("source", cobra.FixedCompletions([]cobra.Completion{"any", "custom"}, cobra.ShellCompDirectiveNoFileComp))
	AddRuleCmd.RegisterFlagCompletionFunc("source-detail", cobra.NoFileCompletions)
}

func addRuleBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("port") {
		v, _ := cmd.Flags().GetString("port")
		body["port"] = v
	}
	protocolVal, _ := cmd.Flags().GetString("protocol")
	body["protocol"] = protocolVal
	sourceVal, _ := cmd.Flags().GetString("source")
	body["source"] = sourceVal
	if cmd.Flags().Changed("source-detail") {
		v, _ := cmd.Flags().GetString("source-detail")
		body["source_detail"] = v
	}
	return body, nil
}
