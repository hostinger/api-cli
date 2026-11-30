package domains

import (
	"github.com/hostinger/api-cli/cmd/domains/availability"
	"github.com/hostinger/api-cli/cmd/domains/folders"
	"github.com/hostinger/api-cli/cmd/domains/forwarding"
	"github.com/hostinger/api-cli/cmd/domains/move"
	"github.com/hostinger/api-cli/cmd/domains/portfolio"
	"github.com/hostinger/api-cli/cmd/domains/transfer"
	"github.com/hostinger/api-cli/cmd/domains/verifications"
	"github.com/hostinger/api-cli/cmd/domains/whois"

	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "domains",
	Short: "Domains commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(availability.GroupCmd)
	GroupCmd.AddCommand(folders.GroupCmd)
	GroupCmd.AddCommand(forwarding.GroupCmd)
	GroupCmd.AddCommand(move.GroupCmd)
	GroupCmd.AddCommand(portfolio.GroupCmd)
	GroupCmd.AddCommand(transfer.GroupCmd)
	GroupCmd.AddCommand(verifications.GroupCmd)
	GroupCmd.AddCommand(whois.GroupCmd)
}
