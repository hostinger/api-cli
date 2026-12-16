## hostinger preview

Share a local dev server at a temporary public URL

### Synopsis

Share a web server running on this computer at a temporary public https URL, for
example to show work in progress or to test a webhook. Anyone with the URL can open it.

The Preview runs in the foreground until Ctrl+C, or until its time runs out. Requests go
through an encrypted tunnel to the server while the command runs; nothing is uploaded
unless hPanel asks to deploy this folder (see below).

Without a port, preview looks for a dev server on localhost ports 5173, 3000, 4321,
8080, 8000, 5000, 4200 and 8888 (Jupyter's port, shared with a warning). With several, it
asks which one in a terminal and fails otherwise. --url shares another origin, such as
https://localhost:8443 or a server on your network. Ports of databases, remote shells,
debuggers and similar services (for example 22, 3306, 5432, 6379 and 9229) are never
shared from this computer, whatever address or name reaches it.

Requests reach the server with the Preview's host name in the Host header. A dev server
that only answers to its own names needs to allow .hostingerpreview.com; in Vite, set
server.allowedHosts: ['.hostingerpreview.com'] in vite.config.js. --host-header replaces
the Host header instead. Avoid localhost or an IP address there: it bypasses the dev
server's host check, and its debug consoles become public.

--ttl sets how long the Preview lasts: 24h by default, from 1h to 7d, such as 90m, 12h,
3d or 1d12h. It ends a few minutes before that, and the expiry is printed with the URL.

A Preview needs a Hostinger account: sign in with auth login, or set an API token. In a
terminal, preview opens the browser to sign in when you are not signed in. Elsewhere,
and with --json, it exits with code 77 instead. The Preview is linked to that account.

The URL is printed once the Preview answers. If that takes longer than a few seconds,
the URL is printed early with a note that it may answer 530 for a few seconds, and
"Preview ready." follows once it answers. In a terminal, a live view shows the same
steps and redraws in place. Piped output, --json, --no-input, CI, AI agents (AI_AGENT or
CLAUDECODE set) and NO_COLOR keep plain lines.

At a terminal, a QR code of the Preview's short link shows once it answers, for a
phone camera to open it. --no-qr, --json, piped output, --no-input, CI, AI agents,
TERM=dumb and terminals too narrow for it leave it out, as do terminals too short
to show it above the live view (80x24 among them), and so does a Preview the
service gives no short link; with NO_COLOR it is drawn in the terminal's own colours.

hPanel's Previews page can deploy the folder a Preview runs in, as `hostinger up` would:
a folder linked to a website (by an earlier up or `hostinger link`) goes to that website,
and a Node.js project not linked to one goes to the website picked in hPanel, and is
linked to it. hPanel shows the linked website, the project type and the folder's name.
The terminal shows the deploy, and Ctrl+C cancels it while the Preview keeps running. A
WordPress import and static files onto a Node.js app are only deployed from the
terminal. Remote deploys are off with --no-remote-deploy or --url, and in a folder that
is neither linked to a website nor a Node.js project.

--json prints one JSON object per line on stdout: {"event":"ready",...} with the URL and
"reachable" (false while it may still answer 530), {"event":"reachable"} when such a
Preview starts to answer, {"event":"paused",...}, {"event":"deploy",...} with "state"
accepted, succeeded or failed (with a "reason") for a deploy from hPanel, and
{"event":"ended",...}, which carries a "message" when the Preview failed. Logs go to
stderr.

Exit codes: 0 when stopped here (Ctrl+C or a stop signal) or expired, 2 for a usage
error such as a refused port, 77 when no account is signed in or the service refuses it,
78 when the Preview was stopped remotely or taken down, and 1 for any other failure.

```
hostinger preview [port] [flags]
```

### Examples

```
  hostinger preview
  hostinger preview 3000
  hostinger preview 3000 --ttl 3d
  hostinger preview 8080 --host-header shop.test
  hostinger preview --url https://localhost:8443
  hostinger preview --json
```

### Options

```
  -h, --help[=true|false]               help for preview
      --host-header string              Host header sent to the server (default: the Preview's host name; prefer allowing .hostingerpreview.com in the dev server)
      --json[=true|false]               Print one JSON object per event on stdout
      --no-qr[=true|false]              Do not print a QR code of the Preview's short link
      --no-remote-deploy[=true|false]   Never deploy this folder when asked from hPanel
      --ttl string                      How long the Preview lasts, from 1h to 7d (e.g. 90m, 12h, 3d) (default "24h")
      --url string                      Share this origin instead of a local port, e.g. http://192.168.1.20:8080 (http or https)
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

* [hostinger](hostinger.md)	 - Hostinger API Command Line Interface

