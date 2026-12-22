## hostinger gpu catalog llm-model

Get LLM model list

### Synopsis

Retrieve the LLM models that can be run on a GPU instance, popular models first.

Each model carries the lowest hourly price among its variants, in credit cents (100 = 1 credit).

Use this endpoint to choose a model before listing its variants.

```
hostinger gpu catalog llm-model [flags]
```

### Examples

```
  hostinger gpu catalog llm-model
```

### Options

```
  -h, --help[=true|false]    help for llm-model
      --locale description   Language of the returned description fields, as language_COUNTRY. A description without a translation is returned in English. (default "en_US")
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

* [hostinger gpu catalog](hostinger_gpu_catalog.md)	 - Catalog commands

