import { useEffect, useState } from "react";
import { Link } from "wouter";
import { api, ApiError, fmtTime, type InboxItem } from "./api";
import { useApp } from "./App";
import { Markdown } from "./markdown";
import { Avatar, PriorityBadge, StatusBadge } from "./ui";
import { HelpButton } from "./help";
import { Icon } from "./icons";
import { STATE_ICON, askVerb, cardState } from "./cardState";
import { fromHere } from "./views/viewsApi";

// INBOX_REFRESH: the page marked items read or unread; the app bar's envelope reloads its count.
export const INBOX_REFRESH = "gigg:inbox";

// Everything waiting for a human, across the workspaces in reach, with the latest question. Each user
// marks items read for themselves; the server makes an item unread again when something new arrives.
export function InboxPage() {
  const { users, refresh } = useApp();
  const [items, setItems] = useState<InboxItem[] | null>(null);
  const [err, setErr] = useState("");
  const unread = items?.filter((it) => !it.read).length ?? 0;
  // mark: optimistic, put back on failure
  const mark = (ids: number[], read: boolean) => {
    const before = items;
    setItems((cur) => cur?.map((it) => (ids.includes(it.gig.id) ? { ...it, read } : it)) ?? cur);
    api.inboxRead(ids, read).then(
      () => window.dispatchEvent(new Event(INBOX_REFRESH)),
      (e: unknown) => {
        setItems(before);
        setErr(e instanceof ApiError ? e.message : "Couldn't save that.");
      },
    );
  };
  useEffect(() => {
    api
      .inbox()
      .then((r) => {
        setItems(r.items);
        refresh();
      })
      .catch((e: unknown) => setErr(e instanceof ApiError ? e.message : "Couldn't load the inbox."));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  return (
    <div className="inbox">
      <header className="page-head">
        <div>
          <h1>
            Inbox
            {unread > 0 && <span className="count count-alert big" aria-label={`${unread} unread`}>{unread}</span>}
            <HelpButton topic="inbox" label="Help: inbox and notifications" />
          </h1>
          <p className="muted small">Gigs waiting for a person, the one changed longest ago first.</p>
        </div>
        {items && items.length > 0 && (
          <button
            type="button"
            className="button secondary small"
            disabled={unread === 0}
            onClick={() => mark(items.filter((it) => !it.read).map((it) => it.gig.id), true)}
          >
            ✓ Mark all read
          </button>
        )}
      </header>
      {err && <p className="danger">{err}</p>}
      {items && items.length === 0 && <p className="muted">Nothing is waiting for you.</p>}
      {items?.map((it) => {
        const asker = it.question ? users.get(it.question.author_id) : undefined;
        const state = cardState({ ...it.gig, question: it.question }); // the badge its board card has
        return (
          <article key={it.gig.id} className={"card inbox-item" + (it.read ? " read" : " unread")}>
            <div className="inbox-head">
              <div className="inbox-line">
                {/* the dot keeps its place on read rows, so the keys line up */}
                <span className={"notif-dot inbox-dot" + (it.read ? " off" : "")} {...(it.read ? { "aria-hidden": true } : { "aria-label": "unread" })} />
                <Link
                  href={`/board/p/${it.gig.project_id}/g/${it.gig.key}`}
                  state={fromHere().state}
                  className="inbox-title"
                  onClick={() => {
                    if (!it.read) mark([it.gig.id], true);
                  }}
                >
                  <span className="inbox-key">{it.gig.key}</span> {it.gig.title}
                </Link>
                <button
                  type="button"
                  className="button secondary small inbox-mark"
                  aria-label={`Mark ${it.gig.key} ${it.read ? "unread" : "read"}`}
                  onClick={() => mark([it.gig.id], !it.read)}
                >
                  {it.read ? "Mark unread" : "Mark read"}
                </button>
              </div>
              <div className="chips">
                <span className="pill pill-ws">{it.workspace}</span>
                <span className="pill pill-muted">{it.project}</span>
                <StatusBadge name={it.gig.status_name} category={it.gig.status_category} />
                {state && (
                  <span className={"run-badge run-" + state.kind} data-tip={state.tip}>
                    <Icon name={STATE_ICON[state.kind]} />
                    {state.label}
                  </span>
                )}
                <PriorityBadge priority={it.gig.priority} />
                <span className="muted small">{fmtTime(it.gig.updated_at)}</span>
              </div>
            </div>
            {!!it.gig.summary_md && (
              <div className="inbox-summary" aria-label="Summary">
                <span className="inbox-summary-label">Summary</span>
                <Markdown source={it.gig.summary_md} />
              </div>
            )}
            {it.question && !it.question.deleted && (
              <div className="question">
                <div className="comment-head">
                  {asker && <Avatar user={asker} />}
                  <strong>{asker ? asker.display_name || asker.username : it.question.author_username}</strong> <span className="muted small">{askVerb(it.question.kind)}</span>
                </div>
                <Markdown source={it.question.body_md} />
              </div>
            )}
          </article>
        );
      })}
    </div>
  );
}
