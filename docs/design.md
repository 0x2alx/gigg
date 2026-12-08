# gigg design note

This page says how gigg should look and behave. It's for anyone changing the UI, by hand or with an agent, and for reviews that check a screen against it.

**The code is the source of truth:**
- `web/src/theme.ts`: the theme format, the built-in themes, `applyTheme`, the fixed colours and the contrast checks.
- `web/src/theme.css`: every token and every component style.

This note names roles and rules and never repeats a token value. Where the code and this note disagree, the code wins and the note gets fixed.

The rules below apply to new and changed UI. Places where today's code still differs are listed under **Known drift**, so a review flags only new drift. For the words used here (gig, run, errand, status, stage), see [the docs index](README.md) and the [board guide](guide/board.md). For themes, see the [themes guide](guide/themes.md).

## Direction

- **Product:** a board where people and coding agents share the same gigs. They plan, hand off, watch runs and answer questions. The work comes first and the chrome second.
- **Character:** a calm, dense, keyboard-friendly workbench. Confident, never cute. No confetti, no emoji in the interface, no marketing copy.
- **World:** the user's own theme. gigg ships seven built-in themes and lets anyone make their own, so no screen may depend on one palette.
  - Daywalker is the light built-in; the other six are dark.
  - Themes round-trip as JSON with other apps that use the same format (see the themes guide).
- **Moments:** the places that may draw the eye:
  - a running agent's pulse;
  - a card settling after a move;
  - a copied key;
  - the logo on hover;
  - the Recurring badge's glow (none under calm accents).

  Pages, dialogs, the gig panel, menus, the toast and the board's columns get short entrances and exits; a saved field may flash once. Nothing else moves.
- **Signature:**
  - the starship logo in the top bar;
  - stage icons in the stage colours;
  - a gig's key as a monospace pill that copies its link when clicked.

## Role tokens (in every theme)

- **Theme colours.** `applyTheme` sets these per theme: page background, surface, surface variant, border, accent and the text on it, text, muted text, danger, and the optional secondary, column, column border and logo colours.
- **Derived tokens.** These live in `theme.css` `:root`. They are mixed from the theme's own colours, so they hold in light and dark themes: lines (`--line`, `--line-strong`), `--hover`, `--selected`, column background, card edges.
  - Components use tokens, not colour literals.
  - A new derived colour belongs in `:root`, not in a component rule.
- **Fixed meanings.** These colours have the same hue in every theme, so a colour means the same thing everywhere:
  - in `theme.ts`: the stage categories (`CATEGORY_COLOR`), the priorities (`PRIORITY_COLOR`), recurring (`SCHEDULE_COLOR`), always-run, and an open time window;
  - in `theme.css`: the running-agent green, `--ok`, and the waiting amber, `--waiting` (the same value as `WAITING_COLOR`).
  - Text on these colours comes from `readableOn` or the badge mix (`--badge-mix`), never a guessed colour.
