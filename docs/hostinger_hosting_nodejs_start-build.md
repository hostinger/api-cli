## hostinger hosting nodejs start-build

Start Node.js build

### Synopsis

Start a Node.js build process using files already present on the website's file storage.

WARNING: on success this overwrites the website's existing contents and cannot be
undone — verify this is intended before calling this endpoint. A `git` build on a website
that has files and no completed Node.js build yet is also rejected with 422 until
`overwrite` is true: send it only after the user agreed.

With `source_type` `archive`, `source_options.archive_path` must point to an existing
archive file on the server (relative to the website document root). Use the
`Generate Upload URL` endpoint to obtain credentials and upload the archive first. To
auto-detect build settings from an archive before starting, first call the
`Get Node.js Build Settings from Archive` endpoint. Send `source_options.message` with a
short summary of what changed; it labels the deployment in the website's deployment
history, which otherwise shows only the archive file name.

With `source_type` `git`, `source_options` carries `owner`, `repository`, `branch` and
`installation_uuid`. Take the installation from `List Git installations` and the owner and
repository from `List Git installation repositories`; the branch is cloned at its current
head. The installation must belong to the same customer as the website.

Of the request body fields only `node_version`, `source_type` and `source_options` are
required. Leave out `app_type`, `root_directory`, `output_directory` or `build_script` when
the application does not need it: a server with no build step, for example, sends `app_type`
and `entry_file` but no `build_script` or `output_directory`. They are not filled in from
the stored build settings, so send each one the application needs on every build.

The returned build `uuid` can be used to poll progress and retrieve logs via
the `Get Node.js Build Logs` endpoint.

The website can be given as [domain] (the account username is looked up), as <username> <domain>, or left out, in which case it comes from --domain, HOSTINGER_DOMAIN, the .hostinger/site.json written by `hostinger up` or `hostinger link`, the default_domain in the config file, or a prompt when run in a terminal.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --source-options
    {
      "archive_path": "example.zip",
      "branch": "main",
      "installation_uuid": "018f5e2a-1234-7890-abcd-1234567890ab",
      "message": "Add contact form and fix mobile navigation",
      "owner": "octocat",
      "repository": "my-site"
    }

```
hostinger hosting nodejs start-build [domain] [flags]
```

### Examples

```
  hostinger hosting nodejs start-build mydomain.tld --node-version 20 --source-options @source-options.json --source-type archive
```

### Options

```
      --app-type other                  Node.js application type. Leave it out or send null for a static site: dependencies are installed, the build script runs if one is sent and the output directory is published as static files. A server application needs its type, otherwise it is not set up to run and is not restarted after the deployment; use other with `entry_file` when its framework is not listed. (one of: create-react-app, gatsby, vite, angular, react, vue, parcel, next, nuxt, nest, express, fastify, astro, svelte, svelte-kit, hono, react-router, nitro, other)
      --build-script string             Name of the package.json script that builds the application. Leave it out or send null when the application has no build step: dependencies are installed and no script is run.
      --entry-file .js                  The main entry point file for the application. It can be JavaScript (.js, `.mjs`, `.cjs`) or TypeScript (`.ts`, `.mts`, `.tsx`). A TypeScript entry file needs the `bun` runtime, because Node.js can't reliably run TypeScript.
  -h, --help[=true|false]               help for start-build
      --node-version int                Node.js version (one of: 18, 20, 22, 24)
      --output-directory build_script   Build output directory relative to the root directory. When it is left out and build_script is sent, the framework's usual directory is used: `.next` for Next.js, `.output` for Nuxt and Nitro, `dist` for NestJS, Astro, Vite, Vue, Svelte and Parcel, `build` for SvelteKit, React Router, React and Create React App, `public` for Gatsby. With an `entry_file`, only Next.js, Nuxt, Nitro, NestJS, Astro, SvelteKit and React Router get it, and only when `entry_file` is not already inside it. Send it for Angular and whenever the build writes somewhere else: otherwise the root directory itself is published, so a static site serves its source files and a server application can fail or stop responding. Leave it out or send null when there is no build step: a build with no `build_script` fails if it is sent.
      --overwrite[=true|false]          Whether the files already on the website may be deleted; this cannot be undone. The first Node.js build of a website replaces everything in its document root. When false (default), a git build on a website that has files and no completed Node.js build yet is rejected with 422; a website with only `default.php` or hidden files counts as empty. Send true only after the user agreed to replace those files. Not needed for `archive` builds.
      --package-manager string          Package manager (one of: npm, yarn, pnpm, bun)
      --root-directory string           Application root directory (where package.json is located), relative to the top level of the archive or repository. Leave it out or send null when package.json is at the top level.
      --runtime string                  JavaScript runtime that runs the application. Install and build steps still use Node.js. Omit it to keep the runtime stored in the build settings (node when none are stored). Use bun for a TypeScript entry file. (one of: node, bun)
      --source-options archive          Source-specific options. For archive send `archive_path` and a `message` describing the change. For `git` send `owner`, `repository`, `branch` and `installation_uuid`, taken from `List Git installations` and `List Git installation repositories`. (JSON, @file or -; shape in the help above)
      --source-type archive             Where the files come from: archive (an uploaded archive on the website) or `git` (a branch of a repository reachable through a Git installation). (one of: archive, git)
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

* [hostinger hosting nodejs](hostinger_hosting_nodejs.md)	 - NodeJS commands

