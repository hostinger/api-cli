## hostinger reach automations add-step

Add automation step

### Synopsis

Add a step to the workflow of an automation and get the new step back.

Start an empty workflow with its `trigger` step, sent without `parent_uuid`; an automation has one
trigger, so a second one is refused with 422 (change it with the update automation step operation).
Attach each following step to the step it follows with `parent_uuid`, the `uuid` returned for that
step; after a `decision` step also send `branch`, otherwise 422. Steps can only be added while the
automation is not `active`, otherwise the request is refused with 409: pause it first with the change
automation status operation, make the changes, then set it back to `active`. A `type` and
`value` that do not belong together are refused with 422.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --step-config
    {}

```
hostinger reach automations add-step <profile-uuid> <automation-uuid> [flags]
```

### Examples

```
  hostinger reach automations add-step 550e8400-e09b-41d4-a716-400055000000 550e8400-e09b-41d4-a716-400055000000 --type action --value delay
```

### Options

```
      --branch parent_uuid     Required when parent_uuid is a `decision` step: `yes` for contacts that meet its conditions, `no` for the rest. (one of: yes, no)
  -h, --help[=true|false]      help for add-step
      --parent-uuid decision   The step this one follows. Required for every step except the trigger; a trigger is the first step and takes no parent. For a step after a decision step, send the decision step's UUID together with `branch`.
      --step-config config     Step configuration, returned as config when you list the steps; the shape depends on `value`: - `send_email`: `params` with `sender_email`, `sender_name`, `subject`, `template_uuid` and optionally `preheader`. The step's own email is created for you, so never send `campaign_uuid`. - `delay`: `{"unit": "days", "value": 2}`; `unit` is `minutes`, `hours`, `days`, `weeks` or `timestamp`, which takes an ISO date as `value`. - `decision`: `condition_type` (`email_engagement` or `segment_membership`), `logic` (`and`: all conditions must hold, `or`: at least one) and `conditions`, each with the same `type` as `condition_type`; a `segment_membership` condition is `{"type": "segment_membership", "match": "equals", "segment_uuid": "..."}`, up to 10 distinct segments. - `new_segment_contact` and `contact_entered_segment`: `{"segment_uuids": ["..."]}`. - `form_submitted`: `form_uuid` and optionally `new_contacts_only`. - `webhook`: `{"webhooks": ["cart.abandoned"]}`. - `new_contact` needs none. List the steps of an existing automation to see complete configurations. (JSON, @file or -; shape in the help above)
      --type trigger           Role of the step. A workflow has one trigger as its entry point, followed by `action` steps that send email or wait and `conditional` steps that branch. `type` and `value` must belong together: `trigger` takes `new_contact`, `new_segment_contact`, `contact_entered_segment`, `form_submitted`, `webhook` or `send_campaign`, `action` takes `send_welcome_email`, `send_email` or `delay`, and `conditional` takes `decision`. (one of: trigger, action, conditional)
      --value string           The concrete trigger, action, decision or delay this step performs. (one of: new_contact, new_segment_contact, contact_entered_segment, form_submitted, webhook, send_welcome_email, send_email, send_campaign, decision, delay)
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