- **Red** means a run that errored (the card's Failed block, the panel's error run), danger, blocked, overdue or missed, and Urgent priority.
  - A gig that needs a person (the Waiting stage, the card's **Needs answer** badge, the board's "waiting for an answer" line, an agent's question comment in the gig panel and in notifications, a run that ended needing a person) is amber (`WAITING_COLOR`, `--waiting`), in every theme, unless a project gives that status a colour of its own. Always run shares the amber; its badge is a bolt icon whose tooltip names it.
  - Don't add a new meaning to red.
- **Scale tokens:** spacing (`--sp-*`), type sizes (`--fs-*`), control height (`--ctl-h`), radii (`--radius-*`, from the theme's corners), border width, control shape (`--ctl-r`, either corners or pill), and motion (`--dur-1..3`, `--ease`).
- **Structural settings.** Two theme settings change structure, not colour:
  - **Buttons and badges:** the corners or pill.
  - **Accents:** full or calm. Calm leaves the solid accent to the main action.
- **Contrast.** Every theme must pass `contrastProblems`, which the theme editor shows as its contrast warnings. A design that needs a new colour pair adds a check there.

## Data states (every view)

- **Loading:** a short muted line ("Loading…") in place of the content. Nothing jumps when the content arrives.
- **Empty:** a short line in the empty area.
  - With no filter: "Nothing here". With a filter: "No matches", plus **Clear filters** in the filter bar.
  - Where it helps, add the next step, such as the column's **+ New gig**. On a phone, also say which other column has matches.
- **Error:** a plain sentence in the danger colour next to what failed, with the server's reason.
  - Errors show inline, not in a toast, except for the failure of an Undo or a bulk action, which reports in the toast it came from.
  - A failed save keeps the user's text.
- **Many items:**
  - counts sit in pills;
  - columns and lists scroll on their own;
  - long names are cut with an ellipsis and show in full on hover.
- **Undo over confirm:**
  - A change that can be taken back acts at once, with an **Undo** in the toast.
  - A confirm dialog (`ConfirmModal`) is only for what can't be taken back.
  - The toast confirms things and offers Undo.

## Core components and their rules

- **One component per kind of data.** Screens that edit the same thing render the same component. `GigEditor` serves the panel, New gig, templates and recurring gigs. Extend it; don't copy it.
- **Shared pieces** live in `ui.tsx`; look there before building one:
  - dialogs: `Modal`, `ConfirmModal`;
  - menus and filters: `MoreMenu`, `MoreFilters` with `FilterField`, `ClearFilters`, `Segmented`;
  - pickers: `AssigneeSelect`, `LabelSelect`, `PrioritySelect`, `FlagSelect`;
  - badges and chips: `Pill`, `StatusBadge`, `StatusDot`, `StageIcon`, `PriorityBadge`, `PriorityIcon`, `LabelChip`, `WorkspaceChip`, `GigBadges`;
  - people: `Avatar`, `UserBadge`;
  - other: `Kbd`, `useCopyLink`.
  - Icons come from `icons.tsx`. Messages go through `toast.tsx`.
- **Buttons:**
  - Each area has at most one solid accent button, for its main action. An area is the top bar, a page toolbar, a dialog's footer or the gig panel.
  - Other buttons are secondary: a surface fill with a strong line. Icon buttons have no fill.
  - Danger actions are outlined in the danger colour.
- **Controls:**
  - Toggles (`Segmented`) are as wide as their content.
  - In a form (a `.form-grid` label, an admin `Field`, a theme editor row, the gig panel's settings, custom fields), selects and one-line inputs (text, number, date) share one standard width (`--field-w`), left-aligned, and go full width on a phone. An input across both columns (`span2`) keeps the whole row for long values; a control wrapped in its own picker (the theme editor's Google font box) keeps the picker's layout.
  - Outside forms, a text input fills its row (a title, a checklist item, a link) and a select fits its content (toolbars, bulk bars, list rows). Text areas take the whole row.
  - Sliders take the whole row.
- **Cards:**
  - Top line: badges and the key. Then the title, then chips (due date, labels). Then the foot: gear, archive, done or schedule line, people.
  - An agent's state shows as a badge on the top line and a block in the body.
  - A gig's colour is a stripe on the card's left edge.
  - A card never changes its whole background for a state. The recurring tint is the one exception.
- **Layout:**
  - The top bar lies over the page, and the page scrolls behind it.
  - The gig panel slides in over the right of the board and can expand to the whole page.
  - At phone width (the breakpoint is in `narrow.ts`), columns become tabs and the filters fold.
- **Accessibility:**
  - Every icon button has a label.
  - Focus is always visible.
  - Every mouse path has a keyboard path. Drag-and-drop has menu equivalents.
  - Tap targets are at least 44 × 44 px at phone width (the clickable box, padding included).
  - Motion stops under `prefers-reduced-motion`.

## Chosen on purpose (keep)

Generic polish advice flags these, but they are the product's own choices. A review leaves them as they are and lists any doubt for the owner.
- **Full accents is the default.** The active top-bar tab, the Board/Table switch and the column names are solid fills in the stage or accent colour. Calm accents is the quieter option a theme can choose.
- **The Recurring badge glows** (not under calm accents), and a recurring card is tinted, in every theme.
- **The key, counts and status are pills.**
- **The High contrast theme** uses a pure black page, for contrast.
- **Fonts:** the bundled fonts are served by gigg itself. A theme's Google font loads only after the user allows Google Fonts in the app (`fonts.ts`).

## Known drift (today's code, to fix when touched)

- **Undo:** only archiving (and bulk moves in the table) has an Undo toast. A board move and a single delete act at once without one; the table's bulk delete asks first, in a plain `Modal`. A deleted gig comes back from the Trash.
- **Motion:** some animations use literal timings instead of the motion tokens (card settle in `Board.tsx`, agent pulse, logo stars).
- **Glyphs:** a few menus and badges use text arrows and dots (priority arrows, ⋯, reorder arrows, ✓) instead of `icons.tsx`, and the table's bulk Delete button carries a 🗑 emoji.
- **Buttons:** the table's bulk bar has two solid accent buttons (Add, Assign); the table's bulk delete and the admin pages have solid danger buttons.
- **Data states:** the table words its empty and loading states differently from the board ("No gigs match these filters.", the count line).
- **Literals:** `--shadow-pop` and the logo flame colour are literal colours. Some components carry a literal fallback colour.
- **Tap targets:** controls keep the desktop control height (`--ctl-h`, under 44 px) at phone width.

## Checking a change

1. Set up the dev loop as `dev/README.md` describes ("One-command test loop").
2. Run `smoke` plus the scenario nearest your screen, for example `cards`, `topbar`, `accents` or `panel` (all of them are in `dev/shot/scenarios/`). Scenarios that add gigs need a fresh instance and go last in the list (see `dev/README.md`).
3. Look at the screenshots (in `GIGG_SHOT_OUT`, see `dev/README.md`) at 1440 and 390 px (the scenarios' phone width), in Daywalker and one dark theme. Judge the visible result, not the CSS property: for an overlay or a sticky element, scroll with real content.
