import { describe, expect, it } from "vitest";
import { helpPage, type HelpTopic } from "./help";

const TOPICS: HelpTopic[] = ["board", "gigs", "agents", "recurring", "dashboard", "inbox", "views", "themes", "profile", "admin", "errands", "metrics", "attachments", "import-export"];

describe("help pages", () => {
  it("every section has its guide page, titled by its first heading, without screenshots or file links", () => {
    for (const t of TOPICS) {
      const p = helpPage(t);
      expect(p.title, t).not.toBe("Help");
      expect(p.body.length, t).toBeGreaterThan(200);
      const prose = p.body.replace(/`[^`\n]*`/g, ""); // `code` may show Markdown examples
      expect(prose, t).not.toMatch(/!\[[^\]]*\]\(/);
      expect(prose, t).not.toMatch(/\]\((?!https?:)[^)]*\.md\)/);
    }
  });

  it("keeps a link inside `code` as written: it is an example to copy", () => {
    expect(helpPage("attachments").body).toContain("`[label](/api/v1/attachments/<id>/file)`");
  });
});
