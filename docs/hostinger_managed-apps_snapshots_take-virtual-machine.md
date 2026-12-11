## hostinger managed-apps snapshots take-virtual-machine

Take virtual machine snapshot

### Synopsis

Take a snapshot of the disk of a Managed apps virtual machine, to restore it to this point later. The
snapshot is kept for one day.

Taking a snapshot replaces the existing one, which cannot be restored afterwards.

Returns the snapshot action. Follow it with its ID until it reaches `success` or `error`.

```
hostinger managed-apps snapshots take-virtual-machine <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps snapshots take-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f
```

### Options

```
  -h, --help[=true|false]       help for take-virtual-machine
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

* [hostinger managed-apps snapshots](hostinger_managed-apps_snapshots.md)	 - Snapshots commands

