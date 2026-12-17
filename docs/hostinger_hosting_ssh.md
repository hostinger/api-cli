## hostinger hosting ssh

SSH commands

```
hostinger hosting ssh [flags]
```

### Options

```
  -h, --help[=true|false]   help for ssh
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

* [hostinger hosting](hostinger_hosting.md)	 - Hosting commands
* [hostinger hosting ssh add-key](hostinger_hosting_ssh_add-key.md)	 - Add SSH key
* [hostinger hosting ssh delete-key](hostinger_hosting_ssh_delete-key.md)	 - Delete SSH key
* [hostinger hosting ssh disable](hostinger_hosting_ssh_disable.md)	 - Disable SSH access
* [hostinger hosting ssh enable](hostinger_hosting_ssh_enable.md)	 - Enable SSH access
* [hostinger hosting ssh list-keys](hostinger_hosting_ssh_list-keys.md)	 - List SSH keys
* [hostinger hosting ssh status](hostinger_hosting_ssh_status.md)	 - Get SSH access status

