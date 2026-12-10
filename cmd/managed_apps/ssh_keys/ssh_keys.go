package ssh_keys

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "ssh-keys",
	Short: "SSH keys commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(AddToVirtualMachineCmd)
	GroupCmd.AddCommand(ListOnVirtualMachineCmd)
	GroupCmd.AddCommand(RemoveFromVirtualMachineCmd)
}
