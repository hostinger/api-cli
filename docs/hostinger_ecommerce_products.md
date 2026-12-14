## hostinger ecommerce products

Products commands

```
hostinger ecommerce products [flags]
```

### Options

```
  -h, --help[=true|false]   help for products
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

* [hostinger ecommerce](hostinger_ecommerce.md)	 - Ecommerce commands
* [hostinger ecommerce products change-type](hostinger_ecommerce_products_change-type.md)	 - Change product type
* [hostinger ecommerce products create-digital](hostinger_ecommerce_products_create-digital.md)	 - Create digital product
* [hostinger ecommerce products create-export-link](hostinger_ecommerce_products_create-export-link.md)	 - Create product export link
* [hostinger ecommerce products create-image-upload-url](hostinger_ecommerce_products_create-image-upload-url.md)	 - Create a product image upload URL
* [hostinger ecommerce products create-physical](hostinger_ecommerce_products_create-physical.md)	 - Create physical product
* [hostinger ecommerce products delete](hostinger_ecommerce_products_delete.md)	 - Delete a product
* [hostinger ecommerce products list](hostinger_ecommerce_products_list.md)	 - List products
* [hostinger ecommerce products preview-type-change](hostinger_ecommerce_products_preview-type-change.md)	 - Preview product type change
* [hostinger ecommerce products sort-all](hostinger_ecommerce_products_sort-all.md)	 - Sort all products
* [hostinger ecommerce products update](hostinger_ecommerce_products_update.md)	 - Update a product
* [hostinger ecommerce products upload-and-attach-image](hostinger_ecommerce_products_upload-and-attach-image.md)	 - Upload and attach a product image

