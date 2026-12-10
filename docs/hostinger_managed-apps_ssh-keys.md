## hostinger managed-apps ssh-keys

SSH keys commands

```
hostinger managed-apps ssh-keys [flags]
```

### Options

```
  -h, --help[=true|false]   help for ssh-keys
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

* [hostinger managed-apps](hostinger_managed-apps.md)	 - Managed Apps commands
* [hostinger managed-apps ssh-keys add-to-virtual-machine](hostinger_managed-apps_ssh-keys_add-to-virtual-machine.md)	 - Add SSH keys to virtual machine
* [hostinger managed-apps ssh-keys list-on-virtual-machine](hostinger_managed-apps_ssh-keys_list-on-virtual-machine.md)	 - List SSH keys on virtual machine
* [hostinger managed-apps ssh-keys remove-from-virtual-machine](hostinger_managed-apps_ssh-keys_remove-from-virtual-machine.md)	 - Remove SSH keys from virtual machine

