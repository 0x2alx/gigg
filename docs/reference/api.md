# REST API

The API lives under `/api/v1` on every listener. The web UI uses the same API and nothing else.

The OpenAPI document is generated from the handlers and served without authentication at:

- `/api/v1/openapi.json` and `/api/v1/openapi.yaml` (OpenAPI 3.1)
- `/api/v1/openapi-3.0.json` and `/api/v1/openapi-3.0.yaml` (OpenAPI 3.0)

It is the authoritative reference for request and response bodies. This page covers authentication,
conventions and the list of endpoints.

## Authentication

A request is authenticated by an API key (`Authorization: Bearer ...`) or by a browser session cookie.
If an `Authorization` header is present it is used and any cookie is ignored. Requests without either
are anonymous: only login, the OpenAPI document and `/healthz` work for them; everything else answers
401 `unauthorized`.

### API keys

```
Authorization: Bearer gigg_<prefix>_<secret>
```

A token is `gigg_`, an 8-character lowercase prefix, `_`, and 43 base64url characters (256 random
bits). The prefix is stored in clear (for lookup and display); the token is stored only as a SHA-256
hash. Any other `Authorization` scheme, or a malformed, unknown, revoked or expired key, or a key used
where its restrictions don't allow it, gets the same 401 (the server logs the actual reason).

A key acts as one user and has these properties:

| Property | Meaning |
|---|---|
| `name` | 1-64 characters. |
| `user_id` | The user the key acts as. A key never has more permissions than its user. |
| `bound` | `false`: the key follows its user's access wherever it reaches (and changes with it). `true`: it reaches only the places in `reach`. |
| `reach` | A bound key's places, in order: whole workspaces (`{"workspace_id": 3}`) and single projects (`{"workspace_id": 3, "project_id": 12}`). The first one's workspace is the key's `current`. A bound key whose places are all gone reaches nothing. On creation, `reach` is a list of `"workspace"` or `"workspace/project"` (ids or slugs; `current` is the caller's current workspace). |
| `scopes` | What kinds of operations the key may perform (at least one; see below). |
| `allowed_listeners` | Listener names the key works on (`null` = any). |
| `allowed_cidrs` | Networks (CIDR) the key works from (`null` = any). The client address is resolved as described in [configuration.md](configuration.md#client-address). |
| `expires_at` | Unix ms. Default one year after creation; at most 3 years. |

Kinds of keys:

- **Limited key** (bound): reaches only its places, whole workspaces or single projects, never more
  even when its user gets more. In them it has its user's permissions, limited by its scopes. A key
  limited to some projects of a workspace sees only those projects, with their gigs and errands, and
  none of the other workspace-level things (templates, schedules, settings), which need the whole
  workspace. Changing a limited
  key's places means making a new key.
- **Key that follows its user** (unbound, non-admin user): reaches every workspace and project its user
  can see, at the user's permissions, limited by its scopes (like the user's session, without the
  browser-only operations). Changing the user's access is enough; the key needs no change.
- **Admin key** (unbound key of an instance admin): acts as an instance admin, limited by its scopes.
  Only admin keys may carry `admin:*` scopes. A limited key of an admin user is not an admin key.

`current` names a workspace in paths (`/workspaces/current/...`): a limited key's first place's
workspace, or else (a key that follows its user, or a session) the one workspace the user owns; with
none or several, `current` is refused (422) and the workspace has to be named.

Keys are created with `gigg admin key-add`, `POST /me/keys` (keys acting as yourself, needs the
`keys:self` scope) or `POST /keys` (any user, admins with `admin:keys`). The token is returned once.
Creating a key with a key can't widen access: the new key's scopes must be a subset of the creating
key's, a limited key can only create limited keys within its own places, listener and network restrictions are inherited and can't be loosened, and the expiry is
capped at the creating key's. With `keys:self`, a key may rotate or revoke only itself and the keys it
created; rotating another key requires that key to reach no further than the caller.

The key's last use (time, listener, address) is recorded and shown in key listings.

### Scopes

