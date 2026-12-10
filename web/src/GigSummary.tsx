// GigSummary: the gig panel's Summary, a short, current "where it's at" that whoever works on the gig
// keeps up to date (people and agents). It sits above the description, says who set it and when, and
// is marked when a comment came after it. Edited in place; an empty save clears it.
import { useState } from "react";
import { api, fmtTime, type Gig, type User } from "./api";
import { Markdown } from "./markdown";
import { Icon } from "./icons";
import { relTime } from "./views/viewsApi";

export const SUMMARY_MAX = 1500; // the server's limit, in characters

export function GigSummary({ gig, canEdit, users, latestCommentAt, onSaved }: {
  gig: Gig;
  canEdit: boolean;
  users: Map<number, User>;
  latestCommentAt: number | null; // the newest comment, report or question
  onSaved: (p: Promise<Gig>) => Promise<boolean>;
}) {
  const [draft, setDraft] = useState<string | null>(null); // open while editing
  const text = gig.summary_md ?? "";
  if (draft !== null) {
    const save = () => onSaved(api.setSummary(gig.id, draft)).then((ok) => ok && setDraft(null));
    const left = SUMMARY_MAX - [...draft].length;
    return (
      <section className="tp-summary editing" aria-label="Summary">
        <div className="tp-summary-head">
          <Icon name="list" /> Summary
        </div>
        <textarea
          aria-label="Summary"
          value={draft}
          rows={5}
          maxLength={SUMMARY_MAX}
          autoFocus
          placeholder="Where it stands: what was done, what's left, what needs someone (Markdown)"
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Escape") {
              e.stopPropagation();
              setDraft(null);
            } else if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) save();
          }}
        />
        <div className="tp-summary-actions">
          <span className={"muted small" + (left < 100 ? " tp-summary-low" : "")} aria-live="polite">
            {left} left
          </span>
          <button type="button" className="button secondary small" onClick={() => setDraft(null)}>
            Cancel
          </button>
          <button type="button" className="button small" onClick={save}>
            {draft.trim() ? "Save" : text ? "Clear" : "Save"}
          </button>
        </div>
      </section>
    );
  }
  if (!text) {
    return canEdit ? (
      <button type="button" className="tp-summary-empty" onClick={() => setDraft("")}>
        <Icon name="list" /> Add a summary…
      </button>
    ) : null;
  }
  const by = gig.summary_by ? users.get(gig.summary_by) : undefined;
  const stale = latestCommentAt !== null && !!gig.summary_at && latestCommentAt > gig.summary_at;
  return (
    <section className="tp-summary" aria-label="Summary">
      <div className="tp-summary-head">
        <Icon name="list" /> Summary
        {gig.summary_at && (
          <span className="muted small" title={fmtTime(gig.summary_at)}>
            {by ? (by.display_name || by.username) + ", " : ""}
            {relTime(gig.summary_at)}
          </span>
        )}
        {stale && (
          <span className="tp-summary-stale small" data-tip="A comment came after this summary: it may be behind">
            older than the latest comment
          </span>
        )}
        {canEdit && (
          <button type="button" className="icon-button" aria-label="Edit summary" title="Edit summary" onClick={() => setDraft(text)}>
            <Icon name="pencil" />
          </button>
        )}
      </div>
      <Markdown source={text} className="description" />
    </section>
  );
}
