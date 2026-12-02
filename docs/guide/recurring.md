# Recurring gigs, templates and schedules

Three separate objects work together:

- A **template** is the content of a gig: title, description, priority, labels, assignees, checklist, subgigs, custom fields and agent run settings. Every gig made from it gets its subgigs, each made like the gig (same window, assignees and run settings) and, when marked **blocks parent**, holding the gig back until it's done. You can also start an ordinary gig from a template.
  - **Starts in** sets where its gigs start: **Project default** (the project's default status), **Backlog** or **To-Do** (the first status of that category in the gig's project; the default when the project has none). Backlog suits a recurring job a person should look at first: its gigs wait there, and an agent's runner, which only picks up To-Do gigs, leaves them alone until someone moves them.
- A **schedule** is a timing: "every day 09:00–11:00", "every Friday", "the last day of every month". Several recurring gigs can share one.
- A **recurring gig** links one template to one schedule in a project. It has its own start date, end date or maximum count, an overlap rule and a pause switch. The same template can be linked to several schedules, but each template–schedule pair appears only once per project.

![Recurring gigs (Nightwalker theme)](../images/recurring-night.png)

## Making a recurring gig

The quickest way: **New gig**, fill it in, then set **Repeat**. gigg saves the content as a template, reuses a schedule with exactly the same timing (or makes one) and links the two.

You can also pick an existing **template** and an existing **schedule** in the same form.

## The timing

- **Every N days, weeks** (on chosen weekdays) **or months** (on a day of the month, or the last day). N is 1 to 365.
- **Window**: when each occurrence may be worked on, for example 09:00 for 2 hours, in a time zone (by default your own, from your profile). The start is typed on the 24-hour clock (`9:30`, `0930` and `21.30` work too); the window lasts 5 minutes to 31 days. It ends at its local clock time, also when the clocks change during it (22:00 for 6 hours ends at 04:00, on the night of a daylight saving change too). An occurrence that nobody starts before its window closes is marked *missed*. Its assignees and followers get a notification (a template's followers follow every gig made from it).
- **Create early**: makes each occurrence some minutes before its window opens (0 to 10080, a week), so it's visible ahead of time.
- **Overlap**: when the previous occurrence is still open, **skip** (the default) doesn't create the next one, while **create** makes it anyway.
- A value out of range is marked on its field with what's allowed, and the form can't be saved until it's fixed; nothing is quietly changed. The API refuses it too (422 naming the field): leave `interval` or `window_minutes` out for the default, don't send 0.
- **Next** lists the coming occurrences; a paused recurring gig says it makes none until it's resumed.
- A recurring gig stays in the project it was made in (the edit form says so by the locked **Project**). For another project, make a new recurring gig there; it can use the same template.

## Changing things later

- Editing a **template** changes what every recurring gig that uses it creates from then on. The same goes for a **schedule** and its timing.
- When you edit a recurring gig, the form tells you who else uses its template and schedule. You can change them in place for everyone, or switch this recurring gig to another template or schedule.
- A template or schedule that's in use can't be deleted. Deleting a recurring gig leaves its template and schedule in place, unless you tick **Also delete its template** / **Also delete its schedule** in the confirmation; those are offered only when no other recurring gig uses them.
- **Pause** on a recurring gig stops new occurrences; the ones already made stay.
- **Make next now** creates the next occurrence's gig at once, to try a recurring gig without waiting: its window starts now and is as long as a scheduled one, and the schedule carries on after that occurrence (it isn't made again). It counts toward a maximum count, ignores the overlap rule, and works on a paused recurring gig too.

## Shared templates and schedules

