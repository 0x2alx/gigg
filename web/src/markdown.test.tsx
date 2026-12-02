import { afterEach, describe, expect, it, vi } from "vitest";
import { useState } from "react";
import { renderToString } from "react-dom/server";
import type { User } from "./api";
import { setMentionUsers, useMarkdownHTML } from "./markdown";
import { mdit } from "./mdit";

// no DOM here: DOMPurify has nothing to sanitise with, so it passes the HTML through
vi.mock("dompurify", () => ({ default: { addHook: () => undefined, sanitize: (html: string) => html } }));

// One component re-rendering in place (a state update during render re-runs it with its hooks kept),
// so the memo is what decides whether the Markdown is rendered again. Each step may swap the known users first.
function Steps({ steps }: { steps: { source: string; users?: User[] }[] }) {
  const [i, setI] = useState(0);
  const users = steps[i]!.users;
  if (users) setMentionUsers(users);
  useMarkdownHTML(steps[i]!.source);
  if (i < steps.length - 1) setI(i + 1);
  return null;
}

const user = (id: number, username: string) => ({ id, username, display_name: username, color: "" }) as unknown as User;

describe("rendered Markdown is memoised", () => {
  afterEach(() => vi.restoreAllMocks());

  it("renders once for the same text, again when the text changes", () => {
    const spy = vi.spyOn(mdit, "render");
    renderToString(<Steps steps={[{ source: "**a**" }, { source: "**a**" }, { source: "**a**" }]} />);
    expect(spy).toHaveBeenCalledTimes(1);
    spy.mockClear();
    renderToString(<Steps steps={[{ source: "**a**" }, { source: "**a**" }, { source: "**b**" }]} />);
    expect(spy).toHaveBeenCalledTimes(2);
  });

  it("renders again when the known users change (mention pills)", () => {
    const spy = vi.spyOn(mdit, "render");
    const first = [user(1, "ada")];
    renderToString(
      <Steps steps={[{ source: "hi @bob", users: first }, { source: "hi @bob", users: first }, { source: "hi @bob", users: [user(2, "bob")] }]} />,
    );
    expect(spy).toHaveBeenCalledTimes(2);
  });
});
