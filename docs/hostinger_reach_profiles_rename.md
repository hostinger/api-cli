## hostinger reach profiles rename

Rename profile

### Synopsis

Rename a profile (workspace).

Take `profileUuid` from the list profiles endpoint. The name is only a label shown to the
customer: it does not change the profile's sending domain, brand details, connected sites,
store or contacts. To change the brand details use the update profile settings endpoint.
Fails with not found when the profile is not the customer's.

```
hostinger reach profiles rename <profile-uuid> [flags]
```

### Examples

```
  hostinger reach profiles rename 550e8400-e09b-41d4-a716-400055000000 --name 'Summer shop'
```

### Options

```
  -h, --help[=true|false]   help for rename
      --name string         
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

