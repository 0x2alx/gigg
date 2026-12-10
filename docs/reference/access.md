# Access model

## Concepts

- **Users** are people (`human`) or agents (`agent`). People log in with a password; agents only use
  API keys. Any user can be disabled; a disabled user's sessions and keys stop working.
- **Instance admins** are users with the admin flag. Admin rights are granted and taken (including by
  disabling an admin) only from an admin's browser session, and the last enabled person with a
  password and the flag keeps it: agent admins can't log in, so they don't count.
- **Workspaces** hold projects (boards), and projects hold gigs. Permissions are granted per
  workspace, and the gig permissions also per project. A workspace may name an **owner**, shown next to it on the board's workspace chips; ownership grants
  nothing.
- **Groups** are named sets of users that share access rules.
- **Access rules** give a user or a group a **preset** and/or per-permission **overrides** in one
  project, in one workspace, or in all workspaces (which also covers workspaces created later).

## Permissions

Every permission is held per workspace. Every permission other than `view` also needs `view` in the
same workspace: without it, it counts as not held.

| Permission | Section | Allows |
|---|---|---|
| `view` | Basics | See the workspace, its projects, gigs, comments and runs, and keep your own marks on them: snooze a gig on your board, mark Inbox items read. Every other permission needs it. |
| `comment` | Basics | Write comments and edit or delete your own. |
| `work_gigs` | Gigs | Work on gigs: move them between statuses of their project (and reorder), tick checklist items, set the gig's summary, ask for a resume; claim gigs assigned to you and report runs (agents). |
| `edit_gigs` | Gigs | Change and assign gigs (title, description, dates, labels, epic, run settings...), add, edit, reorder and remove checklist items, add and remove dependencies (blocking/related links, subgigs that hold their parent), and move gigs to another project. |
| `create_gigs` | Gigs | Create one-off gigs, clone gigs, and create gigs from templates (with `edit_gigs`). |
| `delete_gigs` | Gigs | Move gigs to the trash and restore them (with `edit_gigs`). |
| `archive_gigs` | Gigs | Archive and unarchive gigs (with `edit_gigs`). |
| `download_attachments` | Attachments | Open and download attached files (and see images in descriptions and comments). Without it the list of attachments still shows, by name. |
| `add_attachments` | Attachments | Attach files, links and commits to gigs, and remove your own. |
| `delete_attachments` | Attachments | Remove anyone's attachments. |
| `always_run` | Runner | Mark gigs to run whatever the usage budget. The gig caps and pauses still apply. |
| `allowed_tools` | Runner | Give gigs (templates, recurring gigs) the list of tools the agent runner may use for them, and change gigs that have one. |
| `run_timeout` | Runner | Set, change or clear how long a runner lets one run of a gig (template, recurring gig) go, and give an errand a timeout other than the default or change it. |
| `pause_runs` | Runner | Pause and resume new agent gig runs and errand runs; with an all-workspaces rule, in every workspace at once. Changing the caps stays with admins. |
| `errands` | Runner | Make, change, pause, run and delete errands (in one project, with a project rule); in a whole workspace, its errand templates too. An agent's executor needs no permission to run the errands it is the worker of. |
| `errand_unsandboxed` | Runner | Let an errand run outside the agent's sandbox. An errand loses the flag when someone without this permission changes it, and its runs fail while the person who set it lacks the permission. |
| `recurring_gigs` | Planning | Create, change, pause and stop recurring gigs and schedules (recurring gigs also need `edit_gigs`, and `create_gigs` to make their gigs). |
| `templates` | Planning | Create, change and delete gig templates, with `edit_gigs` (using one only needs `create_gigs`). |
| `shared_library` | Planning | Create, change and delete the shared library: the gig templates, schedules and errand templates every workspace can use. Only on an all-workspaces rule (see [The shared library](#the-shared-library)). |
| `custom_fields` | Planning | Define the workspace's custom fields. |
| `saved_filters` | Planning | Save personal filtered views. |
| `manage_workspace` | Admin | Projects, statuses (columns), labels, workspace settings, and other people's comments. |

`GET /api/v1/permissions` returns this list with labels, the presets and the rule order.

### Producers and consumers

`work_gigs` and `edit_gigs` split working on gigs from writing them. A **consumer** (typically an
agent) holds `work_gigs` without `edit_gigs`: it reads its gigs, comments, moves them between the
statuses of their project, ticks checklist items, claims the gigs assigned to it, records runs and asks
for resumes, but can't change a title, description, prompt, model, tools, dates, labels, assignees,
custom fields or dependencies, add or remove checklist items, move a gig to another project, or
delete or archive it. The `consumer` preset is exactly this. A **producer** (a person, or an agent
trusted to plan work) also holds `edit_gigs` and the rest. The key scopes follow the same split: `gigs:work` and `gigs:write`.

### What `always_run` and `allowed_tools` guard

These two decide what an unattended agent does, so they also protect existing gigs:

- Setting or clearing `always_run` on a gig, template or recurring gig needs `always_run`. On a gig
  that has `always_run` set, these need `always_run` too: changing any field, its checklist (ticking an item excepted), custom
  field values or dependencies; reopening it (moving it into `todo` or `doing` from another category,
  by hand, by a move to another project, or by finishing a run with `move_to_category`); unarchiving
  or restoring it; requesting a resume.
- Setting, changing or clearing `allowed_tools` needs `allowed_tools`. The same rules apply to a gig
  that has a non-empty list.
- Changing a schedule that a recurring gig with either setting uses (directly, or by giving another recurring gig on it new timing) needs the matching permission,
  as editing that recurring gig would.
- Creating a gig from a template that carries either setting, and creating or changing a recurring
  gig whose content (or template) carries it, needs the matching permission.
- Cloning a gig copies neither setting.

`run_timeout` guards only the timeout itself: setting, changing or clearing `run_timeout_minutes` on
a gig, template or recurring gig, creating a gig or recurring gig from a template that has one, and
an errand `timeout_s` other than the default (300) on a new errand or a change of it. Other edits of
a gig with a timeout need nothing extra. The agent's host caps every timeout (the runner's
`timeout_max`, the errand executor's `errand_timeout_max`), whatever gigg stores.

## Presets

A preset is a named bundle of permissions. Roles shown in the UI are presets. Each one includes the
one before it:

- **viewer** sees the workspace and changes nothing;
- **consumer** works on what it's given: comments, moves gigs between statuses, ticks checklist items,
  claims and runs the gigs assigned to it, runs its own errands;
- **member** also makes and shapes gigs;
- **manager** also runs the workspace: planning, errands, the runner's settings.

| Permission | `viewer` | `consumer` | `member` | `manager` |
|---|:-:|:-:|:-:|:-:|
| `view` | x | x | x | x |
| `download_attachments` | x | x | x | x |
| `comment` | | x | x | x |
| `work_gigs` | | x | x | x |
| `add_attachments` | | x | x | x |
| `edit_gigs` | | | x | x |
| `create_gigs` | | | x | x |
| `delete_gigs` | | | x | x |
| `archive_gigs` | | | x | x |
| `delete_attachments` | | | x | x |
| `saved_filters` | | | x | x |
| `recurring_gigs` | | | | x |
| `templates` | | | | x |
| `custom_fields` | | | | x |
| `manage_workspace` | | | | x |
| `errands` | | | | x |
| `pause_runs` | | | | x |
| `always_run` | | | | x |
| `allowed_tools` | | | | x |
| `run_timeout` | | | | x |
| `errand_unsandboxed` | | | | |
| `shared_library` | | | | |

`errand_unsandboxed` and `shared_library` are in no preset: they are granted only by an override (or
by being an instance admin). A preset is a starting point: any rule can add or remove single permissions with overrides.

The role displayed for a user in a workspace (`role` in `/auth/me` and member lists) is the closest
preset to what they actually hold there: `admin`, else `manager` if they have `manage_workspace`,
`member` if `edit_gigs`, `consumer` if `work_gigs`, `viewer` if `view`. It is for display only.

## Access rules

A rule belongs to one user or one group, and to one project, one workspace or all workspaces. A user
or group has at most one rule per level. A rule has:

- `preset`: `viewer`, `consumer`, `member`, `manager`, or none;
- `overrides`: a map of permission to `true` (allow) or `false` (deny).

Inside one rule, an override beats the preset. A permission that the rule's preset doesn't include and
that has no override is "no opinion" (inherit), not a deny.

### Rules for one project

A project rule decides, in that project only, the gig permissions (`view`, `comment`, `work_gigs`,
`edit_gigs`, `create_gigs`, `delete_gigs`, `archive_gigs`), the attachment permissions
(`download_attachments`, `add_attachments`, `delete_attachments`) and `errands`. Its preset is `viewer`,
`consumer` or `member` (the others give workspace-level permissions); `errands` is in no preset there
either, and is given as an override. Everything else (templates, recurring gigs, schedules, custom
fields, errand templates, no-sandbox errands, run timeouts, runner settings, managing the workspace) is
decided for the whole workspace and needs `view` of the whole workspace.

Uses:

- **Give someone one project of a workspace**: a project rule alone. They see the workspace's name
  and only the projects they have, with their gigs, comments, runs, activity and errands (and the
  errand templates, shared ones included, and schedules those errands use, through those errands: the
  lists of the shared library itself need a view of at least one whole workspace); of the workspace itself,
  only what those gigs show: the labels used on them, the members who see one of those projects (with
  only those projects' rows), the custom field definitions, and whether runs are paused (not the
  runner's caps or usage, nor the workspace's description). Nothing else workspace-level, and never
  anything to write there: a project's own description takes Manage the workspace. Their gigs' assignees, notifications and claims follow the same reach,
  and so do their own errands: an agent's executor runs the errands it is the worker of wherever it
  sees their project.
- **Let someone run errands in one project**: a project rule with `errands=allow`. They make, change,
  pause, run and delete that project's errands. Changing one's command never changes another errand
  that shares its template: the errand gets its own copy. Errand templates, no-sandbox errands and
  other timeouts than the default stay with whoever holds them for the whole workspace.
- **Lower or raise a member in one project**: a project rule with overrides (`edit_gigs=deny` in a
  project where they should only move gigs). A preset only adds permissions; an override can remove one.

A workspace's member list shows people with only some projects as such, with their projects.

### The shared library

Shared gig templates, shared schedules and shared errand templates belong to no workspace: every
workspace sees and uses them, and a change to one reaches every workspace that uses it. Changing them
takes `shared_library`, which only counts on the all-workspaces level:

- only an all-workspaces rule (a user's or a group's) can hold it; a workspace or project rule that
  names it is refused (422), and asked about one workspace it is never held (source `all_workspaces`
  in the access grid);
- it needs `view` on the all-workspaces level, in every workspace and in every project (a holder sees
  everything their change moves); a deny of `view` anywhere, a project's included, takes it away
  (source `needs_view`);
- the settings with a permission of their own are asked on the all-workspaces level too: `always_run`,
  `allowed_tools` and `run_timeout` on a shared gig template, `errand_unsandboxed` and a timeout other
  than the default on a shared errand template, and the same guards as for a workspace schedule when a
  shared schedule is retimed (that includes `errands`, and the `errands:write` scope, when errands use
  it). A workspace's grants don't count for the library;
- through a key, the key must not be limited to some places and must carry `library:write` **and** the
  scope of the kind: `gigs:write` for shared gig templates and schedules, `errands:write` for shared
  errand templates. `library:write` only widens where a key may act, never what it may do: a key with
  `gigs:write` but not `errands:write` can't touch the shared errand templates, and the other way round.

**Make shared** (`POST .../make-shared`, see the API reference) takes the same: `shared_library`, the
`library:write` scope and the scope of the kind (`gigs:write` for a schedule or gig template,
`errands:write` for an errand template), the permissions the risky settings need on the all-workspaces
level, and, for the source and for each identical copy it merges, what deleting that item takes in its
workspace. It also repoints the recurring gigs and errands that use them, so for each one that moves the
caller needs what editing it by hand takes in its own project: `edit_gigs` (`gigs:write`), `create_gigs`
and `recurring_gigs` for a recurring gig, `errands` (`errands:write`) for an errand, and a view of the
project. A copy where the caller lacks any of that, for the copy or for one of its users, is left alone
and reported as skipped; a source whose own users fail the check is refused (403).

The risky settings of what moves (an always-run or tool-restricted recurring gig, a no-sandbox errand)
are checked at the all-workspaces level, not in the project the user lives in. The runtime checks
that follow the item still apply after the move: a recurring gig still creates gigs with its owner's
permissions, a no-sandbox errand still runs only while whoever turned its sandbox off holds
`errand_unsandboxed` there, and an executor still runs only the commands whose author it trusts (its
own allowlist).

Instance admins hold it, like every permission. A no-sandbox errand made from a shared errand template
still runs in a workspace only while whoever turned the sandbox off holds `errand_unsandboxed` there.

Example: let an agent maintain the shared library without making it an admin:

```
gigg admin access librarian all viewer shared_library=allow
```

plus a key with `library:write` that follows the user (not limited to some places).

### Resolution

For one user, one place and one permission, the first level with an opinion decides, most specific
first:

1. instance admin: allowed;
2. the user's rule for this project (gig permissions in a project);
3. the user's rule for this workspace;
4. the user's rule for all workspaces;
5. the rules of the user's groups for this project;
6. the rules of the user's groups for this workspace;
7. the rules of the user's groups for all workspaces;
8. otherwise: not allowed.

Between several groups on the same level, any allow beats a deny. Finally, a permission other than
`view` is not held unless `view` resolves to allowed in the same place (the project, for a gig
permission there; the whole workspace otherwise).

So the user's own rules beat group rules, and a workspace rule beats an all-workspaces rule. A user
deny at any level wins over every group allow below it.

Example: group `agents` has `member` for all workspaces. Agent `scout` is in `agents` and has a user
rule in `acme` with no preset and `always_run=allow, delete_gigs=deny`. In `acme`, `scout` has the
member permissions except `delete_gigs` (the user rule denies it), plus `always_run`. In other
workspaces `scout` is a plain member.

`GET /api/v1/users/{id}/access` (admin) shows a user's rules, groups and the resolved grid for every
workspace, and for each project with a rule of its own, with the level each answer came from (`admin`,
`user_project`, `user`, `user_all`, `group_project`, `group`, `group_all`, `needs_view`, `all_workspaces`,
`default`).
The row with `workspace_id` 0 is the all-workspaces level: what a new workspace starts with.

### Dependencies across workspaces

A dependency (`blocks`, `blocked_by`, `relates`) may link gigs of two workspaces. Adding or removing
one needs `edit_gigs` on the gig being changed (the one in the request path) and a view of the other
gig, wherever it is; through a key, the key's reach must include both. A link that makes the *other*
gig blocked ("this gig blocks that one") decides when that gig can be claimed, so it is a change to
that gig too: adding or removing it also needs `edit_gigs` there. Depending on a gig you only view
("blocked by", "relates") needs just the view. When the caller can't see the other gig, the answer is
the same as for a gig that doesn't exist (422, "no such gig"), so a key can't learn anything about a
place it can't reach. Blocking cycles are refused across workspaces too; a refused cycle can tell you
that a chain of gigs you can't see joins two of yours. The activity entry goes on the changed gig, and
for a link across workspaces on the other gig too, each in its own workspace.

Anyone who sees only one of the two gigs gets the other as a hidden entry: no id, key, title, status
or workspace (`hidden: true` in `GET /gigs/{id}/relations` and the MCP `list_relations`; the key is
also removed from that link's activity entries). A hidden gig that blocks the one shown still counts
in `blocked_by`, the `blocked` filter and claims, and says whether it is open. Losing access to a
workspace later turns its gigs into hidden entries; a deleted gig's links go away. Without a view of
the other workspace there is no way to link to it: its owner can share the project instead (a
project rule).

### Setting rules

| How | What |
|---|---|
| `gigg admin member <ws>[/<project>] <user> <preset\|none>` | Set a user's preset in one workspace or project, keeping their overrides there; `none` removes the rule. |
| `gigg admin access <user> <ws\|ws/project\|all> <preset\|none> [perm=allow\|deny ...]` | Replace a user's rule at one level. |
| `PUT /api/v1/users/{id}/access` | `{"workspace_id": 3 or null, "project_id": 12 (optional), "preset": "member", "overrides": {"always_run": true}}`; no preset and no overrides removes the rule. |
| `PUT /api/v1/groups/{id}/access` | The same for a group. |
| `PUT` / `DELETE /api/v1/workspaces/{ws}/members/{user}` | Set a user's preset in a workspace (`{"role": "member"}`, keeping their overrides), or remove their own rule there. |
| `PUT` / `DELETE /api/v1/projects/{p}/members/{user}` | The same for one project (`viewer`, `consumer` or `member`). |

The API routes need an instance admin in a browser session (keys are refused). Group membership is
changed with `PATCH /api/v1/groups/{id}`. When a change leaves a user unable to see a project, they
are removed as assignee from its gigs, at once.

## Instance admins

An admin user, through a browser session or an admin key:

- holds every permission in every workspace and sees every workspace;
- can create workspaces, archive them and set their owners, and change runner caps;
- can create users and agents, change profiles, disable users, end sessions, set agents' pictures;
- can manage every user's API keys, and read the instance-wide audit log;
- sees key, member and access events in activity, and edited or deleted comment text;
- can, from a browser session only: set access rules, manage groups and workspace members, make users
  admins, and set passwords.

An admin is not listed among a workspace's members unless they have their own rule there.

Admin keys (unbound keys of an admin user) are limited by their `admin:*` scopes for admin
operations: `admin:workspaces`, `admin:members`, `admin:users`, `admin:keys`, `admin:audit` (see
[api.md](api.md#scopes)). A limited key of an admin user holds every permission in its places but is
not an instance admin.

## API keys, scopes and permissions

An API request succeeds only if all of these hold:

1. **Key restrictions**: not revoked or expired; the listener and client network are allowed.
2. **Reach**: for a limited key, the object is in one of its places (a whole workspace, or that
   project); a workspace-level object needs a whole workspace among them. For any credential, the
   user sees the object's project (or, for a workspace-level object, the whole workspace). Otherwise
   the answer is 404.
3. **Permission**: the key's user holds the permission there (by the rules above).
4. **Scope**: the key carries the scope the operation needs.

Missing 3 or 4 gives 403 naming the permission or scope. Browser sessions carry every scope, so only 1-3
apply (1 only for the listener: sessions work on the main listener only).

Typical scope sets:

| Use | Scopes | Permissions (in the workspace) |
|---|---|---|
| Read-only dashboard | `workspace:read`, `gigs:read`, `comments:read` | `viewer` |
| Agent working gigs via MCP (a consumer) | `workspace:read`, `gigs:read`, `gigs:work`, `comments:read`, `comments:write`, `runs:write` | `consumer` |
| Unattended runner | the same | the same |
| Someone who also writes gigs through a key (a producer) | add `gigs:write` (and `gigs:delete`) | `member` |
| Admin automation | `admin:*` as needed, plus the workspace scopes | instance admin |

Work done in the background on a user's behalf (recurring gigs creating gigs, notifications,
assignees) checks that user's permissions at that time, and the user must exist and not be disabled.
