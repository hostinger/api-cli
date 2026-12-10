## hostinger managed-apps ssh-keys add-to-virtual-machine

Add SSH keys to virtual machine

### Synopsis

Add SSH public keys to the `root` user of a Managed apps virtual machine, so their owners can log in with
`ssh root@<IP address>`. Adding a key grants root access, right away. Adding a key that is already there
replaces its comment. If any key is invalid, nothing is added. RSA and DSA keys are refused. The virtual
machine must be running.

Returns every SSH key on the virtual machine after the change.

```
hostinger managed-apps ssh-keys add-to-virtual-machine <virtual-machine-id> [flags]
```

### Examples

```
  hostinger managed-apps ssh-keys add-to-virtual-machine 0f9c1d2e-7b4a-4c3d-9e8f-1a2b3c4d5e6f --keys 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIL+tbPLwHm0eiSb18nY3aOVyGSLgxvhW3bAsnSVsNLKa me@laptop'
```

### Options

```
  -h, --help[=true|false]   help for add-to-virtual-machine
      --keys strings        SSH public key lines to add, each as in id_ed25519.pub: the type (ssh-ed25519, ecdsa-sha2-nistp256, ecdsa-sha2-nistp384 or ecdsa-sha2-nistp521), the base64 key and an optional comment. Never a private key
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

