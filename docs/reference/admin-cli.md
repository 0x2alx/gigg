# Command line

```
gigg serve         run the server (the default when no command is given)
gigg healthcheck   exit 0 if the local server answers /healthz
gigg admin ...     first setup and recovery, directly on the data directory
gigg version       print the version (also --version, -v)
```

Any other command prints the usage and exits with status 2.

## gigg serve

Reads the configuration from the environment (see [configuration.md](configuration.md)), opens the
database in `GIGG_DATA_DIR` (applying pending migrations), and serves every configured listener until
SIGTERM or SIGINT. Exit status: 0 after a clean stop, 1 on a database or listener error, 2 on a
configuration error.

## gigg healthcheck

For container health checks. It loads the same configuration, picks a listener, and requests
`/healthz` on `127.0.0.1` at that listener's port with a 4-second timeout. Exit status 0 when the
answer is 200, 1 otherwise (the reason goes to stderr).

- It prefers an extra listener (the first by name, alphabetically) over the main one, since extra
  listeners are plain HTTP.
- If it uses a TLS main listener, it skips certificate verification (it talks to itself on
  loopback, and the certificate names the public host).
- Note: it always connects to `127.0.0.1`. A listener bound to a specific non-loopback address (for
  example `GIGG_LISTEN_INTERNAL=10.0.0.2:8080`) can't be reached that way and the check fails.

In a container (the image has no shell, so use the exec form):

```
HealthCmd=["/gigg","healthcheck"]
```

## gigg admin

`gigg admin` works directly on the database in `GIGG_DATA_DIR`, with or without the server running
(SQLite handles the concurrency). It needs the same environment as the server; with the container
image, run it inside the container:

```sh
podman exec -it gigg /gigg admin user-add admin -admin
```

General rules:

- Opening the database applies pending migrations, like `gigg serve` does.
- Messages go to stderr; only key tokens go to stdout.
- Exit status: 0 on success, 2 on a configuration error, 1 on anything else (including a wrong
  number of arguments, a bad flag or an unknown command). `gigg admin`, `gigg admin help` and
  `gigg admin -h` print the usage and exit with status 2, as does `batch` without exactly one file.
- Flags may be written before or after the positional arguments.
- Each command runs in one transaction and is recorded in the activity log with the listener `cli`
  (no acting user).
- Names: usernames are 2-32 characters of lowercase letters, digits, `-` and `_`, starting with a
  letter. Workspace and project slugs are 2-32 lowercase letters, digits and `-`, starting with a
  letter. Project keys are 2-5 capital letters or digits, starting with a letter.

### user-add

```
gigg admin user-add <username> [-agent] [-admin] [-name "Display Name"]
```

Creates a person (default) or, with `-agent`, an agent. `-admin` makes an instance admin. Agents have
no password and can't log in to the UI; they use API keys. A new person has no password until
`passwd` sets one. A new non-admin user sees nothing until given access (`member` or `access`).

```sh
gigg admin user-add admin -admin -name "Admin"
gigg admin user-add sam -name "Sam"
gigg admin user-add scout -agent -name "Scout"
```

### passwd

```
gigg admin passwd <username> [-file F]
```

Sets a person's password (12 to 256 characters) and ends all their sessions. The password is read:

- from the terminal, twice, without echo, when stdin is a terminal;
- otherwise as one line from stdin;
- with `-file F`, as the first line of that file.

Only people (`human` users) have passwords.

```sh
gigg admin passwd admin
printf '%s\n' "$NEW_PASSWORD" | gigg admin passwd sam
```

### workspace-add

```
gigg admin workspace-add <slug> <name>
```

Creates a workspace with the default statuses (Backlog, To-Do, Doing, Waiting, Done, Cancelled). If a
user with the username `<slug>` exists, they become the workspace's owner (display only).

```sh
gigg admin workspace-add acme "Acme"
```

### workspace-owner

```
gigg admin workspace-owner <workspace> <username|none>
```

Sets or clears the workspace's owner: the user whose picture marks the workspace on its chips (board
filters, gig header, tables, dashboard). Ownership grants no access.

```sh
gigg admin workspace-owner acme sam
```

### color

```
gigg admin color user|workspace <username|workspace> <#RRGGBB|none>
```

Sets or clears the colour of a user or a workspace. The colour tints everything that stands for them:
workspace chips and badges (board filters, cards, the gig header, tables, the dashboard), avatar rings
and the initials of a user without a picture.
`none` goes back to the default colour derived from the name.

```sh
gigg admin color workspace acme "#E5484D"
gigg admin color user sam none
```

### member

```
gigg admin member <workspace>[/<project>] <username> <viewer|consumer|member|manager|none>
```

