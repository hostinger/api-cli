package firewalls

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "firewalls",
	Short: "Firewalls commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(ActivateOnVirtualMachineCmd)
	GroupCmd.AddCommand(AddRuleCmd)
	GroupCmd.AddCommand(CreateCmd)
	GroupCmd.AddCommand(DeactivateOnVirtualMachineCmd)
	GroupCmd.AddCommand(EditRuleCmd)
	GroupCmd.AddCommand(ListCmd)
	GroupCmd.AddCommand(RemoveCmd)
	GroupCmd.AddCommand(RemoveRuleCmd)
	GroupCmd.AddCommand(RenameCmd)
	GroupCmd.AddCommand(SyncCmd)
}
