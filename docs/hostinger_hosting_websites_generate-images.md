## hostinger hosting websites generate-images

Generate website images

### Synopsis

Start generating one or more images from a prompt and an image type with the Hostinger
AI image generator, for any website of the hosting account, whatever its type. WordPress
does not need to be installed on the website. Use it to get original images for a website
you are building.

The generation runs asynchronously: the response is returned right away with
`status: in-progress` and a `generation_id`. Poll
GET /api/hosting/v1/accounts/{username}/websites/{domain}/content/generations/{generation_id}
every few seconds until `status` is `completed` or `failed`.

A completed generation returns temporary image URLs together with the time they expire;
download the images before then. Images are returned at exactly the requested size.
Logos are transparent images cropped to the mark and ignore the requested size. The
result gives the real `width` and `height` of each image.

Only one image generation can run per website at a time. A request sent while one is
running returns 409 and starts nothing. The 409 does not include the ID of the running
generation: if you have its `generation_id`, keep polling it; if you do not, wait for it
to finish (up to a few minutes) and then send the request again. Do not retry a 409 right
away. To get several images of the same kind, set `num_of_images` instead of sending
several requests.

Starting a generation is limited to 10 requests per minute; above that the endpoint
returns 429. Polling the result does not count towards this limit.

Provide the hosting account username and the website domain in the path. Both can be
obtained from GET /api/hosting/v1/websites (the `username` and `domain` fields). A domain
that is not a website of that account returns 404.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

```
hostinger hosting websites generate-images [domain] [flags]
```

### Examples

```
  hostinger hosting websites generate-images mydomain.tld --image-type hero --prompt 'A cozy artisan bakery interior at sunrise with fresh bread on wooden shelves'
```

### Options

```
      --color-guidance string   Colour direction for the logo type only. It is not rendered as text.
      --height int              Output height in pixels. Defaults per image type and is ignored for the logo type.
  -h, --help[=true|false]       help for generate-images
      --image-type string       Kind of image to generate. It sets the default size and cropping. (one of: hero, background, inline, gallery, product, logo)
      --num-of-images int       How many images to generate (default 1)
      --prompt string           What the image should show. For the logo type, the wordmark and mark to render.
      --style string            Style tokens appended to photographic prompts. Ignored for the logo type.
      --width int               Output width in pixels. Defaults per image type and is ignored for the logo type.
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

* [hostinger hosting websites](hostinger_hosting_websites.md)	 - Websites commands

