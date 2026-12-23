## hostinger reach automations delete-step

Delete automation step

### Synopsis

Permanently delete one step from the workflow of an automation. This cannot be undone, so confirm with
the user first.

Deleting a `decision` step also deletes every step in both of its branches, and the step that followed
the deleted one is attached to its parent. Steps can only be deleted while the automation is not
`active`, otherwise the request is refused with 409: pause it first with the change automation status
operation, make the changes, then set it back to `active`. The trigger step cannot be deleted (422):
change it with the update automation step operation instead.

```
hostinger reach automations delete-step <profile-uuid> <automation-uuid> <step-uuid> [flags]
```

### Examples

```
  hostinger reach automations delete-step 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000 2080cc86-e026-4f7b-9598-d4132f8c7c2f
```

### Options

```
  -h, --help[=true|false]   help for delete-step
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

* [hostinger reach automations](hostinger_reach_automations.md)	 - Automations commands

