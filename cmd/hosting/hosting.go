package hosting

import (
	"github.com/hostinger/api-cli/cmd/hosting/backups"
	"github.com/hostinger/api-cli/cmd/hosting/cache"
	"github.com/hostinger/api-cli/cmd/hosting/cdn"
	"github.com/hostinger/api-cli/cmd/hosting/cron_jobs"
	"github.com/hostinger/api-cli/cmd/hosting/databases"
	"github.com/hostinger/api-cli/cmd/hosting/datacenters"
	"github.com/hostinger/api-cli/cmd/hosting/domains"
	"github.com/hostinger/api-cli/cmd/hosting/files"
	"github.com/hostinger/api-cli/cmd/hosting/git"
	"github.com/hostinger/api-cli/cmd/hosting/headless"
	"github.com/hostinger/api-cli/cmd/hosting/jobs"
	"github.com/hostinger/api-cli/cmd/hosting/malware"
	"github.com/hostinger/api-cli/cmd/hosting/nodejs"
	"github.com/hostinger/api-cli/cmd/hosting/orders"
	"github.com/hostinger/api-cli/cmd/hosting/php"
	"github.com/hostinger/api-cli/cmd/hosting/pocketbase"
	"github.com/hostinger/api-cli/cmd/hosting/redirects"
	"github.com/hostinger/api-cli/cmd/hosting/service_notices"
	"github.com/hostinger/api-cli/cmd/hosting/ssh"
	"github.com/hostinger/api-cli/cmd/hosting/ssl"
	"github.com/hostinger/api-cli/cmd/hosting/websites"

	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "hosting",
	Short: "Hosting commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(backups.GroupCmd)
	GroupCmd.AddCommand(cache.GroupCmd)
	GroupCmd.AddCommand(cdn.GroupCmd)
	GroupCmd.AddCommand(cron_jobs.GroupCmd)
	GroupCmd.AddCommand(databases.GroupCmd)
	GroupCmd.AddCommand(datacenters.GroupCmd)
	GroupCmd.AddCommand(domains.GroupCmd)
	GroupCmd.AddCommand(files.GroupCmd)
	GroupCmd.AddCommand(git.GroupCmd)
	GroupCmd.AddCommand(headless.GroupCmd)
	GroupCmd.AddCommand(jobs.GroupCmd)
	GroupCmd.AddCommand(malware.GroupCmd)
	GroupCmd.AddCommand(nodejs.GroupCmd)
	GroupCmd.AddCommand(orders.GroupCmd)
	GroupCmd.AddCommand(php.GroupCmd)
	GroupCmd.AddCommand(pocketbase.GroupCmd)
	GroupCmd.AddCommand(redirects.GroupCmd)
	GroupCmd.AddCommand(service_notices.GroupCmd)
	GroupCmd.AddCommand(ssh.GroupCmd)
	GroupCmd.AddCommand(ssl.GroupCmd)
	GroupCmd.AddCommand(websites.GroupCmd)
}
