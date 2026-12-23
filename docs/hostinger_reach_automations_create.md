## hostinger reach automations create

Create automation

### Synopsis

Create an automation in a profile. It is saved as a `draft`, so it sends nothing.

Every `type` other than `custom` comes with its whole workflow built from a template (for example
`welcome` is a new-contact trigger followed by one email): list its steps, set each email step's
sender, template and subject with the update automation step operation, then turn it on with the
change automation status operation. A `custom` automation starts with no steps: add them with the add
automation step operation, the trigger first. `ecommerce_*` types return 404 when the profile has no
connected store.

```
hostinger reach automations create <profile-uuid> [flags]
```

### Examples

```
  hostinger reach automations create 550e8400-e09b-41d4-a716-400055000000 --name 'Welcome new subscribers' --type welcome
```

### Options

```
  -h, --help[=true|false]                              help for create
      --name string                                    
      --segment-uuid ecommerce_second_purchase_nudge   Purchase segment the automation starts from. Only accepted for ecommerce_second_purchase_nudge, `ecommerce_vip_reward` and `ecommerce_win_back_lapsed`.
      --type custom                                    What kind of workflow this is. Use custom to build one from scratch. (one of: welcome, welcome_series, promotional_series, trust_building_series, ecommerce_abandoned_cart, ecommerce_recommend_after_purchase, ecommerce_post_purchase, ecommerce_discount_after_purchase, ecommerce_second_purchase_nudge, ecommerce_vip_reward, ecommerce_win_back_lapsed, re_engagement_non_openers, re_engagement_non_clickers, inactivity_win_back, anniversary_reward, feedback_request, form_submitted, custom)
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

