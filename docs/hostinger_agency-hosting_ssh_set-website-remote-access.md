## hostinger agency-hosting ssh set-website-remote-access

Set website remote access mode

### Synopsis

Sets how the Agency Plan website can be reached remotely: `off` closes SSH and SFTP,
`sftp_only` allows file transfer only, and `ssh_and_sftp` allows shell and file transfer.
Use `off` to close remote access once a deployment is done.

The current mode is `remote_access.mode` of `List Agency Plan websites`, so you can find
websites left open and close them one by one. Setting the mode a website already has
succeeds. Confirm with the user before turning access off, because their own SSH and SFTP
connections stop working too. The SSH password setting is kept, so turning remote access
back on restores it.

Returns 403 when the website is suspended or locked.

```
hostinger agency-hosting ssh set-website-remote-access <website_uid> [flags]
```

### Examples

```
  hostinger agency-hosting ssh set-website-remote-access zpwlGlp19 --mode off
```

### Options

```
  -h, --help[=true|false]   help for set-website-remote-access
      --mode off            off closes SSH and SFTP, `sftp_only` allows file transfer only, `ssh_and_sftp` allows shell and file transfer. (one of: off, sftp_only, ssh_and_sftp)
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

