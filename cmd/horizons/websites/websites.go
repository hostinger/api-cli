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
	GroupCmd.AddCommand(BuildTaskCmd)
	GroupCmd.AddCommand(CloneCmd)
	GroupCmd.AddCommand(CreateCmd)
	GroupCmd.AddCommand(DownloadCmd)
	GroupCmd.AddCommand(EditCmd)
	GroupCmd.AddCommand(GetCmd)
	GroupCmd.AddCommand(ListCmd)
	GroupCmd.AddCommand(ListBackupsCmd)
	GroupCmd.AddCommand(PublishCmd)
	GroupCmd.AddCommand(StartDownloadCmd)
}
