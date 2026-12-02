// Inputs shared by the new-gig modal and the gig panel: labels, assignees, colour.
import { useEffect, useRef, useState, type KeyboardEvent as ReactKeyboardEvent, type ReactNode } from "react";
import type { Tag, User } from "./api";
import { fillTime, joinDateTime, parseHM, splitDateTime } from "./dates";
import { rovingNext } from "./swatches";

import { colorFor } from "./theme";
import { Avatar, LabelChip } from "./ui";

// assignable: the workspace's members plus the admins (who reach every workspace).
export function assignable(users: Map<number, User>, memberIds: number[]): User[] {
  const out = [...users.values()].filter((u) => memberIds.includes(u.id) || u.is_admin);
  return out.sort((a, b) => Number(a.kind === "agent") - Number(b.kind === "agent") || a.username.localeCompare(b.username));
}

// withCurrent: the candidates plus anyone already assigned who isn't one any more (a former member),
// so they stay visible and can be unassigned.
export function withCurrent(candidates: User[], ids: number[], users: Map<number, User>): User[] {
  const extra = ids.filter((id) => !candidates.some((u) => u.id === id)).map((id) => users.get(id)).filter((u): u is User => !!u);
  return extra.length ? [...candidates, ...extra] : candidates;
}

// autosave: each change saves at once (the gig panel), so Backspace in the empty box doesn't remove the last label.
export function LabelInput({ value, onChange, known, autosave }: { value: string[]; onChange: (v: string[]) => void; known: Tag[]; autosave?: boolean }) {
  const [text, setText] = useState("");
  const add = (name: string) => {
    const n = name.trim();
    if (n && !value.some((v) => v.toLowerCase() === n.toLowerCase())) onChange([...value, n]);
    setText("");
  };
  const suggestions = known.filter((k) => !value.some((v) => v.toLowerCase() === k.name.toLowerCase()) && k.name.toLowerCase().includes(text.toLowerCase()));
  const tagFor = (name: string): Tag => known.find((k) => k.name.toLowerCase() === name.toLowerCase()) ?? { id: 0, name, color: null };
  return (
    <div className="label-input">
      <div className="chips">
        {value.map((v) => (
          <LabelChip key={v} label={tagFor(v)} onRemove={() => onChange(value.filter((x) => x !== v))} />
        ))}
        <input
          className="chip-text"
          value={text}
          placeholder={value.length ? "" : "Add labels…"}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" || e.key === ",") {
              e.preventDefault();
              add(text);
            } else if (e.key === "Backspace" && !text && value.length && !autosave) {
              onChange(value.slice(0, -1));
            }
          }}
          aria-label="Add a label"
        />
      </div>
      {suggestions.length > 0 && (
        <div className="suggest">
          {suggestions.slice(0, 8).map((s) => (
            <button key={s.id} type="button" onClick={() => add(s.name)}>
              <LabelChip label={s} />
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

// AssigneePicker: people toggled on and off (assignees, and followers with label "Followers").
export function AssigneePicker({ value, onChange, candidates, label = "Assignees" }: { value: number[]; onChange: (v: number[]) => void; candidates: User[]; label?: string }) {
  const toggle = (id: number) => onChange(value.includes(id) ? value.filter((x) => x !== id) : [...value, id]);
  if (candidates.length === 0) return <span className="muted small">No members to pick.</span>;
  return (
    <div className="assignees" role="group" aria-label={label}>
      {candidates.map((u) => (
        <button key={u.id} type="button" className={"assignee" + (value.includes(u.id) ? " on" : "")} aria-pressed={value.includes(u.id)} onClick={() => toggle(u.id)} data-tip={u.kind === "agent" ? "An agent" : undefined}>
          <Avatar user={u} />
          <span>{u.display_name || u.username}</span>
        </button>
      ))}
    </div>
  );
}

const SWATCHES = ["#E5484D", "#F76B15", "#FFC53D", "#46A758", "#12A594", "#0090FF", "#3E63DD", "#8E4EC6", "#D6409F", "#A18072"];

export function ColorPicker({ value, onChange }: { value: string | null; onChange: (v: string | null) => void }) {
  return (
    <div className="swatches">
      <SwatchGroup
        label="Colour"
        options={[
          { id: "none", name: "No colour", face: "∅", className: "none", on: value === null, pick: () => onChange(null) },
          ...SWATCHES.map((c) => ({ id: c, name: `Colour ${c}`, on: value?.toUpperCase() === c, background: colorFor("", c), pick: () => onChange(c) })),
        ]}
      />
    </div>
  );
}

export interface SwatchOption {
  id: string;
  name: string; // what a screen reader says ("Auto", "#E5484D")
  on: boolean;
  pick: () => void;
  background?: string;
  face?: ReactNode; // a letter or sign on the swatch (A for Auto, ∅ for none)
  title?: string;
  className?: string;
}

// SwatchGroup: a row of colour swatches as one radio group: one tab stop (the picked swatch, else the
// first), the arrow keys move and pick, Home and End jump to the ends. It sits inside a .swatches row
// without changing its layout (display: contents).
export function SwatchGroup({ options, label, labelledBy }: { options: SwatchOption[]; label?: string; labelledBy?: string }) {
  const ref = useRef<HTMLDivElement>(null);
  const [focusId, setFocusId] = useState<string | null>(null);
  const stop = Math.max(0, options.findIndex((o) => o.on));
  // focus by id after the pick re-rendered the row (the list can change when a colour is picked)
  useEffect(() => {
    if (focusId === null) return;
    [...(ref.current?.querySelectorAll<HTMLElement>('[role="radio"]') ?? [])].find((b) => b.dataset.id === focusId)?.focus();
    setFocusId(null);
  }, [focusId]);
  const key = (e: ReactKeyboardEvent, i: number) => {
    const next = rovingNext(e.key, i, options.length);
    if (next < 0) return;
    e.preventDefault();
    const o = options[next]!;
    if (!o.on) o.pick();
    setFocusId(o.id);
  };
  return (
    <div className="swatch-group" role="radiogroup" aria-label={label} aria-labelledby={labelledBy} ref={ref}>
      {options.map((o, i) => (
        <button
          key={o.id}
          type="button"
          role="radio"
          data-id={o.id}
          aria-checked={o.on}
          tabIndex={i === stop ? 0 : -1}
          aria-label={o.name}
          title={o.title}
          className={"swatch" + (o.className ? " " + o.className : "") + (o.on ? " on" : "")}
          style={o.background ? { background: o.background } : undefined}
          onClick={o.pick}
          onKeyDown={(e) => key(e, i)}
        >
          {o.face}
        </button>
      ))}
    </div>
  );
}

export function toDateInput(ms: number | null): string {
  if (!ms) return "";
  const d = new Date(ms);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

export function fromDateInput(v: string): number | null {
  return v ? new Date(v + "T12:00:00").getTime() : null;
}

// TimeInput: a time of day typed on the 24-hour clock ("HH:MM" out, "" while what's typed isn't a
// time), as the app shows every time. The browser's own time picker follows the device's locale (it
// may read "11:00 PM" next to a schedule named "23:00"), so schedule timings use this one. What's
// typed stays as typed; leaving the field writes it out in full ("930" -> "09:30").
export function TimeInput({ value, onChange, className, invalid, ...rest }: {
  value: string;
  onChange: (v: string) => void;
  className?: string;
  invalid?: boolean;
  "aria-label"?: string;
  "aria-describedby"?: string;
  disabled?: boolean;
  required?: boolean;
}) {
  const [text, setText] = useState(value);
  const sent = useRef(value); // the value this field last reported
  useEffect(() => {
    // changed from outside (a schedule picked): show it
    if (value !== sent.current) {
      sent.current = value;
      setText(value);
    }
  }, [value]);
  return (
    <input
      {...rest}
      type="text"
      inputMode="numeric"
      autoComplete="off"
      placeholder="HH:MM"
      maxLength={5}
      size={5}
      className={className}
      value={text}
      aria-invalid={invalid || undefined}
      onChange={(e) => {
        setText(e.target.value);
        const v = parseHM(e.target.value) ?? "";
        sent.current = v;
        if (v !== value) onChange(v);
      }}
      onBlur={() => {
        const v = parseHM(text);
        if (v) setText(v);
      }}
    />
  );
}

// DateTimeInput: a local date plus a time (unix ms out). Picking only a date fills in defaultTime
// (shown, so the user sees it). live: report every valid change (forms); otherwise commit when focus
// leaves the date field (also into its time field: a reload then keeps the picked date), when it
// leaves the pair, or on Enter (the gig panel, which saves each commit).
export function DateTimeInput({ value, onChange, defaultTime, label, disabled, live }: {
  value: number | null;
  onChange: (v: number | null) => void;
  defaultTime: string;
  label: string;
  disabled?: boolean;
  live?: boolean;
}) {
  const [v, setV] = useState(() => splitDateTime(value));
  const box = useRef<HTMLDivElement>(null);
  const sent = useRef<number | null | undefined>(undefined); // the last value committed, until `value` catches up
  useEffect(() => {
    sent.current = undefined;
    if (!box.current?.contains(document.activeElement)) setV(splitDateTime(value));
  }, [value]);
  const emit = (next: { date: string; time: string }) => {
    const ms = joinDateTime(next.date, next.time, defaultTime);
    if (ms === (sent.current === undefined ? (value ?? null) : sent.current)) return; // nothing new (two blurs, one change)
    if (ms !== null || !next.date) {
      sent.current = ms;
      onChange(ms);
    }
  };
  const set = (next: { date: string; time: string }) => {
    setV(next);
    if (live) emit(next);
  };
  return (
    <div
      className="dt-input"
      ref={box}
      role="group"
      aria-label={label}
      onBlur={(e) => {
        if (!live && !e.currentTarget.contains(e.relatedTarget as Node | null)) emit(v);
      }}
      onKeyDown={(e) => {
        if (!live && e.key === "Enter") {
          e.preventDefault();
          emit(v);
        }
      }}
    >
      <input
        type="date"
        value={v.date}
        disabled={disabled}
        aria-label={`${label} date`}
        onChange={(e) => set({ date: e.target.value, time: fillTime(e.target.value, v.time, defaultTime) })}
        onFocus={() => (sent.current = undefined)} // a save that failed can be sent again
        onBlur={() => !live && emit(v)}
      />
      <TimeInput className="time" value={v.time} disabled={disabled || !v.date} aria-label={`${label} time`} onChange={(t) => set({ ...v, time: t })} />
      {!disabled && v.date && (
        <button type="button" className="icon-button dt-clear" aria-label={`Clear ${label.toLowerCase()}`} title="Clear" onClick={() => {
          const next = { date: "", time: "" };
          setV(next);
          if (value !== null) {
            sent.current = null;
            onChange(null);
          }
        }}>
          ×
        </button>
      )}
    </div>
  );
}
