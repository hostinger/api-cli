## hostinger hosting

Hosting commands

```
hostinger hosting [flags]
```

### Options

```
  -h, --help[=true|false]   help for hosting
```

### Options inherited from parent commands

```
      --config string           Config file (default is $HOME/.hostinger.yaml)
      --domain string           Website domain for commands that act on a website (default: HOSTINGER_DOMAIN, .hostinger/site.json, or default_domain in the config)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --order-id string         Order for commands that act on an order (default: HOSTINGER_ORDER_ID, .hostinger/site.json for hosting, or a prompt)
      --username string         Hosting account for commands that act on an account (default: HOSTINGER_USERNAME, the website from --domain, or .hostinger/site.json)
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger](hostinger.md)	 - Hostinger API Command Line Interface
* [hostinger hosting backups](hostinger_hosting_backups.md)	 - Backups commands
* [hostinger hosting cache](hostinger_hosting_cache.md)	 - Cache commands
* [hostinger hosting cdn](hostinger_hosting_cdn.md)	 - CDN commands
* [hostinger hosting cron-jobs](hostinger_hosting_cron-jobs.md)	 - Cron Jobs commands
* [hostinger hosting databases](hostinger_hosting_databases.md)	 - Databases commands
* [hostinger hosting datacenters](hostinger_hosting_datacenters.md)	 - Datacenters commands
* [hostinger hosting domains](hostinger_hosting_domains.md)	 - Domains commands
* [hostinger hosting files](hostinger_hosting_files.md)	 - Files commands
* [hostinger hosting git](hostinger_hosting_git.md)	 - Git commands
* [hostinger hosting headless](hostinger_hosting_headless.md)	 - Headless commands
* [hostinger hosting jobs](hostinger_hosting_jobs.md)	 - Jobs commands
* [hostinger hosting malware](hostinger_hosting_malware.md)	 - Malware commands
* [hostinger hosting nodejs](hostinger_hosting_nodejs.md)	 - NodeJS commands
* [hostinger hosting orders](hostinger_hosting_orders.md)	 - Orders commands
* [hostinger hosting php](hostinger_hosting_php.md)	 - PHP commands
* [hostinger hosting pocketbase](hostinger_hosting_pocketbase.md)	 - PocketBase commands
* [hostinger hosting redirects](hostinger_hosting_redirects.md)	 - Redirects commands
* [hostinger hosting service-notices](hostinger_hosting_service-notices.md)	 - Service Notices commands
* [hostinger hosting ssh](hostinger_hosting_ssh.md)	 - SSH commands
* [hostinger hosting ssl](hostinger_hosting_ssl.md)	 - SSL commands
* [hostinger hosting websites](hostinger_hosting_websites.md)	 - Websites commands

