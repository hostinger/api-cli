package websites

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "websites",
	Short: "Websites commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(CreateCmd)
	GroupCmd.AddCommand(CreateDeprecatedCmd)
	GroupCmd.AddCommand(DeleteCmd)
	GroupCmd.AddCommand(DeployStaticSiteArchiveCmd)
	GroupCmd.AddCommand(DeployStaticSiteArchiveDeprecatedCmd)
	GroupCmd.AddCommand(ErrorLogsCmd)
	GroupCmd.AddCommand(GenerateImagesCmd)
	GroupCmd.AddCommand(ImageGenerationResultCmd)
	GroupCmd.AddCommand(ListCmd)
	GroupCmd.AddCommand(ListSetupsCmd)
}
