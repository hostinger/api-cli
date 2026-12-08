## hostinger hosting service-notices list

List service notices

### Synopsis

Returns the restrictions and suspensions on the Web and Cloud hosting plans the authenticated
client owns or has full access to. It answers why a website is down, unreachable, suspended or
showing a visitor check (captcha), and every parameter is optional.

Each item has a `type`: `recaptcha` (visitors pass a check before the website opens),
`temporary_block` (requests are answered with HTTP 408 for a while), `ip_drop` (traffic to the
server IP is dropped), `database_restriction` (the database's users cannot connect for a while)
or `suspension` (one website or the whole plan is suspended). `scope` tells what it applies to,
`is_in_effect` whether it applies right now, and `note` carries the message from Hostinger about
it; for a suspension it explains the reason when there is a message for it.

Items in effect come first, then the newest. Ended ones are included; suspensions are listed
from November 2026. Use `website_domains` to get what affects the given websites: their own
items and the plan-wide ones (whole plan, account, server IP, database).

```
hostinger hosting service-notices list [flags]
```

### Examples

```
  hostinger hosting service-notices list
```

### Options

```
      --all[=true|false]            Fetch every page and print all items
  -h, --help[=true|false]           help for list
      --is-in-effect[=true|false]   When true, returns only the notices that apply right now. When false, only the others. When omitted, all.
      --order-ids ints              Only notices of these orders
      --page int                    Page number
      --per-page int                Number of items per page (default 25)
      --types strings               Only notices of these types (one of: recaptcha, temporary_block, ip_drop, suspension, database_restriction)
      --website-domains strings     Only what affects these websites: the notices on them and every notice of their plans (whole plan, account, server IP and database ones). Exact domains, a leading www. is ignored. At most 10.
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

* [hostinger hosting service-notices](hostinger_hosting_service-notices.md)	 - Service Notices commands

