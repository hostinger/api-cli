## hostinger reach forms discard-changes

Discard form changes

### Synopsis

Drop the saved design changes of an `active` form that are not published yet.

Visitors keep getting the published design, and the form details report `has_unpublished_changes` as
false afterwards. The dropped changes cannot be restored.

Fails with `409` (`FORM_NOT_ACTIVE`) for a `draft` or `paused` form and leaves its status unchanged, and
with `409` (`FORM_WAS_NEVER_PUBLISHED`) when the form has no published design to go back to.

```
hostinger reach forms discard-changes <profile-uuid> <form-uuid> [flags]
```

### Examples

```
  hostinger reach forms discard-changes 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000
```

### Options

```
  -h, --help[=true|false]   help for discard-changes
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

* [hostinger reach forms](hostinger_reach_forms.md)	 - Forms commands

