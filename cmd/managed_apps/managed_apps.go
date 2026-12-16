package managed_apps

import (
	"github.com/hostinger/api-cli/cmd/managed_apps/actions"
	"github.com/hostinger/api-cli/cmd/managed_apps/applications"
	"github.com/hostinger/api-cli/cmd/managed_apps/backups"
	"github.com/hostinger/api-cli/cmd/managed_apps/catalog"
	"github.com/hostinger/api-cli/cmd/managed_apps/data_centers"
	"github.com/hostinger/api-cli/cmd/managed_apps/firewalls"
	"github.com/hostinger/api-cli/cmd/managed_apps/snapshots"
	"github.com/hostinger/api-cli/cmd/managed_apps/ssh_keys"
	"github.com/hostinger/api-cli/cmd/managed_apps/virtual_machines"

	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "managed-apps",
	Short: "Managed Apps commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(actions.GroupCmd)
	GroupCmd.AddCommand(applications.GroupCmd)
	GroupCmd.AddCommand(backups.GroupCmd)
	GroupCmd.AddCommand(catalog.GroupCmd)
	GroupCmd.AddCommand(data_centers.GroupCmd)
	GroupCmd.AddCommand(firewalls.GroupCmd)
	GroupCmd.AddCommand(snapshots.GroupCmd)
	GroupCmd.AddCommand(ssh_keys.GroupCmd)
	GroupCmd.AddCommand(virtual_machines.GroupCmd)
}
