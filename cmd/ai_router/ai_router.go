package ai_router

import (
	"github.com/hostinger/api-cli/cmd/ai_router/api_keys"

	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "ai-router",
	Short: "AI Router commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(api_keys.GroupCmd)
}
