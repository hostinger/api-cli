## hostinger vps virtual-machines cpu-usage-process-snapshots

Get CPU usage process snapshots

### Synopsis

Retrieve the processes recorded when a specified virtual machine reached high CPU usage.

Returns up to 3 latest snapshots from the last 30 days, newest first. A snapshot is recorded
when the virtual machine hits high CPU usage (CPU limit applied, or the virtual machine stopped
or suspended for CPU overuse). Processes of one snapshot share the same `created_at` and are
ordered by CPU usage, highest first.

This is not live `ps` output, and long command lines are truncated. An empty list means no
snapshot was recorded in the last 30 days.

Use this endpoint to find which processes caused a CPU limit.

400 `[VPS:2012]`: process snapshots are temporarily unavailable, retry later.

```
hostinger vps virtual-machines cpu-usage-process-snapshots <virtual-machine-id> [flags]
```

### Examples

```
  hostinger vps virtual-machines cpu-usage-process-snapshots 1268054
```

### Options

```
  -h, --help[=true|false]   help for cpu-usage-process-snapshots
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

