// GigEditor: the one gig editor. The open gig's panel, New gig, New/Edit recurring gig and
// New/Edit template all render this component, so they have the same boxes in the same order with
// the same controls: the gig (title and description), Checklist and Subgigs on the left; Where,
// When, Details, Agent run, Dependencies and Fields on the right.
// What differs is only where a change goes (`set`): the panel saves it at once, a form keeps it until
// Create/Save. A mode hides the boxes and rows that don't apply (a template has no When) and the
// caller adds its own (comments, the agent session and history in the panel; Repeat in a form).
import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { priorityNames, type Status, type Tag, type User, type StartCategory } from "./api";
import { useApp, type WorkspaceTree } from "./App";
import { AssigneePicker, ColorPicker, DateTimeInput, LabelInput, withCurrent } from "./fields";
import { DEFAULT_DUE_TIME, DEFAULT_START_TIME } from "./dates";
import { Markdown } from "./markdown";
import { MarkdownEditor } from "./LazyEditor";
import { Clamp } from "./Clamp";
import { AgentRunGroup, PropGroup, Row } from "./GigSections";
import { ARCHIVE_CHOICES, MinutesSelect, type RunSettings } from "./runsettings";
import { LabelChip, Pill, PriorityBadge, StatusBadge, UserBadge } from "./ui";
import { Icon } from "./icons";

export type EditorMode = "gig" | "new" | "recurring" | "template";

// what the Followers row's tip says in each mode
const FOLLOWERS_TIP: Record<EditorMode, string> = {
  gig: "They get its bells (reports, questions, failed runs, missed windows) as their bell settings allow, like the assignees",
  new: "They get its bells as their bell settings allow, like the assignees. You follow the gigs you create unless you turned that off in your profile",
  recurring: "Each gig it creates starts with these followers (kept in its template)",
  template: "Each gig made from it starts with these followers",
};

// EditorValue: what the editor shows. The keys are the gig API's, so the panel can send a change as is.
export interface EditorValue {
  title: string;
  description_md: string;
  priority: number;
  labels: string[];
  assignees: number[];
  followers: number[];
  color: string | null;
  epic?: boolean; // a gig or a new gig only: stands out on the board
  start_at: number | null;
  due_at: number | null;
  not_after: number | null;
  project: number;
  status: number;
  run: RunSettings;
}
export type EditorChange = Partial<Omit<EditorValue, "run">>;