Sessions carry every scope. Keys carry only their own. An operation needs both the scope and the
permission in the workspace (see [access.md](access.md#api-keys-scopes-and-permissions)).

| Scope | Gates |
|---|---|
| `workspace:read` | Reading workspaces, members, projects, statuses, labels; activity and the change feed (with `gigs:read` and `comments:read`). |
| `workspace:write` | Defining custom fields. |
| `projects:write` | Workspace settings, projects, statuses and labels (manager operations). |
| `gigs:read` | Reading gigs, runs, relations, checklists, custom fields, templates, recurring gigs, schedules, runner state, stats, summary, inbox, notifications and saved filters. |
| `gigs:work` | A consumer's actions: moving gigs between statuses of their project (and reordering), ticking checklist items, claiming, resume requests, a finish that moves the gig. |
| `gigs:write` | A producer's: creating, changing, cloning, archiving gigs; moving them to another project; relations, adding and removing checklist items, custom values; templates, recurring gigs, schedules. |
| `gigs:delete` | Moving gigs to the trash and restoring them. |
| `comments:read` | Reading comments (also needed for activity). |
| `comments:write` | Writing comments, run reports, resume comments. |
| `attachments:read` | Downloading attached files and their previews (with Download attachments). Listing them needs only `gigs:read`. |
| `attachments:write` | Attaching files, links and commits to gigs and removing them (with Add attachments; someone else's needs Delete attachments). |
| `runs:write` | Recording runs (start, progress, finish, usage); pausing and resuming runs with the `pause_runs` permission. |
| `errands:read` | Reading errands, errand templates and errand runs (without output). |
| `errands:output` | Reading an errand run's output tail (with `errands:read`). |
| `errands:write` | Making, changing, pausing, running now and deleting errands and errand templates (with the `errands` permission). |
| `errands:run` | An agent's errand executor: claiming its own due runs and reporting them. |
| `library:write` | Making, changing and deleting the shared library: shared gig templates, schedules and errand templates (with the `shared_library` permission, on a key not limited to some places; admin keys need it too). Always together with the scope of the kind: `gigs:write` for gig templates and schedules, `errands:write` for errand templates. |
| `profile:write` | Your own profile, themes and picture. |
| `keys:self` | Managing keys that act as yourself. |
| `admin:workspaces` | Creating workspaces; archiving them and setting owners; runner caps; pausing any workspace. |
| `admin:members` | Seeing how members got their access (preset, source) in member lists. Changing members also needs a browser session. |
| `admin:users` | Users, agent pictures, groups and access rules (several of these also need a browser session, see below). |
| `admin:keys` | Every user's keys. |
| `admin:audit` | The instance-wide audit log. |

Operations that work only from an admin's browser session, never with a key: setting access rules
(`PUT /users/{id}/access`, `PUT /groups/{id}/access`), creating, changing and deleting groups, adding and
removing workspace members, creating admins or setting passwords (`POST /users` with `is_admin` or
`password`, `PATCH /users/{id}` with `is_admin`, `POST /users/{id}/password`), and disabling an admin
(`PATCH /users/{id}` with `"disabled": true` on an admin). Listing or ending your own sessions and
changing your own password also need a session.

The last admin who can log in (an enabled person with a password) can't be demoted or disabled (409);
agent admins and admins without a password don't count toward that.

### Browser sessions

`POST /api/v1/auth/login` with `{"username": "...", "password": "..."}` sets the session cookie and
returns the same body as `GET /auth/me`.

- Only on a listener that serves the UI (the main listener); elsewhere 403.
- Only people (`human` users with a password, not disabled). Agents can't log in.
- Cookie: `__Host-gigg_session` (with `Secure`) when `GIGG_PUBLIC_URL` is `https://`, else
  `gigg_session`. `HttpOnly`, `SameSite=Strict`, `Path=/`.
- Sessions last 30 days and slide forward with use. `POST /auth/logout` ends the current one. Changing
  a password (yours or by an admin) ends all of that user's sessions.
- Failed logins are recorded in the audit log (`auth.login_failed`). Login is rate-limited (below), and
  at most two password checks run at a time; a request that waits more than 3 s for one gets 429.

### CSRF rules for cookie requests

A cookie-authenticated request with a method other than GET, HEAD or OPTIONS must:

1. not carry `Sec-Fetch-Site` other than `same-origin`;
2. carry an `Origin` that is this server's: the public URL's origin, or an origin with exactly the host
   and port the request was sent to when that host is an allowed host (a server reached by both its IP and
   a `.local` name works under either). Without `GIGG_PUBLIC_URL`, an origin whose host is an allowed
   host;
3. have `Content-Type: application/json` or `application/merge-patch+json`, **or** carry an
   `X-Gigg-CSRF` header with any non-empty value (for uploads).

Otherwise it gets 403 with code `csrf`. Requests with a bearer key are not subject to these rules.

## Conventions

- JSON bodies; times are UTC Unix milliseconds; ids are integers.
- Workspace references in paths (`{ws}`) are an id, a slug, or `current` (workspace keys only).
- Gig references (`{id}` under `/gigs/`) are an id or a key such as `WEB-12` (case-insensitive). A
  gig moved to another project gets a new key; the old one keeps working as an alias. A key that
  matches gigs in more than one of your workspaces answers 409 `ambiguous_key`.
- Anything outside the caller's reach answers 404, never 403, so ids can't be probed. 403 means the
  object is visible but the caller lacks a permission or scope; the `detail` names which.
- `PATCH` bodies follow JSON Merge Patch: an absent field is unchanged, `null` clears it.
- Every API response has `Cache-Control: no-store` and an `X-Request-Id` header.

### Errors

Errors are RFC 9457 `application/problem+json` with a stable `code`:

```json
{
  "type": "about:blank",
  "title": "Unprocessable Entity",
  "status": 422,
  "code": "invalid",
  "detail": "effort is low, medium, high, xhigh, max or empty",
  "errors": [{"message": "...", "location": "body.effort"}]
}
```

`errors` lists validation details when there are any. A body field the endpoint doesn't take is an
`unexpected property` item naming the field it most likely meant (`"status_id"` on a new gig:
`did you mean "status"?`), and the `detail` then lists the fields that body takes. Some errors also carry `request_id`; the
`X-Request-Id` response header is always present and matches the server log.

| Status | `code` | When |
|---|---|---|
| 400 | `bad_request` | Malformed request, bad `If-Match`, bad cursor, bad `Idempotency-Key`. |
| 401 | `unauthorized` | No or unusable credentials. |
| 401 | `bad_credentials` | Wrong username or password at login. |
| 403 | `forbidden` | Missing permission or scope, or an operation not allowed with this credential. |
| 403 | `bad_credentials` | Wrong current password when changing it. |
| 403 | `csrf` | Cookie request failing the CSRF rules. |
| 404 | `not_found` | No such object, or out of reach. |
| 405 | `method_not_allowed` | |
| 409 | `conflict` | State conflict (e.g. run already ended, cap reached, name taken). |
| 409 | `ambiguous_key` | Gig key matches several of your workspaces. |
| 409 | `in_trash` | The gig is in the trash: restore it first (only reading, deleting and restoring work on it). |
| 409 | `idempotency_in_progress` | A request with this `Idempotency-Key` is still running. |
| 409 | `idempotency_unreplayable` | The request with this `Idempotency-Key` already ran, but its answer was too large to keep. |
| 412 | `version_conflict` | `If-Match` doesn't match the current version. |
| 413 | `too_large` | Request body too large. |
| 415 | `unsupported_media_type` | |
| 421 | `bad_host` | `Host` header not an allowed host. |
| 422 | `invalid` | Validation failed. |
| 422 | `idempotency_mismatch` | `Idempotency-Key` reused for a different request. |
| 423 | `paused` | Gig runs are paused for the workspace (claim, run start). |
| 429 | `rate_limited` | Rate limit hit. |
| 429 | `too_many_streams` | Too many open event streams. |
| 500 | `internal` | Server error. |
| 503 | `unavailable` | The database failed while checking the credential (not a logout). Comes with `Retry-After`; try again. |

### Versions, ETag and If-Match

Versioned objects (gigs, comments, workspaces, projects, statuses, labels, users, groups, templates,
schedules, recurring gigs, custom fields, errands, errand templates, keys, runner settings) have a `version` that increases with every change.
Responses that return a single versioned object (for example `GET /gigs/{id}`, gig writes, a
successful claim, `GET /me`) carry `ETag: "<version>"`; the `version` field in the body is the same number.

Write endpoints that accept `If-Match` (see the OpenAPI document; e.g. `PATCH /gigs/{id}`,
`POST /gigs/{id}/move`, `PATCH /comments/{id}`, `PATCH /me`, `PATCH /workspaces/{ws}`,
`PUT /templates/{id}`) take `"N"`, `W/"N"` or `*`. Without the header (or with `*`) the write is
unconditional. If the version differs, the answer is 412 `version_conflict`: reload and retry.

### Replacing with PUT

A `PUT` takes the body its `GET` returns, edited: the read-only fields in it (`id`, `version`,
`created_at`, use counts, names joined from other objects and the like: whatever the answer has and
the request doesn't take) are ignored, so a read-edit-write needs no clean-up. Any other unknown
field is still refused (422), so a misspelt one doesn't pass unnoticed. A recurring gig's body
names its template (`template_id`), so its content comes from that template: change the content
with `PUT /templates/{id}`, or drop `template_id` to write it to the current template.

### Idempotency

Any authenticated `POST` may carry `Idempotency-Key` (1-200 printable ASCII characters):

- A repeat with the same key by the same principal (the same key, or the same user's session) within
  24 hours gets the stored response (status, body, `Content-Type`, `ETag`, `Location`) with
  `Idempotent-Replayed: true`, and the request does not run again.
- The same key with a different request (method, path, query or body) answers 422
  `idempotency_mismatch`. A repeat while the first is still running answers 409
  `idempotency_in_progress`.
- Not stored: responses with status 500 or above (the request didn't complete, so a repeat runs it
  again) and anything beyond 2000 stored responses per principal. A response body over 256 KiB isn't
  stored either, but the key is: a repeat answers 409 `idempotency_unreplayable` instead of running
  the request a second time. The request body is held for comparison up to the route's own limit
  (1 MiB for JSON routes, the upload limit on file and picture uploads); a larger one is refused
  (413) before any more of it is read.
- Ignored on routes that carry credentials: paths under `/auth/`, `/keys`, `/me/keys`, `/users`,
  paths containing `/password` and paths ending in `/rotate`.

### Pagination

| Endpoint family | Parameters | Order |
|---|---|---|
| Gig lists (`/workspaces/{ws}/gigs`, `/projects/{p}/gigs`) | `limit` (default 50, max 500), `cursor` (pass back `next_cursor`; absent when there is no more) | board order, or `sort` |
| Activity (`/workspaces/{ws}/activity`, `/audit`) | `limit` (default 100, max 500), `before_id` | newest first |
| Change feed (`/workspaces/{ws}/changes`) | `after_id` (an id or `latest`), `limit` (default 100, max 500); response `next_after_id`, `more` | oldest first |
| Comments (`/gigs/{id}/comments`) | `since_id`, `limit` (default and max 500) | oldest first |
| Runs (`/workspaces/{ws}/runs`) | `limit` (default 200, max 500), `status`, `started_since` | newest first |
| Errand runs (`/errands/{id}/runs`) | `limit` (default 50, max 200), `before` (a run id) | newest first |
| Notifications | `limit` (default 50, max 200), `unread` | newest first |

Note: the gig `cursor` is an opaque string (currently an offset), so pages can shift if gigs change
between requests.

### Rate limits

Fixed one-minute windows, counted in memory per process. A client address is one IPv4 address or one
IPv6 /64 network:

| Who | Limit |
|---|---|
| Each API key | 300 requests per minute |
| Each browser session | 600 requests per minute |
| Anonymous requests, per client address | 120 per minute |
| Requests with an invalid key, per client address | 30 per minute (then 429 before any lookup) |
| Login, per address and username | 5 per minute |
| Login, per username | 20 failures per minute; then only addresses with no failure for that username this minute may try |
| Login, per address | 30 per minute |
| Password changes, per user | 5 per minute |
| Open event streams, per user | 24 at a time |

Over the limit: 429 `rate_limited`. Note: an MCP tool call is one request to `/mcp` plus one or more
in-process API calls, each counted against the key.

### Live updates (Server-Sent Events)

`GET /api/v1/workspaces/{ws}/events` (not in the OpenAPI document) streams the workspace's activity
as `text/event-stream`, with the same visibility as the change feed (viewer, and the scopes
`workspace:read`, `gigs:read`, `comments:read`):

- each entry is `event: activity`, `id: <activity id>`, `data: <activity item JSON>`; entries the
  caller made carry `request_id` (the `X-Request-Id` of the request behind them), so a client can
  recognise the echo of its own writes; other people's entries never do (the change feed works the same);
- it starts after `Last-Event-ID`, else after `?after_id=` (an id or `latest`), else from now;
- the stream begins with `retry: 3000`, sends a `: ping` comment every 25 s, and ends after 2 minutes;
  clients reconnect with `Last-Event-ID` (and are authenticated again);
- at most 24 open streams per user.

Instance admins see key, member and access events; others don't, and edited or deleted comment text is
removed from their entries.

Entries belong to one project. A gig moved to another project logs `gig.moved` in the target project
and `gig.moved_out` (only `old_key` in its data) in the project it left, so someone who sees only the
old project still learns that the gig is gone. A gig's own history (`/gigs/{id}/activity`) leaves
`gig.moved_out` out.

## Endpoints

Paths are relative to `/api/v1`. "Admin" means an instance admin (with the matching `admin:*` scope
when using a key); "managers" means the `manage_workspace` permission. Other permission requirements are
in [access.md](access.md).

### auth

| Method | Path | Purpose |
|---|---|---|
| POST | `/auth/login` | Log in (sets the session cookie). |
| POST | `/auth/logout` | Log out. |
| GET | `/auth/me` | Who am I: user, workspaces with permissions, capabilities, key scopes and restrictions, listener. |
| POST | `/auth/password` | Change your password (session only; ends every session). |
| GET | `/auth/sessions` | Your browser sessions (session only). |
| DELETE | `/auth/sessions/{id}` | End one of your sessions (session only). |

### profile

| Method | Path | Purpose |
|---|---|---|
| GET | `/me` | Your profile. |
| PATCH | `/me` | Change your display name, description, colour, preferences. `preferences` is merged by top-level key: each key given replaces that preference, `null` removes it, the others stay (leaving a key out no longer removes it). |
| GET | `/me/keys` | Keys acting as you. |
| POST | `/me/keys` | Create a key acting as you (never wider than the credential used). |
| POST | `/me/keys/{id}/rotate` | Replace one of your keys' secret. |
| DELETE | `/me/keys/{id}` | Revoke one of your keys. |
| GET | `/me/themes` | Your custom themes and selection. |
| PUT | `/me/themes/{theme_id}` | Save a custom theme (at most 50; the oldest go). |
| DELETE | `/me/themes/{theme_id}` | Delete a custom theme. |
| PUT | `/me/themes-selection` | Choose your theme and the match-the-system switch. |
| PUT | `/me/avatar` | Upload your picture (PNG, JPEG, WebP or GIF, up to 2 MB; centre-cropped to a square and stored as a 256 px PNG). |
| DELETE | `/me/avatar` | Remove your picture. |

### me

| Method | Path | Purpose |
|---|---|---|
| GET | `/me/filters` | Your saved filters. |
| POST | `/me/filters` | Save a filter: `query` holds the gig list filters by name, `field.<field id>` for a custom field filter and `cols` (comma-separated: `epic` and `summary` for the optional built-in columns, then field ids) for the table's columns. |
| PUT | `/me/filters/{id}` | Replace a saved filter. |
| DELETE | `/me/filters/{id}` | Delete a saved filter. |
| GET | `/me/notifications` | Your notifications: mentions and assignments, and for the gigs you're assigned to or follow, reports, questions, failed runs and missed windows, as your bell preferences allow (`bell_finished` default off; `bell_problems`, `bell_assigned`, `bell_mentioned`, `bell_missed` default on; `follow_own_gigs`, default on, makes you follow the gigs you create). |
| POST | `/me/notifications/read` | Mark notifications read (`ids`, or `all`). |

### users

| Method | Path | Purpose |
|---|---|---|
| GET | `/permissions` | Every permission, preset and role, and the rule order. |
| GET | `/users` | All users (admin), or the members of your workspaces. |
| GET | `/users/{id}` | A user's profile. |
| POST | `/users` | Create a person or agent (admin). |
| PATCH | `/users/{id}` | Change a user's profile, admin flag or disabled state (admin). |
| POST | `/users/{id}/password` | Set a person's password (admin, session only; ends their sessions). |
| GET | `/users/{id}/sessions` | A user's sessions (admin). |
| DELETE | `/sessions/{id}` | End any session (admin). |
| GET | `/users/{id}/access` | A user's rules and resolved permissions per workspace, with sources (admin). |
| PUT | `/users/{id}/access` | Set or remove one of a user's rules (admin, session only). |
| GET | `/groups` | Groups with members and rules (admin). |
| POST | `/groups` | Create a group (admin, session only). |
| PATCH | `/groups/{id}` | Rename a group and/or replace its members (admin, session only). |
| DELETE | `/groups/{id}` | Delete a group (admin, session only). |
| PUT | `/groups/{id}/access` | Set or remove one of a group's rules (admin, session only). |
| GET | `/users/{id}/avatar` | A user's picture (PNG). |
| PUT | `/users/{id}/avatar` | Set an agent's picture (admin). |
| DELETE | `/users/{id}/avatar` | Remove an agent's picture (admin). |

### keys

| Method | Path | Purpose |
|---|---|---|
| GET | `/keys` | Every key (admin). |
| POST | `/keys` | Create a key for any user (admin). |
| GET | `/keys/{id}` | One key (admin). |
| POST | `/keys/{id}/rotate` | Replace any key's secret (admin). |
| DELETE | `/keys/{id}` | Revoke any key (admin). |

### workspaces

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces` | Workspaces in reach. |
| POST | `/workspaces` | Create a workspace (admin). |
| GET | `/workspaces/{ws}` | A workspace. |
| PATCH | `/workspaces/{ws}` | Change a workspace (managers: name, colour, description, status template; admins: archive, owner). |
| GET | `/workspaces/{ws}/members` | Members and roles. |
| PUT | `/workspaces/{ws}/members/{user}` | Add a member or change their preset (admin, session only). |
| DELETE | `/workspaces/{ws}/members/{user}` | Remove a member's own rule (admin, session only; also unassigns them if they lose access). |
| PUT | `/projects/{p}/members/{user}` | Give a user one project (`{"role": "viewer\|consumer\|member"}`, keeping their overrides there) or change it (admin, session only). |
| DELETE | `/projects/{p}/members/{user}` | Remove a user's own rule for one project (admin, session only; unassigns them from gigs there they can no longer see). |
| GET | `/workspaces/{ws}/activity` | Activity, newest first. |
| GET | `/workspaces/{ws}/changes` | Change feed: activity after an id, oldest first. |
| GET | `/workspaces/{ws}/events` | The same as a Server-Sent Events stream (see above; not in OpenAPI). |
| GET | `/workspaces/{ws}/summary` | Plain-text board summary: per project, each status with up to 5 gigs; a last line names your gigs in Doing with no progress for 24 hours, when there are any. |
| GET | `/workspaces/{ws}/stale` | Your gigs in a Doing status with no progress for `hours` (default 24): `{items: [{key, title, status, last_progress_at, hours}], total}`, at most 20, oldest first. Progress is a comment, report or question, a checklist tick or untick, a status change, or a run finishing, by anyone; every gig carries it as `last_progress_at` (its creation time when there is none yet). |

### labels

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces/{ws}/labels` | A workspace's labels. |
| POST | `/workspaces/{ws}/labels` | Create a label (managers). |
| PATCH | `/labels/{id}` | Change a label (managers). |
| DELETE | `/labels/{id}` | Delete a label and remove it from every gig (managers). |

### projects

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces/{ws}/projects` | Projects in reach. |
| POST | `/workspaces/{ws}/projects` | Create a project (managers). |
| GET | `/projects/{p}` | A project. |
| PATCH | `/projects/{p}` | Change a project (managers). |
| DELETE | `/projects/{p}` | Delete an empty project (managers). It can't be restored; its slug and key are free for a new project (the key stays taken while moved gigs still answer to old keys with it). |
| GET | `/projects/{p}/board` | The board: statuses with their gigs, the workspace's labels, and `epics`: the epics those gigs belong to (the nearest one above each gig, maybe in another project), each with `id`, `key`, `project_id`, `title`, `color` and `gigs` (the ids of its gigs on this board). An epic you can't see is left out. Up to 5000 unarchived gigs; past that, `truncated: true` (the rest are in gig lists). |
| GET | `/projects/{p}/statuses` | Statuses in board order. |
| POST | `/projects/{p}/statuses` | Add a status (managers). |
| POST | `/projects/{p}/statuses/reorder` | Set the order of statuses (managers). |
| PATCH | `/statuses/{id}` | Change a status (managers). |
| DELETE | `/statuses/{id}` | Delete an empty status (managers). |

### gigs

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces/{ws}/gigs` | Gigs across a workspace (filters combine). |
| GET | `/projects/{p}/gigs` | A project's gigs (filters combine). |
| POST | `/projects/{p}/gigs` | Create a gig; `subgigs` (`{title, blocks_parent}`) and `relations` (`{gig, direction}`) are created with it, in one transaction. |
| GET | `/gigs/{id}` | A gig, by id or key. |
| PATCH | `/gigs/{id}` | Change a gig's fields (`null` clears). `epic` (true/false) marks the gig as an epic: it stands out on the board, and its subgigs are placed together there; runners and claims ignore it. It is set at creation too, and a clone keeps it. |
| POST | `/gigs/{id}/move` | Move a gig: status, position, or another project of the workspace. Without `position`, a gig that enters another status goes right after the gigs of its epic there, else to the bottom; one that stays keeps its place. A new gig, and a gig whose new `parent_id` puts it under another epic, is placed the same way (the latter stays put when its status has none of that epic's gigs). |
| POST | `/gigs/{id}/clone` | Copy a gig (optionally into another project): content, labels, assignees, followers, dates, custom field values, and the checklist unticked. |
| DELETE | `/gigs/{id}` | Move a gig to the trash. |
| POST | `/gigs/{id}/restore` | Restore a gig from the trash. |
| POST | `/gigs/{id}/archive` | Archive a gig (off the board and lists; not trash). |
| POST | `/gigs/{id}/unarchive` | Bring an archived gig back. |
| GET | `/gigs/{id}/follow` | Whether you follow a gig (`following`) and who does (`followers`). |
| PUT | `/gigs/{id}/follow` | Follow a gig yourself (anyone who sees it may; `gigs:read` is enough). Its bells come to you as your bell preferences allow. |
| DELETE | `/gigs/{id}/follow` | Stop following a gig. Setting other people's follows is an edit: `followers` on create or `PATCH`. |
| PUT | `/gigs/{id}/snooze` | `{"until": ms}` (in the future, at most a year ahead), or `{}` for "until something changes": snoozes a gig for you alone (anyone who sees it may; `gigs:read` is enough; 409 in the trash). It changes only what the web board and table show you: claims, notifications, the Inbox and the gig lists don't read it. A comment, a status change or a run starting or ending ends every snooze on the gig. |
| DELETE | `/gigs/{id}/snooze` | End your snooze on a gig. |
| GET | `/me/snoozes` | Your snoozes still in force (`gig_id`, `workspace_id`, `project_id`, `until`, `snoozed_at`), on gigs you can still view. |
| POST | `/projects/{p}/archive-done` | Archive done and cancelled gigs finished more than N days ago (`older_than_days`); `category` (`done` or `cancelled`) limits it to one. |
| PUT | `/gigs/{id}/summary` | Replace the gig's summary: `{"summary_md": "..."}`, Markdown, at most 1500 characters (more is a 422); empty clears it. Needs `work_gigs` and `gigs:work`, like a checklist tick. The gig then carries `summary_md`, `summary_at` and `summary_by` (null when there is none). Setting the same text again only stamps the time. The text's changes are in the gig's activity; no notification, and the version doesn't change. |
| POST | `/gigs/{id}/resume` | Ask for the gig's agent session to be resumed (records the request, moves the gig to todo). |
| GET | `/gigs/{id}/activity` | A gig's history (old values included). |
| GET | `/gigs/{id}/relations` | Gigs this one blocks, is blocked by, or relates to, each with its `status_name`, `status_category` and `workspace_id`. A gig you can't see comes with `hidden: true`, its id 0 and no key, title, status or workspace (`open` only when it blocks this gig). |
| POST | `/gigs/{id}/relations` | Link two gigs (`blocks`, `blocked_by`, `relates`), in one workspace or across two: needs `edit_gigs` on this gig and a view of the other (see [access.md](access.md#dependencies-across-workspaces)). |
| DELETE | `/gigs/{id}/relations` | Unlink two gigs (`?gig=...&direction=...`). |
| GET | `/gigs/{id}/checklist` | A gig's checklist. |
| POST | `/gigs/{id}/checklist` | Append checklist items. |
| PATCH | `/gigs/{id}/checklist/{item}` | Edit, tick/untick or move an item. |
| DELETE | `/gigs/{id}/checklist/{item}` | Remove an item. |
| GET | `/inbox` | Gigs waiting for a human (category `waiting`) across your workspaces, with the latest question and `read` per item (you marked it read and nothing new arrived since: a question, a report or a new wait), plus `unread`, the count of the others. |
| POST | `/inbox/read` | `{"gigs": [id or key, ...], "read": true\|false}` (1 to 500): marks those Inbox items read or unread for you alone. Every gig must be one you can view, or nothing is marked (404). Mark all read sends the ids it lists, so an item that arrived since stays unread. |

Gig list filters: `project` (workspace list only), `status`, `category`, `label`, `priority_min`,
`assignee`, `created_by`, `q` (text in titles, descriptions and comments), `due_before`,
`updated_since`, `include_deleted`, `deleted`, `archived` (`only` or `include`), `parent`, `blocked`,
`recurring` (`hide` leaves out the gigs a recurring gig made, `only` keeps just those; default all),
`always_run` (`hide` leaves out the always-run gigs, `only` keeps just those; default all),
`epic` (`hide` leaves out the epics, `only` keeps just those; default all),
`snoozed` (`hide` leaves out the gigs you snoozed, `only` keeps just those; default and `include`: all),
`field` (`<field id>:<value>`, repeatable up to 20, all must hold: a select field equals the option, a
checkbox is `true` or `false`, a number is `8` or a comparison `>=3`, `<=3`, `>3`, `<3`, `=3`, a text or URL
field contains the value, case-insensitive; an empty value matches gigs without a value; a date field or a
field of another workspace is a 422),
`sort` (`board`, or a comma list of `priority`, `due`, `created`, `updated`, `number`, `title`, each
optionally prefixed with `-` for descending), `limit`, `cursor`.


A subgig carries `parent_id` and `parent_key` (its parent's key; absent on a top-level gig).

Every gig carries `last_run` (absent when it never ran): its latest run in brief (`id`, `status`,
`worker_user_id`, `started_at`, `heartbeat_at`, `ended_at`, `model`, `progress_pct`, `progress_note`,
`error_reason`). In gig lists and on the board (`GET /projects/{p}/board`), a gig in a Waiting status
also carries `question` when the caller has `comments:read`: the gig's latest `question` or `report`
comment, until someone other than its author comments after it (an answer clears it; the author's own
follow-ups don't): `comment_id`, `author_id`, `created_at`, `kind` (`question` or `report`), `text` (its
Markdown cut to 280 characters).

### comments

| Method | Path | Purpose |
|---|---|---|
| GET | `/gigs/{id}/comments` | A gig's comments, oldest first, with author facts. |
| POST | `/gigs/{id}/comments` | Comment (Markdown; `kind` = `comment`, `report` or `question`). |
| PATCH | `/comments/{id}` | Edit your comment (the old text stays in the history). |
| DELETE | `/comments/{id}` | Delete a comment (yours, or any as a manager). |

### attachments

Files, links and commits on a gig (see the [guide](../guide/attachments.md)). Listing needs `gigs:read`
and view; a file's bytes (`/file`, `/thumb`) need `attachments:read` and Download attachments; adding
and removing your own need `attachments:write` and Add attachments; removing someone else's needs
Delete attachments. A gig in the trash lists none and serves none until it is restored.

| Method | Path | Purpose |
|---|---|---|
| GET | `/gigs/{id}/attachments` | A gig's attachments, oldest first, with the workspace's `file_max`, `quota` and `used` (bytes). |
| POST | `/gigs/{id}/attachments?filename=…&label=…&run_id=…` | Attach a file: the request body is the file, any content type (a cookie request needs the `X-Gigg-CSRF` header). The server sniffs the type from the bytes. 413 `too_large` over the workspace's file size limit or quota. |
| POST | `/gigs/{id}/attachments/link` | Attach a link (`{"kind":"link","value":"https://…"}`) or a commit (`{"kind":"commit","value":"<7-64 hex>"}`), with an optional `label` and `run_id`. |
| GET | `/attachments/{id}` | One attachment. |
| GET | `/attachments/{id}/file` | The file. Images (PNG, JPEG, GIF, WebP, AVIF, BMP), video (MP4, WebM) and audio (MP3, M4A, Ogg, WAV) are served inline with their type; Markdown and text inline as `text/plain; charset=utf-8`; everything else (TIFF and HEIC included) as `application/octet-stream` with `Content-Disposition: attachment`. `?download=true` makes any file a download. Range requests work (`206`, for seeking in video). Every response carries a sandbox `Content-Security-Policy` and an `ETag` (`If-None-Match` gives 304). |
| GET | `/attachments/{id}/thumb` | An image's preview (JPEG, or PNG when it has transparency; at most 480 px a side), when `has_thumb`: PNG, JPEG, GIF, WebP, BMP and TIFF up to 4096 × 4096 pixels. AVIF and HEIC get none. |
| DELETE | `/attachments/{id}` | Remove an attachment (yours, or any with Delete attachments). |
| GET | `/workspaces/{ws}/attachment-limits` | The workspace's `file_max`, `quota`, `used`, and `custom` (either differs from the default). |
| PUT | `/workspaces/{ws}/attachment-limits` | Set them (admins with `admin:workspaces`): `{"file_max": bytes or null, "quota": bytes or null}`; null is the default (10 MiB, 1 GiB). `file_max` is at most 50 MiB, `quota` at most 1 TiB. |

An attachment has `id`, `gig_id`, `run_id`, `kind` (`file`, `link`, `commit`), `label`, `value` (the URL
or commit id), `filename`, `mime` (the sniffed type), `size`, `width` and `height` (images), `inline`,
`has_thumb`, `created_by`, `created_by_username`, `key_id` and `created_at`. Gigs carry
`attachment_count`. The activity actions are `attachment.created` and `attachment.deleted`.

### fields

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces/{ws}/fields` | Custom gig fields. |
| POST | `/workspaces/{ws}/fields` | Add a custom field. |
| POST | `/workspaces/{ws}/fields/reorder` | Set the order of the workspace's fields: `{"ids": [...]}`, every field id in the new order. |
| PUT | `/fields/{id}` | Rename a field or change its options. |
| DELETE | `/fields/{id}` | Remove a field and its values. |
| PATCH | `/gigs/{id}/custom` | Set or clear (`null`) a gig's custom values, keyed by field id. |

### templates

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces/{ws}/templates` | Gig templates (`?project=` for those usable in a project). |
| POST | `/workspaces/{ws}/templates` | Save a template. |
| GET | `/shared/templates` | The shared gig templates (every workspace can use them). Needs `gigs:read` and a view of at least one whole workspace; otherwise the list is empty. |
| POST | `/shared/templates` | Save a shared gig template (`shared_library`; see [access.md](access.md#the-shared-library)). |
| GET | `/templates/{id}` | A template. |
| PUT | `/templates/{id}` | Replace a template. |
| DELETE | `/templates/{id}` | Delete a template. |
| POST | `/templates/{id}/use` | Create a gig from a template. |
| POST | `/templates/{id}/make-shared` | Make a workspace gig template shared: see [Make shared](#make-shared). |

### recurrence

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces/{ws}/recurrences` | Recurring gigs (each pairs a template with a schedule). |
| POST | `/projects/{p}/recurrences` | Create a recurring gig; `"paused": true` creates it paused. |
| GET | `/recurrences/{id}` | A recurring gig with its next five occurrences. |
| POST | `/recurrences/{id}/make-now` | Make the next occurrence's gig now (201, the gig): its window starts now and is as long as a scheduled one; the schedule carries on after it. Same permissions as `PUT`; 422 when it has ended, 409 when that occurrence already has its gig. |
| PUT | `/recurrences/{id}` | Replace a recurring gig; the next occurrence is recomputed from now (an occurrence already made is never made again). The editor becomes its owner, so this needs `create_gigs` too; new timing changes the shared schedule and needs what `PUT /schedules/{id}` needs. |
| DELETE | `/recurrences/{id}` | Stop a recurring gig. Its gigs stay; `?template=true` / `?schedule=true` also delete its template / schedule (409 and nothing deleted while another recurring gig uses it). |
| GET | `/workspaces/{ws}/schedules` | Schedules (named timing; `minutes`/`hours` ones are for errands only). |
| POST | `/workspaces/{ws}/schedules` | Make a schedule. |
| GET | `/shared/schedules` | The shared schedules (every workspace can use them). Needs `gigs:read` and a view of at least one whole workspace; otherwise the list is empty. |
| POST | `/shared/schedules` | Make a shared schedule (`shared_library`). |
| GET | `/schedules/{id}` | A schedule. |
| PUT | `/schedules/{id}` | Replace a schedule (every recurring gig and errand on it follows; with errands on it, this also needs `errands`). |
| DELETE | `/schedules/{id}` | Delete a schedule no recurring gig or errand uses. |
| POST | `/schedules/{id}/make-shared` | Make a workspace schedule shared: see [Make shared](#make-shared). |

### errands

Commands an agent's executor runs on a schedule, sandboxed, with a run history and no gigs (see
[the guide](../guide/errands.md)). Reading needs view and `errands:read`; changing needs the `errands`
permission and `errands:write`; `unsandboxed: true` also needs `errand_unsandboxed`. A change by someone
without `errand_unsandboxed` turns the flag off (on a template other errands share: on a sandboxed copy for
that errand); they can't resume or run-now a no-sandbox errand, retime its schedule, or `PUT` a no-sandbox
template directly (403: edit an errand that uses it instead).
`command_set_by` changes only with the command text; `unsandboxed_set_by` is who turned the sandbox
off. Sending a `host` errand's output to gigg needs the command's author or `manage_workspace`; changing
an errand's worker needs `manage_workspace`; its failure gig, the worker or `manage_workspace`.

| Method | Path | Purpose |
|---|---|---|
| GET | `/workspaces/{ws}/errands` | Errands, failing first, each with its schedule in words, next slot and last run. |
| POST | `/workspaces/{ws}/errands` | Make an errand: `template_id` or content (`name`, `command`, `timeout_s` 10-43200 (default 300; another value needs `run_timeout`), `output` `gigg`/`host`, `unsandboxed`), `schedule_id` or `rule` (`freq` `minutes`/`hours`/`daily`/`weekly`/`monthly`, `interval`, `weekdays`, `month_day`, `tz`, `window_start`, `window_minutes`), `worker` (default you; someone else needs `manage_workspace`), `on_failure_gig`, `paused`. |
| GET | `/errands/{id}` | An errand. |
| PATCH | `/errands/{id}` | Change an errand (`If-Match`); content fields change its template, shared by the template's other errands. |
| DELETE | `/errands/{id}` | Delete an errand and its runs (its template and schedule stay). |
| POST | `/errands/{id}/pause`, `/errands/{id}/resume` | Pause; resume from the next slot (no catch-up). |
| POST | `/errands/{id}/run-now` | Run once at the executor's next poll. |
| GET | `/errands/{id}/runs?before=&limit=` | Runs, newest first. |
| GET | `/errand-runs/{id}` | One run; `output_tail` only with `errands:output`. |
| GET, POST | `/workspaces/{ws}/errand-templates` | Errand templates. |
| GET, POST | `/shared/errand-templates` | The shared errand templates. Reading needs `errands:read` and a view of at least one whole workspace (otherwise the list is empty); making one needs `shared_library`. |
| GET, PUT, DELETE | `/errand-templates/{id}` | An errand template (delete: none uses it). |
| POST | `/errand-templates/{id}/make-shared` | Make a workspace errand template shared: see [Make shared](#make-shared). |
| POST | `/workspaces/{ws}/errands/claim` | The executor (view and `errands:run`, own errands only; no Errands permission needed): start due runs, at most `limit` (optional body, 0-100, 0 or absent for all; its free slots), the rest stay due. Returns `items` (run id, command, timeout, output, unsandboxed, `command_set_by`, `unsandboxed_set_by`) and `paused`. Older missed slots are recorded as `missed`; a slot while the previous run is going as `skipped`. |
| POST | `/errands/claim` | The same over every workspace and project in reach, own workspace first: `items`, `paused` (true only when every workspace is) and `paused_workspaces` (slugs skipped). |
| POST | `/errand-runs/{id}/finish` | The executor reports a run: `status` `ok`/`failed`/`timeout`, `exit_code`, `duration_ms`, `output_tail` (last 64 KiB, cut on a character boundary if longer; dropped for `host` output), `output_bytes`, `error` (at most 1000 characters). Only the errand's worker, with `errands:run`, and with the errand in reach like `GET /errand-runs/{id}` (its project, or the whole workspace for an errand without one; otherwise 404). Returns whether the errand became failing or recovered. |

### runs

See [runner-protocol.md](runner-protocol.md) for how these fit together.

| Method | Path | Purpose |
|---|---|---|
| POST | `/workspaces/{ws}/gigs/claim` | Take the next matching gig and move it, atomically (204 when nothing matches). |
| POST | `/gigs/claim` | The same across every workspace and project in reach (see [runner-protocol.md](runner-protocol.md#claiming)). |
| GET | `/gigs/{id}/runs` | A gig's runs, newest first. |
| POST | `/gigs/{id}/runs` | Record that a worker started on the gig. |
| GET | `/runs/{id}` | A run with its timeline. |
| POST | `/runs/{id}/progress` | Heartbeat and an optional progress note. |
| POST | `/runs/{id}/finish` | Close a run, store the report, move the gig if asked. |
| POST | `/runs/{id}/usage` | Record a finished run's share of the account's usage meter (once). |
| GET | `/workspaces/{ws}/runs` | Runs in a workspace, newest first. |
| GET | `/workspaces/{ws}/stats` | Runs, cost and gigs since a time. |
| GET | `/runner` | Runner caps, pause state and the last 24 hours, per workspace in reach. |
| GET | `/workspaces/{ws}/runner` | The same for one workspace. |
| PATCH | `/workspaces/{ws}/runner` | Change a workspace's gig caps (admin). |
| POST | `/runner/pause` | Pause new gig runs and errand runs in some or all workspaces (admin, or `pause_runs`); `gigs`/`errands` (default true) pick the boxes. Errands stay paused until resumed. |
| POST | `/runner/resume` | Lift the pause (admin, or `pause_runs`); `gigs`/`errands` as above. |

### Make shared

`POST /schedules/{id}/make-shared`, `POST /templates/{id}/make-shared` and
`POST /errand-templates/{id}/make-shared` turn a workspace's item into a shared one in one transaction
and merge its identical copies into it. Body: `{"dry_run": true}` returns the plan and changes nothing;
without it (or `false`) the move is made and the same shape comes back with `shared` filled in. The
optional `expect_copies` (a list of ids, the `copies` of the plan the caller reviewed) ties the move to
that plan: when the copies computed inside the transaction are others (a copy appeared, or one was
skipped or stopped being identical), nothing happens and the answer is 409 (`the copies changed; review
the plan again`). An empty list expects no copies; omitted, nothing is compared. A dry run ignores it.
The MCP tool `make_shared` wraps these calls: it plans by default and only confirms with `expect_copies`.

```json
{
  "kind": "schedule", "dry_run": true, "new_name": "Mornings",
  "source":  {"id": 12, "workspace_id": 1, "workspace": "Atlas", "name": "Mornings", "recurring_gigs": 1, "errands": 0},
  "copies":  [{"id": 15, "workspace_id": 2, "workspace": "Meridian", "name": "Mornings B", "recurring_gigs": 2, "errands": 1}],
  "skipped": [{"id": 19, "workspace_id": 3, "workspace": "Scout", "name": "Mornings", "reason": "no Recurring gigs permission in Scout", "recurring_gigs": 0, "errands": 0}],
  "users":   [{"kind": "recurring_gig", "id": 7, "workspace_id": 1, "workspace": "Atlas", "project_id": 4, "label": "Weekly review · Mornings", "from": 12}],
  "moved": 4, "deleted": 2
}
```

- It creates the shared item from the source's content, repoints every live recurring gig and errand
  that uses the source or a copy to it (a gig template: only recurring gigs; an errand template: only
  errands; a schedule: both), then deletes the source and the copies. A copy that is skipped stays, with
  its users.
- **Identical** means equal content; the id, workspace, name, timestamps, creator and version never
  count. Schedule: every timing field. Gig template: project, title, description, priority, colour,
  labels, checklist, subgigs, custom values, followers, model, effort, `always_run`, `allowed_tools`
  (order ignored), auto-archive and run timeout (not the assignees: a recurring gig keeps the assignees
  it took from its template, as its own). Errand template: description, command, timeout, output and
  `unsandboxed`, and who set the command and who turned the sandbox off (`command_set_by`,
  `unsandboxed_set_by`): a copy written or unsandboxed by someone else is not identical, so it is not
  merged.
- The caller needs `shared_library` and, on a key, the `library:write` scope and the scope of the kind
  (`gigs:write`; `errands:write` for an errand template) (as for `POST /shared/...`; a dry run needs
  them too). For the source it needs what deleting it needs in its workspace (403 otherwise), and for
  each copy the same: a copy it lacks that for is listed under `skipped` with the `reason` and left
  alone.
- It also needs, for every recurring gig or errand that moves (`users`, each with its `project_id`),
  what editing it by hand takes in that project: `edit_gigs` (`gigs:write`), `create_gigs` and
  `recurring_gigs` for a recurring gig; `errands` (`errands:write`) for an errand; and a view of the
  project. A copy with a user the caller can't edit is `skipped` with a reason and left alone, with all
  its users; if one of the source's own users fails, the whole call is refused with 403. The risky settings of the new shared item (`always_run`,
  `allowed_tools`, a run timeout, `errand_unsandboxed`; for a schedule, those of every recurring gig and
  errand that moves onto it) need their permission on the all-workspaces level, as when making a shared
  item by hand: they are checked there, not in the project of each moved user. The runtime checks of the
  gig owner (a recurring gig creates gigs as its owner) and of the errand's setter (who set the command
  and turned the sandbox off) still apply after the move.
- 422: the item is shared already, or (gig templates) it has a project, custom values or followers, which
  a shared template cannot hold. 409: two recurring gigs of one project would end up with the same
  template and schedule, or `expect_copies` no longer matches.
- The audit log gets the shared item's create, each moved recurring gig's or errand's `updated` diff,
  each `deleted`, and one `<kind>.made_shared` row on the shared item listing the source and the merged
  copies.

### metrics

| Method | Path | Purpose |
|---|---|---|
| GET | `/metrics` | Counts, times, cost and tokens per bucket and in total, over the workspaces and projects in reach. |

Query parameters, all optional:

| Parameter | Meaning |
|---|---|
| `from`, `to` | First and last day, `YYYY-MM-DD` in `tz`, both included. Default: the 30 days ending today. At most 400 days. |
| `bucket` | `day` (default), `week` (Monday first) or `month`. |
| `tz` | IANA time zone that cuts the days. Default: your `timezone` preference, else the instance default. |
| `workspace` | Only this workspace (id or slug). |
| `project` | Only this project (id). Errand runs, which belong to the workspace, are then left out. |
| `assignee` | A user (id or username). Gigs: assigned to them. Agent runs and errand runs: done by them. |
| `worker_kind` | `human` or `agent`: the same, for every user of that kind. |

The response has `from` and `to` (the range in unix ms, `to` exclusive), `bucket`, `tz`, `truncated` (true when a very busy workspace's median cycle time was computed from its first 50000 gigs only), `buckets` (each with `date` (the local day it starts on), `start` and `end` in unix ms, clipped to the range), `totals`, and `by_agent`, `by_model` and `by_project` (runs, cost, `tokens_in`, `tokens_out`, `tokens_cache_read` and `tokens_cache_write`, most expensive first, at most 50 rows). Every bucket and the totals carry the same figures: `gigs_created`, `gigs_done`, `gigs_cancelled` (gigs moved into a cancelled status, from the activity log), `gigs_archived`, `runs` and `runs_done`, `runs_needs_human`, `runs_error`, `runs_timeout`, `runs_interrupted`, `runs_parked`, `runs_running`, `run_ms` and `runs_timed` (the total time and the count of the runs that have a duration), `cost_usd`, `tokens_in` (input that didn't go through the prompt cache), `tokens_out`, `tokens_cache_read` and `tokens_cache_write` (input read from and written to the prompt cache: with `tokens_in`, all the input), `errand_runs`, `errand_ok`, `errand_failed`, `errand_timeout`, `errand_missed`, `errand_skipped`, `errand_ms`, `errand_output_bytes`, `recurring_on_time`, `recurring_missed`, `cycle_count` and `cycle_median_ms` (median time from created to done of the `cycle_count` gigs done in the bucket; null when none). The totals add `open_now`, `run_avg_ms` and the `success_rate`, `failure_rate`, `timeout_rate` and `interrupted_rate` of the runs that ended. Needs `gigs:read`; errand runs also need `errands:read` and a view of the whole workspace. Time spent in Doing is not reported.

### admin

| Method | Path | Purpose |
|---|---|---|
| GET | `/audit` | The instance-wide audit log (admin). |

### Outside `/api/v1`

| Method | Path | Purpose |
|---|---|---|
| GET | `/healthz` | Health and schema version (no authentication). |
| POST | `/mcp` | MCP endpoint, see [mcp.md](mcp.md). |
