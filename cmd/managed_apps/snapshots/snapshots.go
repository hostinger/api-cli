package snapshots

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "snapshots",
	Short: "Snapshots commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(DeleteVirtualMachineCmd)
	GroupCmd.AddCommand(RestoreVirtualMachineCmd)
	GroupCmd.AddCommand(TakeVirtualMachineCmd)
	GroupCmd.AddCommand(VirtualMachineCmd)
}
