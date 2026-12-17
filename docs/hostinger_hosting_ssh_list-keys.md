## hostinger hosting ssh list-keys

List SSH keys

### Synopsis

Lists the SSH public keys that can log in to the hosting account over SSH and SFTP, with the
name each key is deleted by. These are login keys for the account, not the deploy key of
`Get Git SSH public key`.

Keys found on the server that were not added through hPanel or the API are listed too,
named `Default-1`, `Default-2` and so on, with `created_at` null. Logging in with a key also
needs SSH access to be on: check `Get SSH access status`.

Returns 404 when the hosting account does not exist or does not belong to the customer.

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting ssh list-keys [username] [flags]
```

### Examples

```
  hostinger hosting ssh list-keys u123456789
```

### Options

```
  -h, --help[=true|false]   help for list-keys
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

