package applications

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "applications",
	Short: "Applications commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(ContainersCmd)
	GroupCmd.AddCommand(DeleteCmd)
	GroupCmd.AddCommand(DeployCmd)
	GroupCmd.AddCommand(ListCmd)
	GroupCmd.AddCommand(LogsCmd)
	GroupCmd.AddCommand(RestartCmd)
	GroupCmd.AddCommand(RunActionCmd)
	GroupCmd.AddCommand(SaveSettingsCmd)
	GroupCmd.AddCommand(SettingsCmd)
	GroupCmd.AddCommand(StartCmd)
	GroupCmd.AddCommand(StopCmd)
	GroupCmd.AddCommand(UpdateCmd)
}
