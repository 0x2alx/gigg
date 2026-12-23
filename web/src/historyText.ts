// historyText: a gig's activity entries as short readable phrases (the History section).
import { fmtTime, priorityNames, type User } from "./api";
import type { ActivityItem } from "./live";

type Data = Record<string, unknown> | null | undefined;

const RUN_FIELDS = ["model", "effort", "always_run", "allowed_tools"];
const DATE_LABEL: Record<string, string> = { start_at: "start", due_at: "due date", not_after: "window close" };

function str(v: unknown): string {
  return typeof v === "string" ? v : typeof v === "number" ? String(v) : "";
}

function when(v: unknown): string {
  return typeof v === "number" ? fmtTime(v) : "";
}

function quote(s: string, max = 60): string {
  const t = s.length > max ? s.slice(0, max - 1) + "…" : s;
  return `“${t}”`;
}

function names(ids: unknown, users: Map<number, User>): string {
  if (!Array.isArray(ids) || ids.length === 0) return "";
  return ids.map((id) => users.get(Number(id))?.display_name || users.get(Number(id))?.username || "someone").join(", ");
}

// Fields a gig.updated entry may carry that follow another change (a reopened window clears "missed",
// a new parent can place it with its epic's gigs).
const QUIET = new Set(["missed_at", "position"]);

function labelNames(v: unknown): string[] {
  if (!Array.isArray(v)) return [];
  return v.map((l) => (l && typeof l === "object" ? str((l as { name?: unknown }).name) : str(l)));
}

// peopleDiff: who joined and who left a list of people (from {old, new}); null for an older entry
// that held only the new list.
function peopleDiff(ov: Record<string, unknown> | null, v: unknown): { added: number[]; gone: number[] } | null {
  const now = Array.isArray(v) ? (v as unknown[]).map(Number) : [];
  if (!ov || !("old" in ov) || !Array.isArray(ov.old)) return null;
  const was = (ov.old as unknown[]).map(Number);
  return { added: now.filter((id) => !was.includes(id)), gone: was.filter((id) => !now.includes(id)) };
}

// followerChange: who started or stopped following (from {old, new}); a bare list reads as the new set.
function followerChange(ov: Record<string, unknown> | null, v: unknown, users: Map<number, User>): string {
  const d = peopleDiff(ov, v);
  if (!d) return Array.isArray(v) && v.length ? `set the followers to ${names(v, users)}` : "removed the followers";
  const parts: string[] = [];
  if (d.added.length) parts.push(`added ${names(d.added, users)} as follower${d.added.length === 1 ? "" : "s"}`);
  if (d.gone.length) parts.push(`removed ${names(d.gone, users)} from the followers`);
  return parts.length ? parts.join(", ") : "changed the followers";
}

// assigneeChange: who was assigned or unassigned (from {old, new}); a bare list reads as the new set.
function assigneeChange(ov: Record<string, unknown> | null, v: unknown, users: Map<number, User>): string {
  const d = peopleDiff(ov, v);
  if (!d) return Array.isArray(v) && v.length ? `assigned ${names(v, users)}` : "removed the assignees";
  const parts: string[] = [];
  if (d.added.length) parts.push(`assigned ${names(d.added, users)}`);
  if (d.gone.length) parts.push(`unassigned ${names(d.gone, users)}`);
  return parts.length ? parts.join(", ") : "changed the assignees";
}

