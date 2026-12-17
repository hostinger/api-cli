## hostinger ecommerce orders email-invoice-archive

Email invoice archive

### Synopsis

Email the store owner a link to a ZIP of the invoices the store issued from `from` to `to`
(inclusive days): the stored PDFs, cancellation documents included, and a CSV register with each
invoice's buyer and net, tax and gross per tax rate. Returns at once; the emailed link works for 48
hours. It does not return the archive or the link and emails no one but the owner. A range spans at
most 366 days and 10000 invoices. 400 codes: invoice_archive_range_too_long,
invoice_archive_no_documents, invoice_archive_too_many_documents. 409 invoice_archive_no_owner_email.
Errors return the upstream code in `message`, as `[Ecommerce:<code>] <reason>`.

```
hostinger ecommerce orders email-invoice-archive <store_id> [flags]
```

### Examples

```
  hostinger ecommerce orders email-invoice-archive store_01J8Z5F8W9K8M4A7B3C2D1E0FG --from 2026-01-01 --to 2026-03-31
```

### Options

```
      --from string         First day of the range, YYYY-MM-DD, inclusive. The range spans at most 366 days.
  -h, --help[=true|false]   help for email-invoice-archive
      --time-zone string    IANA time zone the days are counted in. Defaults to the store's time zone, then UTC.
      --to string           Last day of the range, YYYY-MM-DD, inclusive.
  -y, --yes[=true|false]    Skip the confirmation prompt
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

* [hostinger ecommerce orders](hostinger_ecommerce_orders.md)	 - Orders commands