Holders of the **Shared library** permission (given on an all-workspaces rule; instance admins hold it) can make a template or a schedule **shared**: it belongs to no workspace and every workspace sees it, marked **Shared**, in the lists (a template or schedule of one workspace shows its workspace chip) and in the template and schedule pickers. Only they change or delete it (see [access.md](../reference/access.md#the-shared-library)).

- A new template's **Scope** row (Shared library only) chooses **This workspace** or **Shared: every workspace**. A shared template is for any project and has no assignees or custom field values: those belong to each workspace.
- A new schedule's **Workspace** list offers **Shared: every workspace** with Shared library.
- A recurring gig on a shared template picks its own assignees (the workspace's owner when you pick nobody). Changing anything else (title, checklist, run settings...) gives that recurring gig its own copy of the template in its workspace; the shared one stays as it is.
- Likewise, new timing on a recurring gig that uses a shared schedule moves it to a schedule of its own workspace.
- Before such a save, gigg asks: **Leave the shared library?** names what the recurring gig leaves. **Save anyway** makes the copies; **Cancel** goes back to the form as you left it.
- Editing a shared template or schedule (Shared library) changes it for every recurring gig that uses it, in every workspace.

### Make shared

Identical templates and schedules pile up when each workspace makes its own. With Shared library, **Make shared…** on a workspace's template or schedule (in **Templates** and **Schedules**; on an errand's panel for its errand template or schedule) does the clean-up in one step: it makes the shared item, moves every recurring gig and errand that uses the item or one of its identical copies to it, and deletes the item and the copies. The dialog first shows the plan: the copies it found (workspace and name), what moves, and any copy it leaves alone. **Make shared** then runs it, in one go: it all happens or nothing does. Agents use the `make_shared` MCP tool, which shows the plan first (a dry run, the default) and only confirms with the copies that plan listed.

What counts as identical (the name, the workspace and the dates never do):

- **Schedules**: the whole timing (frequency, interval, days, month day, time zone, window start and length, create-early).
- **Templates**: the project it is limited to, title, description, priority, colour, labels, checklist, subgigs, custom field values, followers, model, effort, always-run, tool allowlist, auto-archive, run timeout and where its gigs start. The assignees don't count: a recurring gig that took them from its template keeps them as its own.
- **Errand templates**: the notes, command, timeout, output setting and sandbox setting, and who set the command and who turned the sandbox off (a copy written by someone else isn't merged).

Things to know:

- A template limited to a project, or holding custom field values or followers, can't be shared (a shared template has none of them): clear them first.
- A copy in a workspace where you can't delete it by hand (for a schedule: Recurring gigs, and Errands when errands use it; for a template: Templates; for an errand template: Errands) is left alone and listed as skipped. Its users stay on it. The same goes for a copy with a recurring gig or errand in a project where you couldn't edit that recurring gig or errand yourself; if one of the source's own users is like that, the move is refused.
- The dialog moves exactly the copies it showed. If they changed while it was open, it shows the new plan and asks again.
- The settings with a permission of their own, in the item or in what moves onto a shared schedule (always-run, tool allowlists, run timeouts, no-sandbox), need that permission on the all-workspaces level, as for any shared item.
- Two recurring gigs of one project that would end up with the same template and schedule once merged stop the move; delete or change one first.
- The audit log shows the new item, each recurring gig or errand that moved, and each deletion.

## Templates

**Recurring**, **Schedules** and **Templates** (in the account menu) list everything across your workspaces, each row with its workspace and project. A recurring gig's card shows its title, place and priority on top, then its timing and facts (next gig, how many it made, how early each is created); its actions sit at the bottom left and the pictures of who gets its gigs at the bottom right. **Show** at the top narrows the list to one workspace or one project; a project also shows its workspace's templates for every project.

**Templates** lists the templates. You can create one there, edit it, or start a gig from it (**+ New gig** on its row opens the New gig form filled from it, in its project, or for an any-project template the project you're looking at). A template can be limited to one project or usable in all projects of its workspace. Shared templates (see above) are listed once, under any **Show** choice.

## Schedules

**Schedules** lists the timings and how many recurring gigs use each. A new schedule asks which workspace it belongs to when you can add to several. A schedule named after its timing (the default) is renamed automatically when you change the timing.

## Copy and import as JSON

Schedules, templates and recurring gigs each have **Copy JSON** on their card and **Import JSON** next to **New**, to carry them to another place or to make several from prepared JSON. See [Import JSON and Copy as JSON](import-export.md).
