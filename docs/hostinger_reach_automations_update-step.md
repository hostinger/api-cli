## hostinger reach automations update-step

Update automation step

### Synopsis

Change the value or configuration of one step and get the updated step back.

`step_config` is merged into the current configuration, so send only the keys to change. A `decision`
step keeps `yes_uuid` and `no_uuid` unless sent; a new `condition_type`, or a `preset`, replaces its
conditions, `campaign_uuid` and `step_uuid` replace each other, and `email_engagement` resets `logic`
to `and` unless sent. Changing `value` must keep
the step type (a trigger stays a trigger, otherwise 422) and replaces the whole configuration; a step
cannot become a `send_email` step this way (422), so delete it and add a new one. For a `send_email`
step you usually set `step_config.params.sender_email`, `template_uuid`, `subject` and `sender_name`;
the step always edits its own email, so a `campaign_uuid` is ignored. Steps can only be edited while
the automation is not `active`, otherwise the request is refused with 409: pause it first with the
change automation status operation, make the changes, then set it back to `active`. The step stays
where it is in the workflow: to move it, delete it and add it again.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --step-config
    {}

```
hostinger reach automations update-step <profile-uuid> <automation-uuid> <step-uuid> [flags]
```

### Examples

```
  hostinger reach automations update-step 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000 2080cc86-e026-4f7b-9598-d4132f8c7c2f
```

### Options

```
  -h, --help[=true|false]    help for update-step
      --step-config config   Configuration keys to change, returned as config when you list the steps. It is merged into the current configuration (see the operation for the `decision` keys that replace each other), unless `value` changes too, which replaces the whole configuration. The shape depends on the step value: see the add automation step operation for examples, and list the automation steps to see the current configuration. (JSON, @file or -; shape in the help above)
      --value string         The concrete trigger, action, decision or delay this step performs. It must keep the step type: a trigger stays a trigger. (one of: new_contact, new_segment_contact, contact_entered_segment, form_submitted, webhook, send_welcome_email, send_email, send_campaign, decision, delay)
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

