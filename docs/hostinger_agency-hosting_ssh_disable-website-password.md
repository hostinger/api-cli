## hostinger agency-hosting ssh disable-website-password

Disable website SSH password

### Synopsis

Turns off SSH and SFTP password login for the Agency Plan website, so only its SSH keys can
connect. Remote access mode is not changed. Confirm with the user before calling it, because
anyone connecting with the password, including the user, loses access that way.

Whether password login is on is `remote_access.ssh.is_password_enabled` of `List Agency Plan websites`.

Returns 403 when the website is suspended or locked.

```
hostinger agency-hosting ssh disable-website-password <website_uid> [flags]
```

### Examples

```
  hostinger agency-hosting ssh disable-website-password zpwlGlp19
```

### Options

```
  -h, --help[=true|false]   help for disable-website-password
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

