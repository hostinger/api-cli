package orders

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "orders",
	Short: "Orders commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(CancelCmd)
	GroupCmd.AddCommand(CreateDownloadsLinkCmd)
	GroupCmd.AddCommand(EmailInvoiceArchiveCmd)
	GroupCmd.AddCommand(FulfilCmd)
	GroupCmd.AddCommand(ListInvoicesCmd)
	GroupCmd.AddCommand(ListStoreCmd)
	GroupCmd.AddCommand(MarkAsRefundedCmd)
	GroupCmd.AddCommand(ResendDigitalProductsEmailCmd)
	GroupCmd.AddCommand(RetrieveCmd)
	GroupCmd.AddCommand(UpdateTrackingCmd)
}
