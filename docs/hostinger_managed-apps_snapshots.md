## hostinger managed-apps snapshots

Snapshots commands

```
hostinger managed-apps snapshots [flags]
```

### Options

```
  -h, --help[=true|false]   help for snapshots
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

* [hostinger managed-apps](hostinger_managed-apps.md)	 - Managed Apps commands
* [hostinger managed-apps snapshots delete-virtual-machine](hostinger_managed-apps_snapshots_delete-virtual-machine.md)	 - Delete virtual machine snapshot
* [hostinger managed-apps snapshots restore-virtual-machine](hostinger_managed-apps_snapshots_restore-virtual-machine.md)	 - Restore virtual machine snapshot
* [hostinger managed-apps snapshots take-virtual-machine](hostinger_managed-apps_snapshots_take-virtual-machine.md)	 - Take virtual machine snapshot
* [hostinger managed-apps snapshots virtual-machine](hostinger_managed-apps_snapshots_virtual-machine.md)	 - Get virtual machine snapshot

