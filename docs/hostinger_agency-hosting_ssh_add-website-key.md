## hostinger agency-hosting ssh add-website-key

Add website SSH key

### Synopsis

Authorizes an SSH public key to connect to the Agency Plan website over SSH and SFTP without
a password, and returns the stored key. Confirm with the user before calling it, because
whoever holds the matching private key gets shell access to the website and its files.

Send only the public key (one line, as in a `.pub` file). Never ask the user for, send or
show a private key. Only ssh-ed25519, ecdsa-sha2-nistp256 and ssh-rsa of at least 3072 bits
are accepted. Connecting with the key also needs remote access to be on: check
`remote_access.mode` of `List Agency Plan websites`.

Returns 422 when the key is not a valid or strong enough public key, when the website
already has the same key or a key with the same name, or already has 10 keys. Returns 403
when the website is suspended or locked.

```
hostinger agency-hosting ssh add-website-key <website_uid> [flags]
```

### Examples

```
  hostinger agency-hosting ssh add-website-key zpwlGlp19 --name laptop --public-key 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIKMcVjq/WUmoq/4O1Y40FqVueFOw9pgVT4Bdv86/bO9G user@laptop'
```

### Options

```
  -h, --help[=true|false]   help for add-website-key
      --name string         Name for the key, unique within the website.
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

* [hostinger agency-hosting ssh](hostinger_agency-hosting_ssh.md)	 - SSH commands