export function GigEditor(p: {
  mode: EditorMode;
  v: EditorValue;
  set: (c: EditorChange) => void;
  setRun: (c: Partial<RunSettings>) => void;
  onToolsError?: (bad: string | null | undefined) => void;
  // saving the title and description (the panel): only what the editor changed, onto `version` (the
  // gig version the editor opened on; none = overwrite on purpose). "conflict": the gig changed meanwhile.
  saveText?: (changes: TextChanges, version?: number) => Promise<boolean | "conflict">;
  textVersion?: number; // the gig's version now (the editor keeps the one it opened on)
  // files pasted or dropped into the description: attached, returning the URL to link (see MarkdownEditor)
  attach?: (file: File) => Promise<string>;
  canWrite: boolean;
  ws: WorkspaceTree;
  places?: WorkspaceTree[]; // a new gig may move to these workspaces
  onWorkspace?: (id: number) => void;
  anyProject?: { on: boolean; set: (on: boolean) => void }; // a template may be for any project
  // a template shared by every workspace (Shared library): set given = the scope can still be chosen.
  // Shared: no workspace, any project, no assignees (each recurring gig names its own)
  shared?: { on: boolean; set?: (on: boolean) => void };
  projectLocked?: string; // the project can't change: why (shown under it)
  statuses?: Status[]; // the status row (none for a template or a recurring gig)
  // a template or recurring gig: where its gigs start (Backlog keeps them from the runner)
  startIn?: { value: StartCategory; set: (v: StartCategory) => void };
  statusBusy?: boolean;
  currentStatus?: { name: string; category: Status["category"] }; // shown read-only when it isn't in statuses (cancelled)
  labelTags?: Tag[]; // the gig's own labels (their colours, when the workspace list is stale)
  dates?: boolean; // Start, Due, Window closes (not for a recurring gig: the schedule sets them)
  knownLabels: Tag[];
  candidates: User[];
  alwaysLocked: boolean;
  timeoutLock?: "clear" | "all";
  canTools: boolean;
  overdue?: boolean;
  head?: ReactNode; // in the gig box, above the text (template name, from template)
  people?: ReactNode; // in the gig box, below the text (who made it, who it's for)
  summary?: ReactNode; // in the gig box, between the title and the description (the panel's Summary)
  aliases?: string[];
  leftSecs: ReactNode; // Checklist, Subgigs
  mainEnd?: ReactNode; // the panel's comments
  whenEnd?: ReactNode; // more When rows (missed, repeats; Repeat in a form)
  detailsEnd?: ReactNode; // more Details rows
  meta?: ReactNode; // one quiet line under the properties (the panel: who created it, when it changed)
  sideMid?: ReactNode; // the panel's agent session
  rightSecs: ReactNode; // Dependencies, Fields (and the panel's History)
  sideEnd?: ReactNode; // the panel's actions
}) {
  const { users } = useApp();
  const { mode, v, set, canWrite, ws } = p;
  const tpl = mode === "template";
  const status = p.statuses?.find((s) => s.id === v.status);
  const [showWindow, setShowWindow] = useState(false);
  const lockId = useId();
  return (
    <div className="tp-body">
      <div className="tp-main">
        <section className="tp-box tp-gig" aria-label={tpl ? "Template" : "Gig"}>
          {p.head}
          <GigText
            key={mode === "gig" ? "live" : "draft"}
            title={v.title}
            description={v.description_md}
            live={mode === "gig"}
            canWrite={canWrite}
            users={p.candidates}
            titleLabel={tpl ? "Gig title" : "Title"}
            titlePlaceholder={tpl ? "Gig title: what needs doing?" : "Title: what needs doing?"}
            aliases={p.aliases}
            onDraft={(title, description_md) => set({ title, description_md })}
            onSave={p.saveText}
            version={p.textVersion}
            attach={p.attach}
            summary={p.summary}
          />
          {p.people}
        </section>
        <div className="tsecs">{p.leftSecs}</div>
        {p.mainEnd}
      </div>
      <div className="tp-side">
        <div className="tp-props">
          <PropGroup icon="layers" title="Where">
            {p.shared && (
              <Row tip="A shared template is offered in every workspace; it is changed with the Shared library permission" label="Scope">
                {p.shared.set ? (
                  <select value={p.shared.on ? "shared" : "ws"} onChange={(e) => p.shared!.set!(e.target.value === "shared")} aria-label="Scope">
                    <option value="ws">This workspace</option>
                    <option value="shared">Shared: every workspace</option>
                  </select>
                ) : (
                  <span className="pill pill-shared">{p.shared.on ? "Shared: every workspace" : "This workspace"}</span>
                )}
              </Row>
            )}
            {p.shared?.on ? (
              <Row label="Project">
                <span className="pill pill-ws">any project</span>
              </Row>
            ) : (
            <>
            {p.places && p.places.length > 1 && p.onWorkspace && (
              <Row label="Workspace">
                <select value={ws.id} onChange={(e) => p.onWorkspace!(Number(e.target.value))} aria-label="Workspace">
                  {p.places.map((w) => (
                    <option key={w.id} value={w.id}>
                      {w.name}
                    </option>
                  ))}
                </select>
              </Row>
            )}
            <Row label="Project" className="tp-where">
              {!(p.places && p.places.length > 1 && p.onWorkspace) && (
                <span className="pill pill-ws" data-tip="Workspace">
                  {ws.name}
                </span>
              )}
              {canWrite ? (
                <select
                  value={p.anyProject?.on ? "any" : v.project}
                  onChange={(e) => {
                    if (e.target.value === "any") p.anyProject?.set(true);
                    else {
                      p.anyProject?.set(false);
                      set({ project: Number(e.target.value) });
                    }
                  }}
                  disabled={!!p.projectLocked}
                  aria-label="Project"
                  aria-describedby={p.projectLocked ? lockId : undefined}
                >
                  {p.anyProject && <option value="any">Any project</option>}
                  {ws.projects.map((x) => (
                    <option key={x.id} value={x.id}>
                      {x.key} · {x.name}
                    </option>
                  ))}
                </select>
              ) : (
                ws.projects.find((x) => x.id === v.project)?.name
              )}
              {canWrite && p.projectLocked && (
                <span className="muted small rf-note" id={lockId}>
                  {p.projectLocked}
                </span>
              )}
            </Row>
            </>
            )}
            {p.startIn && (
              <Row label="Starts in">
                <select
                  value={p.startIn.value}
                  onChange={(e) => p.startIn!.set(e.target.value as StartCategory)}
                  aria-label="Starts in"
                  data-tip="Where its gigs start. Backlog: they wait there for someone to move them to To-Do, so an agent's runner doesn't pick them up on its own."
                >
                  <option value="">Project default</option>
                  <option value="backlog">Backlog</option>
                  <option value="todo">To-Do</option>
                </select>
              </Row>
            )}
            {p.statuses && (
              <Row label="Status">
                {canWrite ? (
                  <select value={v.status} onChange={(e) => set({ status: Number(e.target.value) })} disabled={p.statusBusy} aria-busy={p.statusBusy || undefined} aria-label="Status">
                    {p.statuses.map((x) => (
                      <option key={x.id} value={x.id}>
                        {x.name}
                      </option>
                    ))}
                  </select>
                ) : (
                  (status ?? p.currentStatus) && <StatusBadge name={(status ?? p.currentStatus)!.name} category={(status ?? p.currentStatus)!.category} />
                )}
              </Row>
            )}
          </PropGroup>

          {!tpl && (
            <PropGroup icon="calendar" title="When">
              {p.dates && (
                <>
                  <Row wide label={v.not_after ? "Window opens" : "Start"}>
                    <DateTimeInput value={v.start_at} defaultTime={DEFAULT_START_TIME} label={v.not_after ? "Window opens" : "Start"} disabled={!canWrite} live={mode !== "gig"} onChange={(x) => set({ start_at: x })} />
                  </Row>
                  <Row wide label={<>Due {p.overdue && <Pill color="#E5484D">overdue</Pill>}</>}>
                    <DateTimeInput value={v.due_at} defaultTime={DEFAULT_DUE_TIME} label="Due" disabled={!canWrite} live={mode !== "gig"} onChange={(x) => set({ due_at: x })} />
                  </Row>
                  {(!!v.not_after || (canWrite && showWindow)) && (
                    <Row tip="After this moment the gig can’t be started any more; untouched, it is marked missed" wide label="Window closes">
                      <DateTimeInput value={v.not_after} defaultTime={DEFAULT_DUE_TIME} label="Window closes" disabled={!canWrite} live={mode !== "gig"} onChange={(x) => set({ not_after: x })} />
                    </Row>
                  )}
                  {canWrite && !v.not_after && !showWindow && (
                    <Row label="" wide>
                      <button type="button" className="link small tp-add" onClick={() => setShowWindow(true)} data-tip="A moment after which the gig can’t be started any more; untouched, it is marked missed">
                        <Icon name="plus" /> Window closes
                      </button>
                    </Row>
                  )}
                </>
              )}
              {p.whenEnd}
            </PropGroup>
          )}

          <PropGroup icon="users" title="Details">
            <Row label="Priority">
              {canWrite ? (
                <select value={v.priority} onChange={(e) => set({ priority: Number(e.target.value) })} aria-label="Priority">
                  {priorityNames.map((n, i) => (
                    <option key={n} value={i}>
                      {n}
                    </option>
                  ))}
                </select>
              ) : (
                <PriorityBadge priority={v.priority} showNone />
              )}
            </Row>
            <Row label="Labels" wide>
              {canWrite ? (
                <LabelInput value={v.labels} onChange={(labels) => set({ labels })} known={p.knownLabels} autosave={mode === "gig"} />
              ) : (
                <div className="chips">
                  {v.labels.map((n) => (
                    <LabelChip key={n} label={p.labelTags?.find((l) => l.name === n) ?? p.knownLabels.find((l) => l.name === n) ?? { id: 0, name: n, color: null }} />
                  ))}
                  {v.labels.length === 0 && <span className="muted">none</span>}
                </div>
              )}
            </Row>
            {!p.shared?.on && (
            <Row label="Assignees" wide>
              {canWrite ? (
                <AssigneePicker value={v.assignees} onChange={(assignees) => set({ assignees })} candidates={withCurrent(p.candidates, v.assignees, users)} />
              ) : (
                <div className="chips">
                  {v.assignees.map((id) => (
                    <UserBadge key={id} user={users.get(id)} />
                  ))}
                  {v.assignees.length === 0 && <span className="muted">nobody</span>}
                </div>
              )}
            </Row>
            )}
            {!p.shared?.on && (
            <Row label="Followers" wide tip={FOLLOWERS_TIP[mode]}>
              {canWrite ? (
                <AssigneePicker label="Followers" value={v.followers} onChange={(followers) => set({ followers })} candidates={withCurrent(p.candidates, v.followers, users)} />
              ) : (
                <div className="chips">
                  {v.followers.map((id) => (
                    <UserBadge key={id} user={users.get(id)} />
                  ))}
                  {v.followers.length === 0 && <span className="muted">nobody</span>}
                </div>
              )}
            </Row>
            )}
            {v.epic !== undefined && (
              <Row label="Epic" wide tip="A bigger piece of work, often the gig others depend on: a stronger, glowing border and a mountain on its card">
                <label className="admin-check">
                  <input type="checkbox" aria-label="Epic" checked={v.epic} disabled={!canWrite} onChange={(e) => set({ epic: e.target.checked })} />
                  <span className="muted small">stands out on the board</span>
                </label>
              </Row>
            )}
            <Row label="Colour" wide>
              {canWrite ? (
                <ColorPicker value={v.color} onChange={(color) => set({ color })} />
              ) : v.color ? (
                <span className="swatch on" style={{ background: v.color }} />
              ) : (
                <span className="muted">none</span>
              )}
            </Row>
            <Row tip="Archive it on its own this long after it is done or cancelled" label="Auto-archive">
              <MinutesSelect
                value={v.run.auto_archive_minutes}
                choices={ARCHIVE_CHOICES}
                none="never"
                label="Auto-archive"
                lock={canWrite ? undefined : "all"}
                onChange={(auto_archive_minutes) => p.setRun({ auto_archive_minutes })}
              />
            </Row>
            {p.detailsEnd}
          </PropGroup>

          <AgentRunGroup fold value={v.run} canWrite={canWrite} alwaysLocked={p.alwaysLocked} timeoutLock={p.timeoutLock} canTools={p.canTools} onChange={p.setRun} onToolsError={p.onToolsError} />
          {p.meta && <p className="tp-meta">{p.meta}</p>}
        </div>
        {p.sideMid}
        <div className="tsecs">{p.rightSecs}</div>
        {p.sideEnd}
      </div>
    </div>
  );
}

