## hostinger managed-apps virtual-machines

Virtual machines commands

```
hostinger managed-apps virtual-machines [flags]
```

### Options

```
  -h, --help[=true|false]   help for virtual-machines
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
* [hostinger managed-apps virtual-machines get](hostinger_managed-apps_virtual-machines_get.md)	 - Get virtual machine
* [hostinger managed-apps virtual-machines list](hostinger_managed-apps_virtual-machines_list.md)	 - List virtual machines
* [hostinger managed-apps virtual-machines metrics](hostinger_managed-apps_virtual-machines_metrics.md)	 - Get virtual machine metrics
* [hostinger managed-apps virtual-machines power-on](hostinger_managed-apps_virtual-machines_power-on.md)	 - Power on virtual machine
* [hostinger managed-apps virtual-machines recreate-in-another-data-center](hostinger_managed-apps_virtual-machines_recreate-in-another-data-center.md)	 - Recreate virtual machine in another data center
* [hostinger managed-apps virtual-machines recreate-with-application](hostinger_managed-apps_virtual-machines_recreate-with-application.md)	 - Recreate virtual machine with application
* [hostinger managed-apps virtual-machines restart-without-shutdown](hostinger_managed-apps_virtual-machines_restart-without-shutdown.md)	 - Restart virtual machine without shutdown
* [hostinger managed-apps virtual-machines set-root-password](hostinger_managed-apps_virtual-machines_set-root-password.md)	 - Set virtual machine root password
* [hostinger managed-apps virtual-machines setup](hostinger_managed-apps_virtual-machines_setup.md)	 - Setup virtual machine

