# The board

The board shows the gigs of every workspace and project you can see, in one place. Open it from **Gigs** in the bar at the top.

The bar runs across the top of every page and stays there while the page scrolls:

- On the left, the gigg logo and the two pages: **Gigs** (this board, and its table) and **Errands**. The page you are on is filled with the theme's accent colour (a soft tint with calm accents).
- On the right, **+ New gig** and **+ New errand** (each shown only where you can make one), **Inbox** (an envelope) and **Notifications** (a bell), each with its count (see [Inbox and notifications](inbox.md)), and your picture.
- Your picture opens the account menu: rest the pointer on it, or click it. It holds **Recurring**, **Schedules**, **Templates**, **Import JSON** (see [Import JSON](import-export.md)), **Archive done** and **Trash** (described below; Templates, Import JSON and Archive done only show where you may use them); your saved views; **Dashboard**, **Metrics** (see [Metrics](metrics.md)) and **Admin** (admins only; click it for its sections); then **Profile**, **Themes** and **Log out**.

On a phone the two pages are icons, and **+** holds New gig and New errand.

![The board across several workspaces (Nightwalker theme)](../images/board-all-night.png)

## Columns

- **Several projects in view:** one column per stage: Backlog, To-Do, Doing, Waiting and Done. A column takes a project's own name for a stage when every project in view uses the same name; otherwise it shows the stage's general name, and each card shows its project's status name (for example "Needs review") when it differs. Cards are ordered by priority, then by the earliest due date.
- **One project in view:** that project's own statuses as columns, in the order you set. Drag cards up and down to reorder them, or use the card's **gear** menu (To top, Up, Down, To bottom). Gigs of the same epic start out together (see [Epics on the board](#epics-on-the-board)).

Cancelled gigs don't appear on the board. Use the table view to see them.

Each column header shows the column's name on a label filled with its colour (with calm accents, a plain name beside the stage mark), with a small mark for the stage (a dashed ring for Backlog, an empty ring for To-Do, half full for Doing, a pause bar for Waiting, a check for Done), then its number of gigs. Each stage has the same colour in every theme unless a project sets its own; Waiting, the stage for gigs that need a person, is amber. Hovering over the header (or tabbing to it) shows three buttons on the right:

- **Sort** (two arrows): the column's order. **Board order** is the usual one (priority then due date, or the manual order in one project). The others: **Name A → Z** / **Z → A**, **Newest first** / **Oldest first**, **Recently updated**, **Due soonest**, **Priority, highest first**, and in a Done column **Done, latest first** / **earliest first**. Gigs without the date go last. A sorted column shows its sort button lit, in its usual place at the right; the board remembers each column's sort per browser. Drag-to-reorder works only in board order.

- **+**: a new gig in this column. The form starts in this column's status; if you move the gig to another project in the form, it starts in that project's first status of the same stage.
- **Collapse** (two arrows pointing in): the column leaves the board and becomes a small button above it, with its name and count. Click the button to bring the column back. The board remembers collapsed columns per browser. You can drop a card on a collapsed column's button too.

A done card has an archive button at its bottom left, right of the gear: one click archives that gig, and the message that follows has **Undo**. Each column ends with **+ New gig**, after its last card. Done has none; its header has a small **Archive all** with a count, left of the sort button: one click archives the done gigs the column shows, under the filters in use, and the message has **Undo**. To archive whole projects, or only gigs finished some time ago, use **Archive done** in the account menu (below). With **Show archived gigs** on (in **More filters**), archived gigs show in their column, dimmed: first in board order, and in their place when the column is sorted (by done date, name and so on). Cancelled gigs never show on the board; **Archive done** in the account menu archives them too. On a phone, the columns are tabs above the cards.

![The board on a phone (Daywalker theme)](../images/board-mobile-day.png)

## Epics on the board

With one project in view, the gigs of an epic sit next to each other in each column. A new gig goes right after its epic's gigs in its column, and so does a gig you give a parent under another epic, or one that enters another column without a place picked for it (from the panel or a card's menu, by an agent, or dropped on a collapsed column's button). When the column has none of the epic's gigs, the gig goes to the bottom, or stays where it is if only its parent changed.

A gig belongs to the nearest epic above it: its parent, its parent's parent and so on, also when the epic is in another project of the workspace.

Two or more cards of one epic in a row get a slim strip above them with the epic's key and title, in its colour. In the rows layout the strip runs over all of them. The strip is only a label: the epic's own card is in the column of its own status.

This is the starting order, not a rule. Drag a card anywhere and it stays there; away from the others it has no strip. The strips show only in **Board order**, with no assignee, label, priority, text or other gig filter on.

## Cards

A card is quiet on purpose: the theme's border colour and width, the title first, a few facts under it. When someone else or an agent moves a card, it slides to its new place. Hover over (or long-press) any mark to see its tooltip.

- **Top row:** the priority as an icon (three bars for Low, Medium and High, a square with "!" for Urgent; High and Urgent are coloured), a glowing **Recurring** badge (no glow in a theme with [calm accents](themes.md#theme-options-beyond-colours)) on a gig a [recurring gig](recurring.md) made, an amber **bolt** pill on an **Always run** gig (the runner takes it any time, outside the night window and the usage budget; hover for the text; the gig panel shows it too), the agent state if there is one (see below), and, when several workspaces are in view, the gig's workspace as a badge in its colour (with the owner's picture). With an agent state, the workspace starts a second line. When the column is a stage and the gig's own status is named differently (for example "Needs review"), that status follows in grey. The gig's key (`KEY-12`: the project's key and the gig's number) sits in the card's top right corner, small, and always stays visible; a click on it copies the gig's link (a toast confirms) instead of opening the card. An **epic** (a bigger piece of work, marked in the gig's **Epic** box) has a small mountain before the key, and its whole card a stronger border in the gig's colour (the accent without one) with a soft glow.
- **Title:** up to two lines.
- **Due date and labels:** the due date as a small outlined chip with a calendar (red when overdue), then up to two labels as tinted chips; "+3" stands for the rest (hover to list them).
- **Agent block** (only when there is something to show, see below).
- **Bottom row:** under a thin line, facts as small grey icons and numbers, then the people.
- **Foot:** a recurring gig's card shows its schedule (for example "Every Tue all day"); a done gig shows when it was done ("Done 8h ago"; hover for the exact time).
- **Recurring:** a gig a recurring gig made has a purple-tinted card and border besides its badge, so it stands out in any theme (the hue is the same everywhere; how strong it is follows the theme). **More filters → Recurring** hides them or shows only them.
- **The gig's colour:** a coloured stripe on the card's left edge appears only when the gig has a colour. A card that is blocked or missed has a red border, and an archived card a dashed one.
- **Gear** (bottom left, at the start of the foot, always shown): the card's menu: **Open**, **Assign to me** (adds you to its assignees), **Mark as epic** or **Unmark as epic**, the reorder items (one project in view), **Copy link** (the gig's address, for a chat or a note; clicking the card's key does the same; either way the key flashes *Copied*), **Copy as JSON**, **Snooze…** (or **Unsnooze**), and the moves (see below). On a done card, the archive button follows it.
- **Snooze** (a clock after the gear; with a mouse it shows when you point at the card or tab to it, on a touch screen it is always there): one click snoozes the gig for a day, and the message that follows has **Undo**. The small caret next to it opens the other choices. See [Snooze](#snooze).

| Mark | Meaning |
|---|---|
| padlock n (red) | Blocked by n open gigs; agents won't pick it up until they're done |
| checklist 2/5 | Checklist progress |
| branches 1/3 | Subgigs done |
| ↳ KEY-8 (top row) | A subgig: the key of its parent |
| circling arrows | Made by a recurring gig |
| clock window / missed (red) | The time window it may be started in; missed if it closed untouched |
| speech bubble n | Comments |
| paperclip n | Attachments (files, links and commits) |
| a robot | An agent has run on the gig (not shown while a run is live). Hover for the last run's outcome (done, needs a person, failed, timed out, interrupted), who ran it and when |
| $0.42 | What the agent's runs cost so far |
| a tinted chip | A custom field value (select or checkbox) |

### Agent state

A card shows what its agent is doing, as a small badge in the top row and, for some states, a block under the title:

| Badge | Block | Meaning |
|---|---|---|
| **Running** · 4m 12s (green, pulsing dot) | the agent, its model, a progress bar and its latest progress note | An agent is working on it now; the time counts up |
| **Needs answer** (question mark) | the agent's question ("asks") or report ("reports"), up to three lines | The gig is in Waiting and has a question or report that nobody else has answered yet: open it and answer, then **Resume**. Your answer clears the badge; the agent's own follow-ups don't |
| **Failed**, **Timed out** or **Interrupted** (red, warning sign) | a red block at the foot of the card, with the reason and **Retry** | The agent's last run didn't finish. **Retry** sends the gig back to To-Do: the runner resumes the agent's session on its next pass (or starts afresh when there is none). Archived gigs can't be retried |
| **Resume queued** (circular arrows) | none | Someone asked the agent to continue its session |

The progress bar and note appear when the agent reports progress (the `report_progress` MCP tool or the runner's progress call) and update live. Archived cards show no agent state. Collapsing a column moves the keyboard focus to its button above the board, and expanding it moves the focus back to the column's name.

The avatars at the bottom right are the people assigned to the gig, overlapping. When there is no assignee, the creator is shown. When a person handed the gig to an agent, the person's picture comes first, then **›**, then the agent's: hover either one to read it as a sentence, for example "Dana Rivera handed this gig to Scout". Hover any other avatar to see who it is assigned to and who created the gig. Agents have square-ish avatars.

## Moving gigs

- Drag a card to another column. With several projects in view, the gig goes to its project's first status of that stage (for example, the first "Done" status).
- Or use the card's **gear** menu: **Move to** lists the gig's project statuses, and **Move to project** lists the other projects of its workspace.
- Click a card to open the gig panel (see [Gigs](gigs.md)).

## Snooze

Snoozing a gig hides it from **your own** board and table for a while, without changing anything about the gig: its status, place, assignees and archive state stay as they are, and everyone else (people, agents and the runner) sees it as usual. Your Inbox still lists it when it waits for an answer.

- **Choices:** 1 day, 3 days, 1 week, until a date and time, or until something changes. The card's clock snoozes for a day in one click; its caret, the gear's **Snooze…**, the gig panel's **Snooze** button and the table's bulk **Snooze** offer all five.
- **It wakes on its own:** anything new on the gig ends the snooze early: a comment, a status change, or an agent's run starting or ending. A timed snooze also ends at its time. Waking sends no notification; the gig is simply back.
- **Seeing them:** tick **Show snoozed gigs** in **More filters** (it counts your snoozed gigs in view, and the **More filters** button counts it as on) to show them, dimmed with a dotted border and a small **snoozed** badge (hover for until when), each with an **Unsnooze** button where the clock was; untick it to hide them. The board and the table share this setting, and it is remembered; **Clear filters** leaves it as it is.
- **In the gig panel:** a snoozed gig says **Snoozed until …** in its header, with **Unsnooze** (on a phone just **Unsnooze**, to leave room).

## Filters

![Filters: one workspace and a minimum priority (Daywalker theme)](../images/board-filters-day.png)

The toolbar above the columns narrows the board, in one row:

- **Search**: text in the key, title or description.
- **More filters**: one button that opens the other filters; its count says how many of them are on (**Show archived gigs** included), and a filter that is on is tinted in it. The table has the same button.
  - **Assignee**: anyone, assigned to you, unassigned, or a person.
  - **Label** and **Priority** (a minimum: "High or higher").
  - **Recurring**: every gig (the default), **Hide recurring** (leaves out the gigs a [recurring gig](recurring.md) made), or **Only recurring** (just those).
  - **Always run**: every gig (the default), **Hide always run** or **Only always run** (the gigs worked whatever the usage budget; see [agents](agents.md)).
  - **Epics**: every gig (the default), **Hide epics** or **Only epics** (see [Cards](#cards)).
  - **Archived**: **Show archived gigs** shows them too, greyed out, in their columns.
- **Clear filters**: resets everything, **Show archived gigs** included; it appears once something is filtered (that box alone counts) and stays out of sight otherwise. Every page with filters has one (the table, the recurring gigs, templates and schedules lists, the admin users list and audit log).

**Where** (shown when there is more than one workspace or project): picks what the board shows. Its panel has a search box and a tree of every workspace, each as a checkbox row (its owner's picture, or a colour dot) with its projects indented under it. Picks add up: tick a workspace to show all of its projects, tick a project to show just that project, and mix them freely, so "all of Atlas plus the Scripts project of Meridian" is two ticks. A project of a ticked workspace shows as ticked and greyed out, since it is already in; untick the workspace and the project goes back to its own state. The search matches workspace and project names, and a project that matches keeps its workspace in view. **All** clears the choice; nothing ticked shows everything. The button says what is picked: **Where: All**, one name such as **Where: gigg**, or **Where: 3 places**. A project called "Main" is written **Workspace / Main**, since several workspaces have one. With a single workspace the panel lists just its projects. With exactly one project in view the board shows that project's own columns and manual order; with several, one column per status category.

With the filters open, a row of shortcuts sits under the toolbar. With more than one workspace it starts with a chip for each workspace (a stack icon in the workspace colour), which adds the whole workspace, all its projects; its project chips then show as included. Then comes one chip for each project not called "Main", from every workspace, which you click to add that project. Workspace chips are outlined and project chips are filled with their workspace's colour, so the two kinds tell apart at a glance. Click a chip again to remove it; a lit chip is on. Picked projects called "Main", and a picked workspace when you have only one, get a chip with **×** to remove them. With nothing picked and no chips to show the row isn't there.

**Filters** at the start of the toolbar folds the filters away: what stays is one line with the filters that are on, each as a chip with **×** to remove it (and **Clear all** when there are several), or just the **Filters** button with nothing set. While folded, a number on the button counts the filters that are on. They start folded; the board remembers when you open them (on a phone they start folded each time).

The filters live in the page address (for example `/board?ws=acme&pr=3`), so you can bookmark or share a filtered board. The board also remembers the last filter you used, including one you arrived with from a link or a dashboard card.

## The buttons at the top

The filters row ends, on the right, with the count of open gigs, the **?** help button and two switches:

- **Board | Table**: a switch between this board and the same gigs as a sortable table, with bulk actions: the project in view, the workspace in view, or every workspace. See [Views](views.md).
- **Columns | Rows** (the two small icons next to it): the board's layout. Columns put each status side by side, as usual; rows stack the statuses top to bottom, each a lane whose cards run left to right and scroll sideways. Everything else works the same (dragging, sorting, collapsing, filters). The choice is saved with your profile; a phone always shows one column at a time.

**+ New gig** in the top bar opens the form right away, in the project in view (with several in view, the one you last added a gig to). The form's **Where** section moves it to any project you can add to.

The account menu (your picture) holds the board's less frequent actions. From another page they open the board first:

- **Recurring**, **Schedules**, **Templates**: see [Recurring gigs](recurring.md).
- **Archive done**: archives the gigs in Done and Cancelled (all of them, or those finished 7 or 30+ days ago). With several projects in view it lists them (ticked when there are up to three, unticked when more): tick the ones to clean up, or use **All projects in view**. It archives every done and cancelled gig of those projects; the assignee, label, priority and search filters don't apply. Archived gigs leave the board and lists but stay searchable, and you can unarchive them from the gig.
- **Trash**: the deleted gigs of the projects in view, most recently changed first, each with **Restore**, which puts it back in its column. Restoring needs the *Delete gigs* permission.

![The trash (Daywalker theme)](../images/trash-day.png)

Recurring, Schedules and Templates list everything across your workspaces, with a **Show** filter at the top to narrow them to one workspace or project, and the button to make a new one at the right end of that row. On a phone the archived toggle sits in the **Filters** fold.
