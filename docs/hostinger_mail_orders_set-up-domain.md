## hostinger mail orders set-up-domain

Set up order domain

### Synopsis

Attach a domain to a mail order that is waiting for setup, which activates the
order. A mail plan bought through the billing endpoints starts in the
`pending_setup` status without a domain, and mailboxes cannot be created until
this step is done.

Find the order with the list orders endpoint (`GET /api/mail/v1/orders`) filtered
by `status=pending_setup`; a newly purchased order can take a short while to
appear. Once this call succeeds the order is `active` and mailboxes can be created
with the create mailbox endpoint (`POST /api/mail/v1/orders/{orderId}/mailboxes`).
The domain of an order cannot be changed through the API afterwards, so confirm
the order and the domain with the user before calling this endpoint.

The domain must be in your Hostinger account or have its ownership proven. A
domain that is neither returns 422 with `ERR_DOMAIN_PENDING_VERIFICATION`: use
the verify domain ownership endpoint (`POST /api/mail/v1/domains/verify-ownership`)
to get the DNS records to add, then retry once the domain is verified.

Returns 404 when the order does not exist or is not accessible to you, and 409
when the order already has a domain (`ERR_ORDER_SETUP_ALREADY_COMPLETED`) or the
domain is already used by another active email service (`ERR_ORDER_EXISTS`).

The order can be given as [order-id] or left out, in which case it comes from --order-id, HOSTINGER_ORDER_ID, the .hostinger/site.json written by `hostinger up` or `hostinger link` (hosting orders), or a prompt when run in a terminal (the only order is used without asking).

```
hostinger mail orders set-up-domain [order-id] [flags]
```

### Examples

```
  hostinger mail orders set-up-domain OR1a2b3c4d5e6f7g --domain example.com
```

### Options

```
      --domain string       Domain to attach to the order. Mailboxes of the order get addresses on this domain.
  -h, --help[=true|false]   help for set-up-domain
```

### Options inherited from parent commands

```
      --config string           Config file (default is $HOME/.hostinger.yaml)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --order-id string         Order for commands that act on an order (default: HOSTINGER_ORDER_ID, .hostinger/site.json for hosting, or a prompt)
      --username string         Hosting account for commands that act on an account (default: HOSTINGER_USERNAME, the website from --domain, or .hostinger/site.json)
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger mail orders](hostinger_mail_orders.md)	 - Orders commands

