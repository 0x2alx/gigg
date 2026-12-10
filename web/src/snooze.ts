// Snooze: your own hide on a gig, for your board and table. The server keeps it (GET /me/snoozes) and
// ends it when something happens to the gig (a comment, a status change, a run starting or ending);
// a timed snooze ends at its time, which these helpers check against the clock. A view reloads the
// snoozes with its own reload, so one woken by activity comes back with the next refresh.
import type { Snooze } from "./api";

export type SnoozeChoice = "1d" | "3d" | "1w" | "date" | "change";

export const SNOOZE_CHOICES: { key: SnoozeChoice; label: string }[] = [
  { key: "1d", label: "1 day" },
  { key: "3d", label: "3 days" },
  { key: "1w", label: "1 week" },
  { key: "date", label: "Until a date and time…" },
  { key: "change", label: "Until something changes" },
];

const DAY = 86_400_000;

// untilFor: the time a choice snoozes until (null: until something changes); "date" needs its own time.
export function untilFor(choice: Exclude<SnoozeChoice, "date">, now: number): number | null {
  return choice === "change" ? null : now + { "1d": 1, "3d": 3, "1w": 7 }[choice] * DAY;
}

// active: the snooze still holds at now.
export const active = (s: Snooze | undefined, now: number): s is Snooze => !!s && (s.until === null || s.until > now);

// snoozeWhen: "until something changes", "until tomorrow 10:16", "until Fri 12 Dec 10:16" (24-hour clock).
export function snoozeWhen(until: number | null, now: number): string {
  if (until === null) return "until something changes";
  const d = new Date(until);
  const hm = `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
  const day = (t: number) => new Date(t).toDateString();
  if (day(until) === day(now)) return `until today ${hm}`;
  if (day(until) === day(now + DAY)) return `until tomorrow ${hm}`;
  return `until ${d.toLocaleDateString(undefined, { weekday: "short", day: "numeric", month: "short" })} ${hm}`;
}

// nextExpiry: the earliest timed snooze still ahead (to re-render when it ends), or null.
export function nextExpiry(snoozes: Iterable<Snooze>, now: number): number | null {
  let n: number | null = null;
  for (const s of snoozes) if (s.until !== null && s.until > now && (n === null || s.until < n)) n = s.until;
  return n;
}
