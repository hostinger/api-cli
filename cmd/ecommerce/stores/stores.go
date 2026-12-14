package stores

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "stores",
	Short: "Stores commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(CreateCmd)
	GroupCmd.AddCommand(DeleteCmd)
	GroupCmd.AddCommand(ListCmd)
	GroupCmd.AddCommand(MetadataCmd)
	GroupCmd.AddCommand(QuickLinkSocialProfilesCmd)
	GroupCmd.AddCommand(SetTaxModelCmd)
	GroupCmd.AddCommand(UpdateCmd)
	GroupCmd.AddCommand(UpdateQuickLinkSocialProfilesCmd)
	GroupCmd.AddCommand(UpdateSettingsCmd)
}
