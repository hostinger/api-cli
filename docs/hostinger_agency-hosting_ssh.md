## hostinger agency-hosting ssh

SSH commands

```
hostinger agency-hosting ssh [flags]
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

* [hostinger agency-hosting](hostinger_agency-hosting.md)	 - Agency Hosting commands
* [hostinger agency-hosting ssh add-website-key](hostinger_agency-hosting_ssh_add-website-key.md)	 - Add website SSH key
* [hostinger agency-hosting ssh delete-website-key](hostinger_agency-hosting_ssh_delete-website-key.md)	 - Delete website SSH key
* [hostinger agency-hosting ssh disable-website-password](hostinger_agency-hosting_ssh_disable-website-password.md)	 - Disable website SSH password
* [hostinger agency-hosting ssh enable-website-password](hostinger_agency-hosting_ssh_enable-website-password.md)	 - Enable website SSH password
* [hostinger agency-hosting ssh list-website-keys](hostinger_agency-hosting_ssh_list-website-keys.md)	 - List website SSH keys
* [hostinger agency-hosting ssh set-website-remote-access](hostinger_agency-hosting_ssh_set-website-remote-access.md)	 - Set website remote access mode