// GigText: the title and the description, shown as the gig reads (the description folded when
// long, "show more" opens it) with a pencil to edit. The panel saves the edit with Save; a form
// keeps it as typed (an empty one, a new gig, starts in the editor).
function GigText({ title, description, version, live, canWrite, users, titleLabel, titlePlaceholder, aliases, onDraft, onSave, attach, summary }: {
  summary?: ReactNode;
  version?: number;
  attach?: (file: File) => Promise<string>;
  title: string;
  description: string;
  live: boolean;
  canWrite: boolean;
  users: User[];
  titleLabel: string;
  titlePlaceholder: string;
  aliases?: string[];
  onDraft: (title: string, description: string) => void;
  onSave?: (changes: TextChanges, version?: number) => Promise<boolean | "conflict">;
}) {
  const [editing, setEditing] = useState(!live && !title.trim());
  // focus follows the switch the user made: into the title when they open the editor, back to the
  // pencil when they close it (not on the first render: the form puts focus where it starts)
  const touched = useRef(false);
  const pencil = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (touched.current && !editing) pencil.current?.focus();
  }, [editing]);
  const open = () => {
    touched.current = true;
    setEditing(true);
  };
  const shut = () => {
    touched.current = true;
    setEditing(false);
  };
  if (editing && canWrite) {
    return live ? (
      <TextForm title={title} description={description} version={version} users={users} attach={attach} onCancel={shut} onSave={(ch, v) => onSave?.(ch, v).then((r) => {
        if (r === true) shut();
        return r;
      }) ?? Promise.resolve(false)} />
    ) : (
      <div className="edit tp-edit">
        <input className="tp-title-input" value={title} onChange={(e) => onDraft(e.target.value, description)} required maxLength={250} placeholder={titlePlaceholder} aria-label={titleLabel} data-autofocus="" autoFocus={touched.current} />
        <MarkdownEditor value={description} onChange={(d) => onDraft(title, d)} users={users} attach={attach} minRows={6} aria-label="Description" placeholder="Description (Markdown) · @ to mention" />
        <div className="row end">
          <button type="button" className="button secondary small" onClick={shut} disabled={!title.trim()}>
            Done
          </button>
        </div>
      </div>
    );
  }
  return (
    <>
      <div className="tp-titlebar">
        <h2 className="panel-title">{title}</h2>
        {canWrite && (
          <button ref={pencil} type="button" className="icon-button" aria-label="Edit title and description" title="Edit title and description" onClick={open} data-autofocus={live ? undefined : ""}>
            <Icon name="pencil" />
          </button>
        )}
      </div>
      {aliases && aliases.length > 0 && <p className="muted small tp-aliases">formerly {aliases.join(", ")}</p>}
      {summary}
      <section className="tp-desc" aria-label="Description">
        {description ? (
          <Clamp label="description" maxRem={18}>
            <Markdown source={description} className="description" />
          </Clamp>
        ) : canWrite ? (
          <button type="button" className="tp-desc-empty" onClick={open}>
            Add a description…
          </button>
        ) : (
          <p className="muted tp-desc-empty">No description.</p>
        )}
      </section>
    </>
  );
}

