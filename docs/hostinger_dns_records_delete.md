## hostinger dns records delete

Delete DNS records

### Synopsis

Delete DNS records for the selected domain.

Each filter selects records by `name` and `type`. Add `content` to delete only the one record with
that value and keep the others; it is matched like in the update one DNS record endpoint, and if no
record matches a filter's `content`, nothing is deleted and the response is `404`. If a disabled value
would stay in a set that loses a value this way, nothing is deleted and the response is `409`, because
deleting would enable it; change it in hPanel first. Without `content`,
every record with that name and type is deleted, for example all `TXT` records at `@`, including SPF
and verification records.
Multiple filters can be provided with single request.

To change one value instead of deleting it, use the update one DNS record endpoint.

Use this endpoint to remove specific DNS records from domains.

The domain can be given as [domain] or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link` when that website's domain belongs to the account, default_domain in the config file, or a prompt when run in a terminal.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --filters
    [
      {
        "content": "192.0.2.1",
        "name": "@",
        "type": "A"
      }
    ]

```
hostinger dns records delete [domain] [flags]
```

### Examples

```
  hostinger dns records delete mydomain.tld --filters '[{"content":"192.0.2.1","name":"@","type":"A"}]'
```

### Options

```
      --filters string      Filter records for deletion (JSON, @file or -; shape in the help above)
  -h, --help[=true|false]   help for delete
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

* [hostinger dns records](hostinger_dns_records.md)	 - Zone commands

