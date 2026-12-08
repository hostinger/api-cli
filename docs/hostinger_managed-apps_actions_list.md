## hostinger managed-apps actions list

List actions

### Synopsis

Retrieve the actions run on a Managed apps virtual machine, such as setup, start, restart, app deploys and
changes, newest first, 50 per page, each with its state.

Use this endpoint to see what happened to a virtual machine and whether its last change finished.

```
hostinger managed-apps actions list <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps actions list 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f
```

### Options

```
      --all[=true|false]    Fetch every page and print all items
  -h, --help[=true|false]   help for list
      --page int            Page number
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

* [hostinger managed-apps actions](hostinger_managed-apps_actions.md)	 - Actions commands

