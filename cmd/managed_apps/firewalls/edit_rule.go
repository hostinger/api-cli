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

var EditRuleCmd = &cobra.Command{
	Use:     "edit-rule <virtual-machine-id> <firewall-id> <rule-id>",
	Short:   "Edit firewall rule",
	Long:    "Replace a rule of a firewall of a Managed apps virtual machine. On an enabled firewall the change is not\napplied until you sync the firewalls.\n\nReturns the firewall with its rules.",
	Example: "  hostinger managed-apps firewalls edit-rule 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 3 12 --protocol TCP --source custom",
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
		nil,
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		if err := utils.EnumCheck(cmd, "protocol", []string{"TCP", "UDP", "ICMP", "ICMPv6", "GRE", "ESP", "AH", "any", "SSH", "HTTP", "HTTPS", "MySQL", "PostgreSQL"}); err != nil {
			return err
		}
		if err := utils.EnumCheck(cmd, "source", []string{"any", "custom"}); err != nil {
			return err
		}
		body, err := editRuleBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().ManagedAppsEditFirewallRuleV1WithBodyWithResponse(ctx, uuid.MustParse(args[0]), utils.StringToInt(args[1]), utils.StringToInt(args[2]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(EditRuleCmd, utils.UUIDArg("virtual-machine-id"), utils.IntArg("firewall-id"), utils.IntArg("rule-id"))
	EditRuleCmd.Flags().StringP("port", "", "", "`any`, a port (`22`) or a range (`1000:2000`). Required for TCP and UDP; for SSH, HTTP, HTTPS, MySQL and PostgreSQL leave it out or send their port; for other protocols leave it out or send `any`")
	EditRuleCmd.Flags().StringP("protocol", "", "", "SSH, HTTP, HTTPS, MySQL and PostgreSQL are stored by name with their port and applied as TCP (one of: TCP, UDP, ICMP, ICMPv6, GRE, ESP, AH, any, SSH, HTTP, HTTPS, MySQL, PostgreSQL)")
	EditRuleCmd.Flags().StringP("source", "", "", "(one of: any, custom)")
	EditRuleCmd.Flags().StringP("source-detail", "", "", "IPv4 or IPv6 address or CIDR, required when `source` is `custom`; ICMP takes IPv4 only, ICMPv6 IPv6 only")
	EditRuleCmd.MarkFlagRequired("protocol")
	EditRuleCmd.MarkFlagRequired("source")
	EditRuleCmd.RegisterFlagCompletionFunc("port", cobra.NoFileCompletions)
	EditRuleCmd.RegisterFlagCompletionFunc("protocol", cobra.FixedCompletions([]cobra.Completion{"TCP", "UDP", "ICMP", "ICMPv6", "GRE", "ESP", "AH", "any", "SSH", "HTTP", "HTTPS", "MySQL", "PostgreSQL"}, cobra.ShellCompDirectiveNoFileComp))
	EditRuleCmd.RegisterFlagCompletionFunc("source", cobra.FixedCompletions([]cobra.Completion{"any", "custom"}, cobra.ShellCompDirectiveNoFileComp))
	EditRuleCmd.RegisterFlagCompletionFunc("source-detail", cobra.NoFileCompletions)
}

func editRuleBody(cmd *cobra.Command) (map[string]any, error) {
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
