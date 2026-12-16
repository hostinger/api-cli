## hostinger vps virtual-machines remove-cpu-limit

Remove CPU limit

### Synopsis

Remove the CPU limit (throttling) applied to a specified virtual machine after sustained high CPU usage.

Only one manual removal is allowed per 7 days per virtual machine. Once that quota is used, the
limit is lifted automatically after CPU usage stays well below the limit; no exact time can be given.

Use this endpoint to restore full CPU performance after fixing what caused the high CPU usage.

400 `[VPS:2057]`: no CPU limit is applied to the virtual machine.
400 `[VPS:2006]`: the manual removal was already used in the last 7 days.

```
hostinger vps virtual-machines remove-cpu-limit <virtual-machine-id> [flags]
```

### Examples

```
  hostinger vps virtual-machines remove-cpu-limit 1268054
```

### Options

```
  -h, --help[=true|false]   help for remove-cpu-limit
  -y, --yes[=true|false]    Skip the confirmation prompt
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

