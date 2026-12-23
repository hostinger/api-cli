## hostinger reach automations change-status

Change automation status

### Synopsis

Turn an automation on, pause it, or move it back to draft.

Setting `active` starts sending real email to every contact who hits the trigger from then on, counted
against the plan's email limits, and email already sent cannot be taken back. Confirm with the user
before turning an automation on. Contacts who matched before activation are not added. Activation needs
a connected sending domain, a trigger step and a sender email and template on every `send_email` step,
otherwise it is refused with 422 naming what is missing. Pausing is undone by setting `active` again.
Steps can only be added, edited or deleted while the automation is not `active`: pause it, change the
steps, then set `active` again.
Plans without automation activation get 402 for every status, pausing included. Get the automation
afterwards to read its new status.

```
hostinger reach automations change-status <profile-uuid> <automation-uuid> [flags]
```

### Examples

```
  hostinger reach automations change-status 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000 --status active
```

### Options

```
  -h, --help[=true|false]   help for change-status
      --status active       active starts sending email to contacts who meet the trigger. `paused` stops it; contacts already in the workflow wait until it is resumed. `draft` takes it back to editing. (one of: active, paused, draft)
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

* [hostinger reach automations](hostinger_reach_automations.md)	 - Automations commands

