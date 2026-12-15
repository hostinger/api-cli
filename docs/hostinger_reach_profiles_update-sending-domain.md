## hostinger reach profiles update-sending-domain

Update sending domain

### Synopsis

Change which host campaigns are sent from, within the domain already connected to the profile.

`domain` must be the connected domain itself or one of its subdomains, for example from
`example.com` to `mail.example.com`, or back. Sending the current value changes nothing. It
cannot switch to a different domain: disconnect the domain, then connect the new one.

The change applies at once to everything that sends: the sender address of draft and scheduled
campaigns, and of published automation and double opt-in emails, moves onto the new host in
the background, keeping the part before the `@`, and new DNS records are set up for it. Until
the customer adds the records the new host needs, scheduled campaigns and running automations
can fail the sending checks. Confirm the new host with the customer before calling, then check
the DNS status endpoint for the records to add. Calling it again with the previous host moves
everything back.

Returns `422` when no domain is connected (`DOMAIN_NOT_FOUND`), the connected domain is not
active (`DOMAIN_BLOCKED`), the new host is already connected elsewhere
(`DOMAIN_ALREADY_EXISTS`), or it is outside the connected domain.

```
hostinger reach profiles update-sending-domain <profile-uuid> [flags]
```

### Examples

```
  hostinger reach profiles update-sending-domain 550e8400-e09b-41d4-a716-400055000000 --domain mail.example.com
```

### Options

```
      --domain string       The connected domain itself, or one of its subdomains
  -h, --help[=true|false]   help for update-sending-domain
```

### Options inherited from parent commands

```
      --config string           Config file (default is $HOME/.hostinger.yaml)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --order-id string         Order for commands that act on an order (default: HOSTINGER_ORDER_ID, .hostinger/site.json for hosting, or a prompt)
      --username string         Hosting account for commands that act on an account (default: HOSTINGER_USERNAME, the website from --domain, or .hostinger/site.json)
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger reach profiles](hostinger_reach_profiles.md)	 - Profiles commands

