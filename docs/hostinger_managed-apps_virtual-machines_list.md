## hostinger managed-apps virtual-machines list

List virtual machines

### Synopsis

Retrieve the complete list of your Managed apps virtual machines, newest first, with their domains,
IP addresses and installed apps. Virtual machines waiting for setup are included in the `initial` state,
and destroyed ones stay listed in the `destroyed` state.

Use this endpoint to find a virtual machine and the app running on it.

```
hostinger managed-apps virtual-machines list [flags]
```

### Examples

```
  hostinger managed-apps virtual-machines list
```

### Options

```
  -h, --help[=true|false]   help for list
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

* [hostinger managed-apps virtual-machines](hostinger_managed-apps_virtual-machines.md)	 - Virtual machines commands

