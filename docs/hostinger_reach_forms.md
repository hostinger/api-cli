## hostinger reach forms

Forms commands

```
hostinger reach forms [flags]
```

### Options

```
  -h, --help[=true|false]   help for forms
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

* [hostinger reach](hostinger_reach.md)	 - Reach commands
* [hostinger reach forms add-submitter-tags](hostinger_reach_forms_add-submitter-tags.md)	 - Add form submitter tags
* [hostinger reach forms create](hostinger_reach_forms_create.md)	 - Create form
* [hostinger reach forms delete](hostinger_reach_forms_delete.md)	 - Delete form
* [hostinger reach forms discard-changes](hostinger_reach_forms_discard-changes.md)	 - Discard form changes
* [hostinger reach forms duplicate](hostinger_reach_forms_duplicate.md)	 - Duplicate form
* [hostinger reach forms get](hostinger_reach_forms_get.md)	 - Get form details
* [hostinger reach forms list](hostinger_reach_forms_list.md)	 - List forms
* [hostinger reach forms publish](hostinger_reach_forms_publish.md)	 - Publish form
* [hostinger reach forms remove-submitter-tag](hostinger_reach_forms_remove-submitter-tag.md)	 - Remove form submitter tag
* [hostinger reach forms update](hostinger_reach_forms_update.md)	 - Update form
* [hostinger reach forms update-template](hostinger_reach_forms_update-template.md)	 - Update form template