// TextChanges: what the text editor changed, compared with the text it opened with (only those go out,
// so saving a title never puts back a description someone else rewrote meanwhile).
export type TextChanges = { title?: string; description_md?: string };

// TextForm: the panel's title and description editor (its own form). The text and version it opened
// with stay its base while it is open, even when the gig reloads underneath: a save goes onto that
// version, so a change someone made meanwhile is refused (412) rather than overwritten; after that
// refusal the next Save overwrites on purpose.
function TextForm({ title: t0, description: d0, version, users, attach, onCancel, onSave }: {
  attach?: (file: File) => Promise<string>;
  title: string;
  description: string;
  version?: number;
  users: User[];
  onCancel: () => void;
  onSave: (ch: TextChanges, version?: number) => Promise<boolean | "conflict">;
}) {
  const base = useRef({ title: t0, description: d0, version });
  const [force, setForce] = useState(false);
  const [title, setTitle] = useState(t0);
  const [description, setDescription] = useState(d0);
  const dirty = title !== base.current.title || description !== base.current.description;
  return (
    <form
      className="edit tp-edit"
      onSubmit={(e) => {
        e.preventDefault();
        void onSave(
          {
            ...(title !== base.current.title ? { title } : {}),
            ...(description !== base.current.description ? { description_md: description } : {}),
          },
          force ? undefined : base.current.version,
        ).then((r) => r === "conflict" && setForce(true));
      }}
      aria-label="Edit gig"
      data-dirty={dirty ? "" : undefined}
      onKeyDown={(e) => {
        // Esc with no changes closes the editor (not the panel); with changes the panel flashes them
        if (e.key === "Escape" && !dirty) {
          e.preventDefault();
          onCancel();
        }
      }}
    >
      <input className="tp-title-input" value={title} onChange={(e) => setTitle(e.target.value)} required maxLength={250} aria-label="Title" autoFocus />
      <MarkdownEditor
        value={description}
        onChange={setDescription}
        users={users}
        attach={attach}
        minRows={6}
        aria-label="Description (Markdown)"
        placeholder="Description (Markdown) · @ to mention"
        onKeyDown={(e) => {
          if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) {
            e.preventDefault();
            e.currentTarget.form?.requestSubmit();
          }
        }}
      />
      <div className="row end">
        <span className="muted small grow">{"Ctrl+Enter saves · Esc with no changes cancels"}</span>
        <button type="button" className="button secondary" onClick={onCancel} data-cancel="">
          Cancel
        </button>
        <button type="submit" className="button">
          Save
        </button>
      </div>
    </form>
  );
}
