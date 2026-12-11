## hostinger managed-apps virtual-machines set-root-password

Set virtual machine root password

### Synopsis

Set the password of the `root` user on a Managed apps virtual machine. The virtual machine must be running.
A password that does not meet the rules, or that appears in known data leaks, is refused before anything
changes.

Returns the action that sets the password. Follow it with its ID until it reaches `success` or `error`.

```
hostinger managed-apps virtual-machines set-root-password <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps virtual-machines set-root-password 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --password 'oMeNRustosIO7#'
```

### Options

```
  -h, --help[=true|false]       help for set-root-password
      --password string         Root password for the virtual machine. 12 to 50 latin letters, numbers and symbols, with an uppercase letter, a lowercase letter, a number and at least one of -().&@?'#;/,+ (no other symbols). Known compromised passwords are rejected.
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

* [hostinger managed-apps virtual-machines](hostinger_managed-apps_virtual-machines.md)	 - Virtual machines commands

