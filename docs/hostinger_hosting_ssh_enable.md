## hostinger hosting ssh enable

Enable SSH access

### Synopsis

Turns on SSH access for the hosting account. It allows SSH and SFTP logins to the account
from the internet and running commands on it, and it stays on until it is turned off with
`Disable SSH access` or in hPanel. Confirm with the user before calling it.

Check `Get SSH access status` first and skip the call when SSH is already on: a repeated
call succeeds and applies the setting again. Turning SSH on closes an open terminal in
hPanel.

Returns 422 when the hosting plan has no SSH access, on free trial plans, when the account
is disabled and for demo accounts. Returns 404 when the hosting account does not exist or
does not belong to the customer. Enabling and disabling share one limit of 10 calls per
minute per API client (429 above that).

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting ssh enable [username] [flags]
```

### Examples

```
  hostinger hosting ssh enable u123456789
```

### Options

```
  -h, --help[=true|false]   help for enable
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

* [hostinger hosting ssh](hostinger_hosting_ssh.md)	 - SSH commands

