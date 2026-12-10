## hostinger managed-apps firewalls

Firewalls commands

```
hostinger managed-apps firewalls [flags]
```

### Options

```
  -h, --help[=true|false]   help for firewalls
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
* [hostinger managed-apps firewalls activate-on-virtual-machine](hostinger_managed-apps_firewalls_activate-on-virtual-machine.md)	 - Activate firewall on virtual machine
* [hostinger managed-apps firewalls add-rule](hostinger_managed-apps_firewalls_add-rule.md)	 - Add firewall rule
* [hostinger managed-apps firewalls create](hostinger_managed-apps_firewalls_create.md)	 - Create firewall
* [hostinger managed-apps firewalls deactivate-on-virtual-machine](hostinger_managed-apps_firewalls_deactivate-on-virtual-machine.md)	 - Deactivate firewall on virtual machine
* [hostinger managed-apps firewalls edit-rule](hostinger_managed-apps_firewalls_edit-rule.md)	 - Edit firewall rule
* [hostinger managed-apps firewalls list](hostinger_managed-apps_firewalls_list.md)	 - List firewalls
* [hostinger managed-apps firewalls remove](hostinger_managed-apps_firewalls_remove.md)	 - Remove firewall
* [hostinger managed-apps firewalls remove-rule](hostinger_managed-apps_firewalls_remove-rule.md)	 - Remove firewall rule
* [hostinger managed-apps firewalls rename](hostinger_managed-apps_firewalls_rename.md)	 - Rename firewall
* [hostinger managed-apps firewalls sync](hostinger_managed-apps_firewalls_sync.md)	 - Sync firewalls

