## hostinger vps virtual-machines metrics

Get metrics

### Synopsis

Retrieve time-series usage metrics for a specified virtual machine for the requested trailing period.

It includes the following metrics:
- CPU usage, including throttling
- Memory usage
- Disk usage
- Bandwidth
- Uptime
- CPU limit

Use this endpoint to monitor VPS performance and resource utilization over time.

```
hostinger vps virtual-machines metrics <virtual-machine-id> [flags]
```

### Examples

```
  hostinger vps virtual-machines metrics 1268054 --period daily
```

### Options

```
  -h, --help[=true|false]   help for metrics
      --period string       Trailing time range: daily (5m resolution), weekly/monthly (1h), 6months (1d) (one of: daily, weekly, monthly, 6months)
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

* [hostinger vps virtual-machines](hostinger_vps_virtual-machines.md)	 - Virtual machine commands

