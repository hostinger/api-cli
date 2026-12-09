## hostinger reach forms list

List forms

### Synopsis

Get a paginated list of the signup forms in a profile.

Each form carries a reference to the template that renders it. Get the form details for a
directly usable template URL and for the tags the form puts on the contacts it captures.

Inline forms are listed by default. Set `type` to `popup` to list popups instead, with each
popup's `variant` and the `websites` it shows on.

```
hostinger reach forms list <profile-uuid> [flags]
```

### Examples

```
  hostinger reach forms list 550e8400-e09b-41d4-a716-400055000000
```

### Options

```
      --all[=true|false]    Fetch every page and print all items
  -h, --help[=true|false]   help for list
      --page int            Page number
      --per-page int        Number of items per page (default 25)
      --status string       Return only forms with this status. (one of: active, paused, draft)
      --type form           Return only forms of this type. Defaults to form. (one of: form, popup) (default "form")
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

