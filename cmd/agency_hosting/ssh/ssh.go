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
	GroupCmd.AddCommand(AddWebsiteKeyCmd)
	GroupCmd.AddCommand(DeleteWebsiteKeyCmd)
	GroupCmd.AddCommand(DisableWebsitePasswordCmd)
	GroupCmd.AddCommand(EnableWebsitePasswordCmd)
	GroupCmd.AddCommand(ListWebsiteKeysCmd)
	GroupCmd.AddCommand(SetWebsiteRemoteAccessCmd)
}
