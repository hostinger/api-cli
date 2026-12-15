## hostinger reach profiles sending-domain-verifications

Get sending domain verifications

### Synopsis

List the domain ownership verifications of the customer's account, grouped into `pending` and
`verified`.

Use it after connecting a sending domain returned `409` because its ownership is not verified
yet. For a pending domain, the customer adds a TXT record at the root of the domain (name `@`)
whose value is the `records` entry of the verification with `type` `TXT`; other verification
types can be ignored. Once the domain is listed under `verified`, connect it again with the
same domain. DNS changes can take a while to propagate, so a domain still pending right after
the record was added may only need another check later. Verification works on the registrable
domain, so `mail.example.com` is listed as `example.com`.

The list covers the whole account, not only this profile, and is empty when the token's
access is limited to some of the account's services. It does not start a verification
(connecting the domain does) and does not check the sending records; use the DNS status
endpoint for those.

```
hostinger reach profiles sending-domain-verifications <profile-uuid> [flags]
```

### Examples

```
  hostinger reach profiles sending-domain-verifications 550e8400-e09b-41d4-a716-400055000000
```

### Options

```
  -h, --help[=true|false]   help for sending-domain-verifications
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

* [hostinger reach profiles](hostinger_reach_profiles.md)	 - Profiles commands

