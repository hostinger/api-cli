package ssh

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "ssh",
	Short: "SSH commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(AddKeyCmd)
	GroupCmd.AddCommand(DeleteKeyCmd)
	GroupCmd.AddCommand(DisableCmd)
	GroupCmd.AddCommand(EnableCmd)
	GroupCmd.AddCommand(ListKeysCmd)
	GroupCmd.AddCommand(StatusCmd)
}
