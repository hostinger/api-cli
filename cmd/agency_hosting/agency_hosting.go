package agency_hosting

import (
	"github.com/hostinger/api-cli/cmd/agency_hosting/cache"
	"github.com/hostinger/api-cli/cmd/agency_hosting/cron_jobs"
	"github.com/hostinger/api-cli/cmd/agency_hosting/databases"
	"github.com/hostinger/api-cli/cmd/agency_hosting/datacenters"
	"github.com/hostinger/api-cli/cmd/agency_hosting/domains"
	"github.com/hostinger/api-cli/cmd/agency_hosting/files"
	"github.com/hostinger/api-cli/cmd/agency_hosting/metrics"
	"github.com/hostinger/api-cli/cmd/agency_hosting/orders"
	"github.com/hostinger/api-cli/cmd/agency_hosting/php"
	"github.com/hostinger/api-cli/cmd/agency_hosting/ssh"
	"github.com/hostinger/api-cli/cmd/agency_hosting/ssl"
	"github.com/hostinger/api-cli/cmd/agency_hosting/website_setups"
	"github.com/hostinger/api-cli/cmd/agency_hosting/websites"
	"github.com/hostinger/api-cli/cmd/agency_hosting/wordpress"

	"github.com/hostinger/api-cli/utils"
	"github.com/spf13/cobra"
)

var GroupCmd = &cobra.Command{
	Use:   "agency-hosting",
	Short: "Agency Hosting commands",
	Args:  cobra.ArbitraryArgs,
	RunE:  utils.GroupRunE,
}

func init() {
	GroupCmd.AddCommand(cache.GroupCmd)
	GroupCmd.AddCommand(cron_jobs.GroupCmd)
	GroupCmd.AddCommand(databases.GroupCmd)
	GroupCmd.AddCommand(datacenters.GroupCmd)
	GroupCmd.AddCommand(domains.GroupCmd)
	GroupCmd.AddCommand(files.GroupCmd)
	GroupCmd.AddCommand(metrics.GroupCmd)
	GroupCmd.AddCommand(orders.GroupCmd)
	GroupCmd.AddCommand(php.GroupCmd)
	GroupCmd.AddCommand(ssh.GroupCmd)
	GroupCmd.AddCommand(ssl.GroupCmd)
	GroupCmd.AddCommand(website_setups.GroupCmd)
	GroupCmd.AddCommand(websites.GroupCmd)
	GroupCmd.AddCommand(wordpress.GroupCmd)
}
