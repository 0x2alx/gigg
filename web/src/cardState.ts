// What a board card says about the agent side of a gig: the badge at its top left and the block
// under its title (a running run, a question waiting for an answer, a run that failed).
import type { Gig, RunBrief } from "./api";
import { relTime } from "./errands";

export type CardStateKind = "running" | "queued" | "answer" | "failed";

export interface CardState {
  kind: CardStateKind;
  label: string; // the badge text
  tip: string;
}

const FAILED: Record<string, string> = { error: "Failed", timeout: "Timed out", interrupted: "Interrupted" };

// question: the gig's brief on the board and in lists, or the Inbox's full comment; only its presence counts
type CardGig = Pick<Gig, "status_category" | "resume_requested_at" | "last_run" | "archived_at"> & { question?: { kind: string } | null };

// the icon of each state's badge (a running card shows its pulsing dot instead)
export const STATE_ICON = { running: "play", queued: "refresh", answer: "question", failed: "alert" } as const;

// askLabel: who left the waiting gig's question or report, as the card and the Inbox say it
export const askVerb = (kind: string) => (kind === "question" ? "asks" : "reports");
export function askLabel(kind: string, name?: string): string {
  if (name) return `${name} ${askVerb(kind)}`;
  return kind === "question" ? "Question" : "Report";
}

export function cardState(t: CardGig): CardState | null {
  if (t.archived_at) return null; // archived: out of the agents' way, nothing to act on
  const r = t.last_run;
  const closed = t.status_category === "done" || t.status_category === "cancelled";
  if (r?.status === "running") return { kind: "running", label: "Running", tip: "An agent is working on it now" };
  if (t.resume_requested_at && t.status_category === "todo")
    return { kind: "queued", label: "Resume queued", tip: "Resume requested: the agent's runner continues its previous session on its next pass" };
  if (t.status_category === "waiting" && t.question) return { kind: "answer", label: "Needs answer", tip: "The agent asked a question and waits for a person" };
  if (r && !closed && FAILED[r.status]) return { kind: "failed", label: FAILED[r.status]!, tip: "The agent's last run didn't finish" };
  return null;
}

const RUN_WORDS: Record<RunBrief["status"], string> = {
  running: "running now",
  done: "done",
  needs_human: "needs a person",
  error: "failed",
  timeout: "timed out",
  interrupted: "interrupted",
  parked: "parked",
};

// runWorkedTip: the tooltip of the small "an agent has worked on it" badge: the last run's outcome in
// words, who ran it and when ("Last run: needs a person, by Scout, 3 h ago").
export function runWorkedTip(r: Pick<RunBrief, "status" | "started_at" | "ended_at">, worker: string, now: number): string {
  const when = relTime(r.ended_at ?? r.started_at, now);
  return `Last run: ${RUN_WORDS[r.status] ?? r.status}${worker ? `, by ${worker}` : ""}, ${when}`;
}

// elapsed: a duration as a card shows it ("42s", "4m 12s", "1h 05m").
export function elapsed(ms: number): string {
  const s = Math.max(0, Math.floor(ms / 1000));
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m ${String(s % 60).padStart(2, "0")}s`;
  const h = Math.floor(m / 60);
  return `${h}h ${String(m % 60).padStart(2, "0")}m`;
}

// plainText: Markdown flattened to one line of plain text for a short preview.
export function plainText(md: string): string {
  return md
    .replace(/```[\s\S]*?(```|$)/g, " ")
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/`([^`]*)`/g, "$1")
    // no lookbehind here: Safari before 16.4 can't parse it, and that would break the whole bundle
    .replace(/(\*\*|~~)(.+?)\1/g, "$2")
    .replace(/(^|[^\w*])\*([^*\s](?:[^*]*[^*\s])?)\*(?!\w)/g, "$1$2")
    .replace(/(^|\W)__([^_]+?)__(?!\w)/g, "$1$2")
    .replace(/(^|\W)_([^_\s](?:[^_]*[^_\s])?)_(?!\w)/g, "$1$2")
    .replace(/^\s{0,3}(#{1,6}\s+|>\s?|[-*+]\s+(\[[ xX]\]\s+)?|\d+[.)]\s+)/gm, "")
    .replace(/\s+/g, " ")
    .trim();
}
