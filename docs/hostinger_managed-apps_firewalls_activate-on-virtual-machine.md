## hostinger managed-apps firewalls activate-on-virtual-machine

Activate firewall on virtual machine

### Synopsis

Activate a firewall of a Managed apps virtual machine and apply its rules. From then on, inbound traffic that no
rule allows is dropped; a firewall without rules blocks all inbound traffic, including the app's web
address. The virtual machine must be running or stopped.

Returns the action that applies the rules. Follow it with its ID until it reaches `success` or `error`.

```
hostinger managed-apps firewalls activate-on-virtual-machine <virtual-machine-id> <firewall-id> [flags]
```

### Examples

```
  hostinger managed-apps firewalls activate-on-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f 3
```

### Options

```
  -h, --help[=true|false]       help for activate-on-virtual-machine
      --wait[=true|false]       Wait until the action finishes
      --wait-timeout duration   Maximum time to wait with --wait (default 10m0s)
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

* [hostinger managed-apps firewalls](hostinger_managed-apps_firewalls.md)	 - Firewalls commands

