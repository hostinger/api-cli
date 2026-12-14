package taxes

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "taxes",
	Short: "Taxes commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(CreateTaxRegionCmd)
	GroupCmd.AddCommand(DeleteTaxRegionCmd)
	GroupCmd.AddCommand(ListTaxRegionCountriesCmd)
	GroupCmd.AddCommand(ListTaxRegionsCmd)
	GroupCmd.AddCommand(SetTaxRegionRateCmd)
	GroupCmd.AddCommand(UpdateTaxRegionCmd)
}
