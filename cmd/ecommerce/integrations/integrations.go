package integrations

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "integrations",
	Short: "Integrations commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(DisconnectPrintfulCmd)
	GroupCmd.AddCommand(ListPrintfulProductSuggestionsCmd)
	GroupCmd.AddCommand(PrintfulConnectionCmd)
	GroupCmd.AddCommand(SyncProductsFromPrintfulCmd)
}
