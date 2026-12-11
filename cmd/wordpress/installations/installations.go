package installations

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "installations",
	Short: "Installations commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(CheckIfAreValidCmd)
	GroupCmd.AddCommand(DeleteCmd)
	GroupCmd.AddCommand(DeleteDeprecatedCmd)
	GroupCmd.AddCommand(DetectCmd)
	GroupCmd.AddCommand(ImportWebsiteCmd)
	GroupCmd.AddCommand(InstallCmd)
	GroupCmd.AddCommand(JwtTokenCmd)
	GroupCmd.AddCommand(ListCmd)
	GroupCmd.AddCommand(ListCoreUpdatesCmd)
	GroupCmd.AddCommand(ResetSiteUrlCmd)
	GroupCmd.AddCommand(ShowCoreVersionCmd)
	GroupCmd.AddCommand(ShowSiteUrlCmd)
	GroupCmd.AddCommand(UpdateCoreCmd)
}