// changes: the readable parts of a gig.updated entry, one per field that changed. Entries hold
// {old, new} per field; older ones held only the new value for some fields, read as it is.
export function changes(d: Data, users: Map<number, User>): string[] {
  if (!d) return ["edited the gig"];
  const out: string[] = [];
  let runDone = false;
  for (const [k, raw] of Object.entries(d)) {
    if (QUIET.has(k)) continue;
    const ov = raw && typeof raw === "object" && !Array.isArray(raw) ? (raw as Record<string, unknown>) : null;
    const v = ov && "new" in ov ? ov.new : raw;
    if (k === "title") out.push(`renamed it to ${quote(str(ov?.new))}`);
    else if (k === "description_md") out.push("edited the description");
    else if (k === "priority") out.push(`set priority to ${priorityNames[Number(ov?.new)] ?? str(ov?.new)}${ov && "old" in ov ? ` (was ${priorityNames[Number(ov.old)] ?? str(ov.old)})` : ""}`);
    else if (k === "color") out.push(v ? "changed the colour" : "removed the colour");
    else if (RUN_FIELDS.includes(k)) {
      if (!runDone) out.push("changed the agent run settings");
      runDone = true;
    } else if (k in DATE_LABEL) out.push(v ? `set the ${DATE_LABEL[k]} to ${when(v)}` : `cleared the ${DATE_LABEL[k]}`);
    else if (k === "parent_id") out.push(v ? "set a parent gig" : "removed the parent gig");
    else if (k === "labels") out.push(labelNames(v).length ? `set labels to ${labelNames(v).join(", ")}` : "removed the labels");
    else if (k === "assignees") out.push(assigneeChange(ov, v, users));
    else if (k === "followers") out.push(followerChange(ov, v, users));
    else out.push(`changed ${k.replace(/_/g, " ")}`);
  }
  return out.length ? out : ["edited the gig"];
}

const RELATION: Record<string, string> = { blocks: "blocks", relates: "relates to" };

// describe: one entry as a short phrase (without the actor).
export function describe(it: Pick<ActivityItem, "action" | "data">, users: Map<number, User>): string {
  const d = it.data as Data;
  switch (it.action) {
    case "gig.created":
      return d?.cloned_from ? "created this gig as a copy" : "created this gig";
    case "gig.from_template":
      return `filled it from the template ${quote(str(d?.name))}`;
    case "gig.updated":
      return changes(d, users).join(", ");
    case "gig.moved": {
      const parts: string[] = [];
      if (d?.new_key) parts.push(`moved it to another project (now ${str(d.new_key)})`);
      if (d?.from_status !== d?.to_status && d?.to_status) parts.push(`moved it from ${str(d?.from_status)} to ${str(d.to_status)}`);
      return parts.length ? parts.join(", ") : "reordered it";
    }
    case "gig.deleted":
      return "moved it to the trash";
    case "gig.restored":
      return "restored it from the trash";
    case "gig.archived":
      return "archived it";
    case "gig.unarchived":
      return "took it out of the archive";
    case "gig.custom": {
      const fields = d ? Object.keys(d) : [];
      if (fields.length === 0) return "changed custom fields";
      return fields.length === 1 && d![fields[0]!] === null ? `cleared ${fields[0]}` : `set ${fields.join(", ")}`;
    }
    case "gig.resume_requested":
      return "asked the agent to continue";
    // kind is seen from this gig (blocks, blocked_by, relates); hidden: the other gig is one you can't see
    case "relation.added":
      return `linked it: ${RELATION[str(d?.kind)] ?? str(d?.kind).replace(/_/g, " ")} ${d?.hidden ? "a gig you can't see" : str(d?.to)}`;
    case "relation.removed":
      return `removed the link to ${d?.hidden ? "a gig you can't see" : str(d?.to)}`;
    case "checklist.added": {
      const n = Array.isArray(d?.items) ? d.items.length : 1;
      return n === 1 ? "added a checklist item" : `added ${n} checklist items`;
    }
    case "checklist.updated":
      return "updated the checklist";
    case "checklist.removed":
      return "removed a checklist item";
    case "comment.created":
      return "commented";
    case "comment.edited":
      return "edited a comment";
    case "comment.deleted":
      return "deleted a comment";
    case "attachment.created":
    case "attachment.deleted": {
      const what = d?.kind === "link" ? "a link" : d?.kind === "commit" ? "a commit" : "a file";
      const name = d?.kind === "commit" ? str(d?.value).slice(0, 7) : str(d?.filename) || str(d?.value);
      const verb = it.action === "attachment.created" ? "attached" : "removed";
      return `${verb} ${what}${name ? ` ${quote(name)}` : ""}`;
    }
    case "run.started":
      return "started an agent run";
    case "run.finished":
      return `finished an agent run${d?.status ? ` (${str(d.status).replace(/_/g, " ")})` : ""}`;
    case "run.stale":
      return "an agent run stopped reporting";
    default:
      return it.action.replace(/[._]/g, " ");
  }
}

