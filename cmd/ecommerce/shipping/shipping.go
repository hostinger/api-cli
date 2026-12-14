package shipping

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "shipping",
	Short: "Shipping commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(CreateRateCmd)
	GroupCmd.AddCommand(CreateZoneCmd)
	GroupCmd.AddCommand(DeleteRateCmd)
	GroupCmd.AddCommand(DeleteZoneCmd)
	GroupCmd.AddCommand(ListProvidersCmd)
	GroupCmd.AddCommand(ListZonesCmd)
	GroupCmd.AddCommand(SetStoreCmd)
	GroupCmd.AddCommand(UpdateRateCmd)
	GroupCmd.AddCommand(UpdateZoneCmd)
}
