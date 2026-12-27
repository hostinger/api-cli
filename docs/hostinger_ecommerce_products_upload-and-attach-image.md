## hostinger ecommerce products upload-and-attach-image

Upload and attach a product image

### Synopsis

Fetch a raster image (JPEG, PNG, GIF or WebP, max 15MB) from a URL and attach it to a product in a
single call. Image downloads require HTTPS on port 443 without embedded credentials. At most one redirect
is allowed, and its destination must meet the same requirements. Private or reserved network
destinations, unsupported URLs and longer redirect chains are rejected. The image is virus-scanned
and validated by content, then stored on the CDN. Set is_thumbnail to make it the product's primary image.
Set variant_ids to make it the image of those variants instead of adding it to the product's gallery.

```
hostinger ecommerce products upload-and-attach-image <store_id> <product_id> [flags]
```

### Examples

```
  hostinger ecommerce products upload-and-attach-image store_01J8Z5F8W9K8M4A7B3C2D1E0FG prod_01J8Z5F8W9K8M4A7B3C2D1E0FG
```

### Options

```
  -h, --help[=true|false]           help for upload-and-attach-image
      --image-url string            Publicly reachable URL of a raster image (JPEG, PNG, GIF or WebP), maximum 15MB. Fetching the image requires HTTPS on port 443 without embedded credentials. At most one redirect is allowed; its destination must meet the same URL requirements. Private or reserved network destinations, unsupported URLs and longer redirect chains are rejected. The image is fetched, virus-scanned and validated by content, then stored on the CDN. SVG is not accepted. Provide either this or object_name.
      --is-thumbnail[=true|false]   When true, the image becomes the product's thumbnail (primary image). When omitted and variant_ids is not sent, it becomes the thumbnail only if the product does not have one yet.
      --object-name string          Key returned by the upload-url endpoint. Provide this instead of image_url to attach an uploaded image.
      --variant-ids strings         IDs of up to 100 of the product's variants, without duplicates. When sent, the image becomes the image_url of these variants, replacing the one they had, and the product's gallery and thumbnail stay as they are. If any variant does not belong to the product, nothing changes and the call returns 404. Cannot be combined with is_thumbnail: true.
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

* [hostinger ecommerce products](hostinger_ecommerce_products.md)	 - Products commands

