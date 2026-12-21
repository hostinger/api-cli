## hostinger reach profiles list

List Profiles

### Synopsis

This endpoint returns the client's Reach plans (subscriptions), not profiles. Each plan lists its
profiles, from zero up to `limits.profiles_limit`, in its `profiles` array. The plan's `status`
(`active`, `suspended` or `deleted`) applies to every profile in that plan; profiles have no status
of their own. To count profiles, add up the lengths of the `profiles` arrays across all plans.

To add a profile to a plan, use the create profile endpoint with the plan's `resource_id`; to
rename one, use the rename profile endpoint.

```
hostinger reach profiles list [flags]
```

### Examples

```
  hostinger reach profiles list
```

### Options

```
  -h, --help[=true|false]   help for list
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

