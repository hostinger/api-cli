## hostinger hosting ssh delete-key

Delete SSH key

### Synopsis

Removes an SSH public key from the hosting account, so it can no longer log in over SSH and
SFTP. Confirm with the user before calling it, because anyone using that key, including the
user, loses access with it.

Identify the key with the required `name` query parameter, exactly as returned by
`List SSH keys`. When no key has that name the call succeeds and changes nothing, so list
the keys first.

Returns 422 on free trial plans and for demo accounts. Returns 404 when the hosting account
does not exist or does not belong to the customer. Adding and deleting keys share one limit
of 10 calls per minute per API client (429 above that).

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting ssh delete-key [username] [flags]
```

### Examples

```
  hostinger hosting ssh delete-key u123456789 --name laptop
```

### Options

```
  -h, --help[=true|false]    help for delete-key
      --name List SSH keys   Name of the key to delete, exactly as returned by List SSH keys.
  -y, --yes[=true|false]     Skip the confirmation prompt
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

