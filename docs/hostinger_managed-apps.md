## hostinger managed-apps

Managed Apps commands

```
hostinger managed-apps [flags]
```

### Options

```
  -h, --help[=true|false]   help for managed-apps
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
* [hostinger managed-apps actions](hostinger_managed-apps_actions.md)	 - Actions commands
* [hostinger managed-apps applications](hostinger_managed-apps_applications.md)	 - Applications commands
* [hostinger managed-apps backups](hostinger_managed-apps_backups.md)	 - Backups commands
* [hostinger managed-apps catalog](hostinger_managed-apps_catalog.md)	 - Catalog commands
* [hostinger managed-apps data-centers](hostinger_managed-apps_data-centers.md)	 - Data centers commands
* [hostinger managed-apps firewalls](hostinger_managed-apps_firewalls.md)	 - Firewalls commands
* [hostinger managed-apps snapshots](hostinger_managed-apps_snapshots.md)	 - Snapshots commands
* [hostinger managed-apps ssh-keys](hostinger_managed-apps_ssh-keys.md)	 - SSH keys commands
* [hostinger managed-apps virtual-machines](hostinger_managed-apps_virtual-machines.md)	 - Virtual machines commands

