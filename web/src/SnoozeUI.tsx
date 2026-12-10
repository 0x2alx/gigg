// The snooze controls the board, the gig panel and the table share: the snoozes of the signed-in user,
// the five choices, and snooze / unsnooze with the toast's message and Undo.
import { useCallback, useEffect, useState } from "react";
import { api, ApiError, type Gig, type Snooze } from "./api";
import { DateTimeInput } from "./fields";
import { Icon } from "./icons";
import { active, nextExpiry, SNOOZE_CHOICES, snoozeWhen, untilFor } from "./snooze";
import { usePopover } from "./ui";

// useSnoozes: your snoozes, by gig. `snoozed(id)` is the one still holding; the view re-renders when a
// timed one ends. reload() after anything that may wake one (the board reloads it with its own load).
export function useSnoozes(): {
  snoozed: (gigId: number) => Snooze | undefined;
  count: (ids: Iterable<number>) => number;
  inProjects: (ids: ReadonlySet<number>) => number; // the snoozes still holding on gigs of these projects
  reload: () => void;
} {
  const [map, setMap] = useState<Map<number, Snooze>>(new Map());
  const [tick, setTick] = useState(0);
  const reload = useCallback(() => {
    api.snoozes().then(
      (r) => setMap(new Map(r.items.map((s) => [s.gig_id, s]))),
      () => undefined, // a failed reload keeps the last answer
    );
  }, []);
  useEffect(reload, [reload]);
  useEffect(() => {
    const at = nextExpiry(map.values(), Date.now());
    if (at === null) return;
    const t = setTimeout(() => setTick((n) => n + 1), Math.min(at - Date.now() + 50, 2 ** 31 - 1));
    return () => clearTimeout(t);
  }, [map, tick]);
  const now = Date.now();
  const snoozed = (id: number) => {
    const s = map.get(id);
    return active(s, now) ? s : undefined;
  };
  const count = (ids: Iterable<number>) => {
    let n = 0;
    for (const id of ids) if (snoozed(id)) n++;
    return n;
  };
  const inProjects = (ids: ReadonlySet<number>) => [...map.values()].filter((s) => ids.has(s.project_id) && active(s, now)).length;
  return { snoozed, count, inProjects, reload };
}

type Report = (message?: string, undo?: () => void) => void;
const errText = (e: unknown) => (e instanceof ApiError ? e.message : "try again");

// snoozeGig / unsnoozeGig: the call, then a toast line through `report`; a snooze's Undo unsnoozes it.
export function snoozeGig(gig: Pick<Gig, "id" | "key">, until: number | null, report: Report): void {
  api.snooze(gig.id, until).then(
    () => report(`Snoozed ${gig.key} ${snoozeWhen(until, Date.now())}`, () => unsnoozeGig(gig, report)),
    (e: unknown) => report(`Couldn't snooze ${gig.key}: ${errText(e)}`),
  );
}

export function unsnoozeGig(gig: Pick<Gig, "id" | "key">, report: Report): void {
  api.unsnooze(gig.id).then(
    () => report(`${gig.key} is back on the board`),
    (e: unknown) => report(`Couldn't unsnooze ${gig.key}: ${errText(e)}`),
  );
}

// SnoozeChoices: the five choices as menu items; "Until a date and time…" opens the date and time
// inputs in place, with a Snooze button.
export function SnoozeChoices({ onPick }: { onPick: (until: number | null) => void }) {
  const [picking, setPicking] = useState(false);
  const [at, setAt] = useState<number | null>(null);
  const ok = at !== null && at > Date.now();
  return (
    <>
      <div className="menu-label">Snooze</div>
      {SNOOZE_CHOICES.map(({ key, label }) =>
        key === "date" ? (
          <button key={key} type="button" role="menuitem" aria-expanded={picking} onClick={() => setPicking(!picking)}>
            <span className="menu-ico">
              <Icon name="calendar" />
            </span>{" "}
            {label}
          </button>
        ) : (
          <button key={key} type="button" role="menuitem" onClick={() => onPick(untilFor(key, Date.now()))}>
            <span className="menu-ico">
              <Icon name={key === "change" ? "refresh" : "clock"} />
            </span>{" "}
            {label}
          </button>
        ),
      )}
      {picking && (
        <div className="snooze-date">
          <DateTimeInput value={at} onChange={setAt} defaultTime="09:00" label="Snooze until" live />
          <button type="button" className="button small" disabled={!ok} onClick={() => ok && onPick(at)}>
            Snooze
          </button>
        </div>
      )}
    </>
  );
}

// SnoozeAction: the gig panel's control. Not snoozed: a Snooze button that opens the choices (no
// one-click default here). Snoozed: until when, and Unsnooze.
export function SnoozeAction({ gig, snooze, report }: { gig: Pick<Gig, "id" | "key">; snooze: Snooze | undefined; report: Report }) {
  const { open, setOpen, ref, panelRef } = usePopover();
  if (snooze)
    return (
      <span className="snooze-state">
        <span className="pill pill-muted" data-tip={`Snoozed ${snoozeWhen(snooze.until, Date.now())}: hidden from your board and table; anything new on the gig brings it back`}>
          <Icon name="clock" /> Snoozed {snoozeWhen(snooze.until, Date.now())}
        </span>
        <button type="button" className="button secondary small" onClick={() => unsnoozeGig(gig, report)} data-tip={`Snoozed ${snoozeWhen(snooze.until, Date.now())}`}>
          Unsnooze
        </button>
      </span>
    );
  return (
    <div className="more-menu snooze-action" ref={ref}>
      <button type="button" className="button secondary small snooze-button" aria-haspopup="menu" aria-expanded={open} onClick={() => setOpen((o) => !o)} aria-label="Snooze this gig" data-tip="Hide it from your own board and table for a while">
        <Icon name="clock" />
        <span className="snooze-label">Snooze</span>
      </button>
      {open && (
        <div className="menu" role="menu" ref={panelRef}>
          <SnoozeChoices
            onPick={(until) => {
              setOpen(false);
              snoozeGig(gig, until, report);
            }}
          />
        </div>
      )}
    </div>
  );
}
