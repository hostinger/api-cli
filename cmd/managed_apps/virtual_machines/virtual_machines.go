package virtual_machines

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "virtual-machines",
	Short: "Virtual machines commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(GetCmd)
	GroupCmd.AddCommand(ListCmd)
	GroupCmd.AddCommand(MetricsCmd)
	GroupCmd.AddCommand(PowerOnCmd)
	GroupCmd.AddCommand(RecreateInAnotherDataCenterCmd)
	GroupCmd.AddCommand(RecreateWithApplicationCmd)
	GroupCmd.AddCommand(RestartWithoutShutdownCmd)
	GroupCmd.AddCommand(SetRootPasswordCmd)
	GroupCmd.AddCommand(SetupCmd)
}
