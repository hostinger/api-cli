## hostinger vps backups delete

Delete backup

### Synopsis

Permanently delete a backup of a specified virtual machine.

Only the selected backup is removed: the virtual machine keeps running and its other backups stay restorable.
A deleted backup cannot be restored or recovered.

The backup disappears from the backup list as soon as the request is accepted, and the returned action
tracks the deletion. If the deletion fails, the action is marked as failed and the backup reappears.

The request is refused while another action, such as a backup creation or restore, is running on the
virtual machine, and while the virtual machine is suspended for abuse or a security reason.

Use Get backups (/#tag/vps-backups/GET/api/vps/v1/virtual-machines/{virtualMachineId}/backups) first to
find the backup ID, and confirm the backup's date and size with the user before deleting it.

```
hostinger vps backups delete <virtual-machine-id> <backup-id> [flags]
```

### Examples

```
  hostinger vps backups delete 1268054 8676502
```

### Options

```
  -h, --help[=true|false]       help for delete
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

* [hostinger vps backups](hostinger_vps_backups.md)	 - Backups commands

