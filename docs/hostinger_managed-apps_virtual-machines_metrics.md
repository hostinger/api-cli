## hostinger managed-apps virtual-machines metrics

Get virtual machine metrics

### Synopsis

Retrieve CPU, memory, disk and network usage of a Managed apps virtual machine over a trailing period.
A value is `null` when no data was collected for that interval.

Use this endpoint to check whether an app is short of CPU, memory or disk.

```
hostinger managed-apps virtual-machines metrics <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps virtual-machines metrics 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --period daily
```

### Options

```
  -h, --help[=true|false]   help for metrics
      --period daily        Trailing time range: daily (last 24 hours, 10-minute points), `weekly` (last 7 days, 1-hour points), `monthly` (last 30 days, 1-hour points) or `6months` (last 180 days, 1-day points) (one of: daily, weekly, monthly, 6months)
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

