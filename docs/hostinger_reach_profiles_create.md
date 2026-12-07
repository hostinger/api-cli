## hostinger reach profiles create

Create profile

### Synopsis

Create a new empty profile (workspace) on one of the customer's Reach plans.

Take `resource_id` from a plan in the list profiles endpoint. A plan holds at most
`limits.profiles_limit` profiles, and the profiles on one plan share its sending limits. Use
this when the customer wants a separate workspace, or when every existing profile is already
used by another site, store or sending domain. Returns the new profile's `uuid`, which the
other Reach endpoints take as `profileUuid`.

Fails with forbidden when the plan is not active or the API token is limited to one profile,
with not found when the plan is not the customer's, and with `422` when the plan already has
the maximum number of profiles. The new profile has no contacts, sending domain, connected
site or store - connect them with the connect endpoints. Profiles cannot be deleted through
the API.

```
hostinger reach profiles create [flags]
```

### Examples

```
  hostinger reach profiles create --resource-id 44340307
```

### Options

```
  -h, --help[=true|false]   help for create
      --name string         Name shown to the customer. Without it Reach falls back to the brand name or domain.
      --resource-id int     Resource ID of the plan, as returned by the list profiles endpoint.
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

