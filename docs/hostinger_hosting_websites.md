## hostinger hosting websites

Websites commands

```
hostinger hosting websites [flags]
```

### Options

```
  -h, --help[=true|false]   help for websites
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

* [hostinger hosting](hostinger_hosting.md)	 - Hosting commands
* [hostinger hosting websites create](hostinger_hosting_websites_create.md)	 - Start website setup
* [hostinger hosting websites create-deprecated](hostinger_hosting_websites_create-deprecated.md)	 - Create website
* [hostinger hosting websites delete](hostinger_hosting_websites_delete.md)	 - Delete website
* [hostinger hosting websites deploy-static-site-archive](hostinger_hosting_websites_deploy-static-site-archive.md)	 - Deploy static site archive
* [hostinger hosting websites deploy-static-site-archive-deprecated](hostinger_hosting_websites_deploy-static-site-archive-deprecated.md)	 - Deploy static site archive
* [hostinger hosting websites error-logs](hostinger_hosting_websites_error-logs.md)	 - Get website error logs
* [hostinger hosting websites generate-images](hostinger_hosting_websites_generate-images.md)	 - Generate website images
* [hostinger hosting websites image-generation-result](hostinger_hosting_websites_image-generation-result.md)	 - Get website image generation result
* [hostinger hosting websites list](hostinger_hosting_websites_list.md)	 - List websites
* [hostinger hosting websites list-setups](hostinger_hosting_websites_list-setups.md)	 - List website setups

