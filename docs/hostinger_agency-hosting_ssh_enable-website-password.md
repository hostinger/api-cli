## hostinger agency-hosting ssh enable-website-password

Enable website SSH password

### Synopsis

Turns on SSH and SFTP password login for the Agency Plan website and sets the password.
SSH keys keep working alongside it. Confirm with the user before calling it: prefer SSH
keys, and ask the user to type the password rather than making one up.

Whether password login is on is `remote_access.ssh.is_password_enabled` of `List Agency Plan websites`.

Returns 422 when the password is too weak or remote access mode is `off`. Returns 403 when
the website is suspended or locked.

```
hostinger agency-hosting ssh enable-website-password <website_uid> [flags]
```

### Examples

```
  hostinger agency-hosting ssh enable-website-password zpwlGlp19 --password 'Str0ngP@ssword!'
```

### Options

```
  -h, --help[=true|false]   help for enable-website-password
      --password string     Password for the website's SSH and SFTP user.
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

* [hostinger agency-hosting ssh](hostinger_agency-hosting_ssh.md)	 - SSH commands

