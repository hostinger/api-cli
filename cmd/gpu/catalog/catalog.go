package catalog

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "catalog",
	Short: "Catalog commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(LlmModelCmd)
	GroupCmd.AddCommand(LlmModelVariantCmd)
	GroupCmd.AddCommand(PoolCmd)
	GroupCmd.AddCommand(PoolInstanceTypesCmd)
	GroupCmd.AddCommand(PoolOsTemplatesCmd)
}
