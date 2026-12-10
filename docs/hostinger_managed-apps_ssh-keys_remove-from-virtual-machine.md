## hostinger managed-apps ssh-keys remove-from-virtual-machine

Remove SSH keys from virtual machine

### Synopsis

Remove SSH public keys from the `root` user of a Managed apps virtual machine, so they can no longer log in. The
change is immediate and cannot be undone; add the key again to restore access. Removing a key that is not there
changes nothing. The virtual machine must be running.

Returns every SSH key left on the virtual machine.

```
hostinger managed-apps ssh-keys remove-from-virtual-machine <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps ssh-keys remove-from-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --keys 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIL+tbPLwHm0eiSb18nY3aOVyGSLgxvhW3bAsnSVsNLKa'
```

### Options

```
  -h, --help[=true|false]   help for remove-from-virtual-machine
      --keys key            The key of each SSH key to remove, as the SSH key list returns it. Every line of that key on the virtual machine is removed, whatever its comment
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

* [hostinger managed-apps ssh-keys](hostinger_managed-apps_ssh-keys.md)	 - SSH keys commands