Sets the user's preset in one workspace, or in one project of it (`viewer`, `consumer` or `member`),
keeping any per-permission overrides they already have there. `none` removes the user's own rule
there; access that comes from a wider rule or from groups remains. A project rule alone shows the user
that project only. See [access.md](access.md#rules-for-one-project).

```sh
gigg admin member acme sam manager
gigg admin member acme scout member
# another agent may work the gigs assigned to it in acme's website project, and nothing else of acme
gigg admin member acme/web atlas consumer
```

### access

```
gigg admin access <username> <workspace|workspace/project|all> <preset|none> [permission=allow|deny ...]
```

Sets the user's access rule for one workspace, one project (gig permissions only), or all workspaces
(`all`, which also covers workspaces created later). The rule is replaced as a whole: preset and overrides. `none` with no
overrides removes the rule. Permission names are listed in [access.md](access.md#permissions).

```sh
# member in acme, plus the runner-only permissions
gigg admin access scout acme member always_run=allow allowed_tools=allow
# read-only everywhere
gigg admin access sam all viewer
# no preset, just one override
gigg admin access sam acme none pause_runs=allow
```

### allow, deny

```
gigg admin allow <username> <workspace|workspace/project|all|each> <permission> [...]
gigg admin deny  <username> <workspace|workspace/project|all|each> <permission> [...]
```

Allows or denies permissions on the user's rule for one workspace or project, their `all` rule, or
`each` rule they have, and keeps the rest of it (preset and other overrides); `access` replaces a rule
as a whole. The user needs that rule first (`member` or `access`). The most specific rule wins, so a
deny meant for the user everywhere goes on `each`. On a project rule, the permissions a project can't
hold are skipped, and so is `shared_library` on a workspace's or project's rule (only the `all` rule
holds it). Unknown permission names are refused before anything changes. If a workspace's slug is
`all` or `each`, that word is refused as ambiguous; use the UI.

```sh
# let the agent scout manage its own errands in its workspace
gigg admin allow scout scout errands
# agents create no gigs anywhere
gigg admin deny scout each create_gigs
```

Note: groups and group rules have no CLI command; manage them from an admin's browser session (UI or
API).

### project-add

```
gigg admin project-add <workspace> <slug> <name> <KEY> [description]
```

Creates a project (board). `<KEY>` prefixes its gig keys (`WEB-1`, `WEB-2`, ...). The description
(Markdown) says what the project is about; agents get it as context with its gigs.

```sh
gigg admin project-add acme web "Website" WEB "The public website: content, design and its deploys."
```

### key-add

```
gigg admin key-add -user U [-reach W[,W/P...]] -scopes a,b [-listeners x,y] [-cidrs c] [-name N] [-days 365] [-out F]
```

Creates an API key acting as user `U`.

| Flag | Default | Meaning |
|---|---|---|
| `-user` | (required) | The user the key acts as. |
| `-reach` | none | Limit the key to these places, in order: workspaces and `workspace/project`s (slugs or ids; the user must be able to see each). The first one's workspace is the key's `current`. Without it the key follows its user: an admin user's key is an admin key (may carry `admin:*` scopes); another user's key reaches wherever the user's access does, and follows changes to it. |
| `-scopes` | (required) | Comma-separated scopes (see [api.md](api.md#scopes)). |
| `-listeners` | any | Comma-separated listener names the key works on (`main`, `internal`, ...). |
| `-cidrs` | any | Comma-separated networks (CIDR) the key works from. |
| `-name` | `cli` | Key name (1-64 characters). |
| `-days` | `365` | Lifetime in days (keys live at most 3 years). |
| `-out` | stdout | Write the token to this file (mode `0600`, replaced atomically). |

The token is shown only once. Without `-out` it is printed on stdout, but `gigg admin` refuses to print
it on a terminal: redirect stdout into the file that needs it.

```sh
gigg admin key-add -user scout -reach acme -name runner \
  -scopes workspace:read,gigs:read,gigs:work,comments:read,comments:write,runs:write \
  -listeners internal -out /run/secrets/scout.key
```

### key-rotate

```
gigg admin key-rotate <key-id> [-out F]
```

Replaces a key's secret (and prefix); the key keeps its id, scopes and restrictions. The old token stops
working at once. The new token is written like `key-add` does. Revoked keys can't be rotated.

```sh
gigg admin key-rotate 12 -out /run/secrets/scout.key
```

### key-revoke

```
gigg admin key-revoke <username> <key-name>
```

Revokes every active key of that user with that name and reports how many.

```sh
gigg admin key-revoke scout runner
```

### status-rename

```
gigg admin status-rename <workspace> <category> <new name>
```

Renames the status of a category (`backlog`, `todo`, `doing`, `waiting`, `done`, `cancelled`) in the
workspace's status template and in every project of the workspace. Another category, or one the
workspace's template has no status for, is an error and nothing changes.

```sh
gigg admin status-rename acme waiting "Needs input"
```

### batch

```
gigg admin batch <file>
```

Runs one admin command per line:

- blank lines and lines starting with `#` are skipped;
- words are separated by spaces (not tabs); `"double quotes"` group words (there is no escape
  character, so a value can't contain a double quote);
- `batch` itself is not available inside a batch file;
- each line runs in its own transaction; the batch stops at the first failing line, reports its
  line number and exits with status 1. Lines before it stay applied.

Interactive input doesn't fit a batch: give `passwd` a `-file`, and `key-add` / `key-rotate` an `-out`.

Example first setup (`setup.txt`):

```
# people and agents
user-add admin -admin -name "Admin"
passwd admin -file /run/secrets/admin-password
user-add sam -name "Sam"
user-add scout -agent -name "Scout"

# a workspace with one board
workspace-add acme "Acme"
project-add acme web "Website" WEB
member acme sam member
access scout acme member always_run=allow

# the runner's key, usable only on the internal listener
key-add -user scout -reach acme -name runner -scopes workspace:read,gigs:read,gigs:work,comments:read,comments:write,runs:write -listeners internal -out /run/secrets/scout.key
```

```sh
gigg admin batch setup.txt
```
