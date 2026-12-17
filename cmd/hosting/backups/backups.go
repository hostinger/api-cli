package backups

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "backups",
	Short: "Backups commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(CreateCmd)
	GroupCmd.AddCommand(ListRequestsCmd)
	GroupCmd.AddCommand(ListRestoresCmd)
	GroupCmd.AddCommand(ListSnapshotsCmd)
	GroupCmd.AddCommand(RestoreDatabaseFromCmd)
	GroupCmd.AddCommand(RestoreFilesFromCmd)
}
