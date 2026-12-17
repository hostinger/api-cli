## hostinger hosting ssh add-key

Add SSH key

### Synopsis

Authorizes an SSH public key to log in to the hosting account over SSH and SFTP without a
password, and returns the stored key. Confirm with the user before calling it, because
whoever holds the matching private key gets shell access to the account and its files.

Send only the public key (one line, as in a `.pub` file). Never ask the user for, send or
show a private key. Only ssh-ed25519, ecdsa-sha2-nistp256 and ssh-rsa of at least 3072 bits
are accepted; DSA keys and shorter RSA keys are refused. Logging in with the key also needs
SSH access to be on: check `Get SSH access status`.

Returns 422 when the key is not a valid or strong enough public key, when the account
already has the same key or a key with the same name, on free trial plans, when the account
is disabled and for demo accounts. Returns 404 when the hosting account does not exist or
does not belong to the customer. Adding and deleting keys share one limit of 10 calls per
minute per API client (429 above that).

The hosting account can be given as [username] or left out, in which case it comes from --username, HOSTINGER_USERNAME, the website named by --domain or HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting ssh add-key [username] [flags]
```

### Examples

```
  hostinger hosting ssh add-key u123456789 --name laptop --public-key 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIKMcVjq/WUmoq/4O1Y40FqVueFOw9pgVT4Bdv86/bO9G user@laptop'
```

### Options

```
  -h, --help[=true|false]   help for add-key
      --name string         Name for the key, unique within the hosting account (compared without case).
      --public-key .pub     SSH public key in OpenSSH format on one line, as in a .pub file: ssh-ed25519, ecdsa-sha2-nistp256 or ssh-rsa of at least 3072 bits. Never send a private key.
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

