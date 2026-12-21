## hostinger agency-hosting ssh delete-website-key

Delete website SSH key

### Synopsis

Removes an SSH public key from the Agency Plan website, so it can no longer connect over SSH
and SFTP. The website's other keys keep working. Confirm with the user before calling it,
because anyone using that key, including the user, loses access with it.

Identify the key by its `uuid` from `List website SSH keys`. When the website has no key
with that `uuid` the call succeeds and changes nothing.

Returns 403 when the website is suspended or locked.

```
hostinger agency-hosting ssh delete-website-key <website_uid> <key_uuid> [flags]
```

### Examples

```
  hostinger agency-hosting ssh delete-website-key zpwlGlp19 01931d6f-68f5-7b72-8d9e-09c6e1e6aa0e
```

### Options

```
  -h, --help[=true|false]   help for delete-website-key
  -y, --yes[=true|false]    Skip the confirmation prompt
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

