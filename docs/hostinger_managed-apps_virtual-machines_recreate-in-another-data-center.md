## hostinger managed-apps virtual-machines recreate-in-another-data-center

Recreate virtual machine in another data center

### Synopsis

Moves the virtual machine to another data center, for when it was set up in the wrong one. It is wiped and
created again there: its disk is erased, so the app's data and every file on it, the SSH keys, the root
password and the snapshot are lost and cannot be restored. The app is deployed again with its settings
and compose file, without its data; when the virtual machine is stopped or not answering, its app settings
cannot be read and the app is removed instead. The IP addresses change; the plan, hostname and temporary
domain stay. Backups stay in the old data center: they cannot be restored after the move and are deleted
after 9 days.

A virtual machine can be moved once every 30 days (error 2064); a move that ends in `error` does not count.
Its `state` must be `running`, `stopped` or `error`. Take the data center ID from List data centers; the
data center it already runs in, shown by Get virtual machine, and a data center without free capacity are
refused.

Returns the move action. Follow it with its ID until it reaches `success` or `error`; the app deploy runs
as a second action after it, listed in the virtual machine's actions.

```
hostinger managed-apps virtual-machines recreate-in-another-data-center <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps virtual-machines recreate-in-another-data-center 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --data-center-id 4
```

### Options

```
      --data-center-id int      Data center to move the virtual machine to, from List data centers; not the one it is in
  -h, --help[=true|false]       help for recreate-in-another-data-center
      --wait[=true|false]       Wait until the action finishes
      --wait-timeout duration   Maximum time to wait with --wait (default 10m0s)
  -y, --yes[=true|false]        Skip the confirmation prompt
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

