package profiles

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "profiles",
	Short: "Profiles commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(ConnectSendingDomainCmd)
	GroupCmd.AddCommand(ConnectedSendingDomainCmd)
	GroupCmd.AddCommand(CreateCmd)
	GroupCmd.AddCommand(DeleteSendingDomainCmd)
	GroupCmd.AddCommand(DomainDnsStatusCmd)
	GroupCmd.AddCommand(ListCmd)
	GroupCmd.AddCommand(ListPlanFeatureAccessCmd)
	GroupCmd.AddCommand(RemainingPlanLimitsCmd)
	GroupCmd.AddCommand(RenameCmd)
	GroupCmd.AddCommand(SendingDomainSpfStatusCmd)
	GroupCmd.AddCommand(SendingDomainVerificationsCmd)
	GroupCmd.AddCommand(SettingsCmd)
	GroupCmd.AddCommand(UpdateSendingDomainCmd)
	GroupCmd.AddCommand(UpdateSettingsCmd)
}
