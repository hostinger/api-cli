package segments

import (
	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "segments",
	Short: "Segments commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(CountProfileContactsCmd)
	GroupCmd.AddCommand(CreateProfileCmd)
	GroupCmd.AddCommand(DeleteProfileCmd)
	GroupCmd.AddCommand(ListContactsCmd)
	GroupCmd.AddCommand(ListFilterAttributesCmd)
	GroupCmd.AddCommand(ListProfileCmd)
	GroupCmd.AddCommand(ListProfileContactsCmd)
	GroupCmd.AddCommand(PreviewContactsMatchingConditionsCmd)
	GroupCmd.AddCommand(ProfileCmd)
	GroupCmd.AddCommand(UpdateProfileCmd)
}
