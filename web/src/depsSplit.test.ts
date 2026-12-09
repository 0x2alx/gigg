import { describe, expect, it } from "vitest";
import { linkedIds, splitRelations } from "./GigSections";
import type { Relation } from "./api";

const rel = (r: Partial<Relation>): Relation =>
  ({ from_gig_id: 0, from_key: "", to_gig_id: 0, to_key: "", kind: "blocks", open: false, title: "", status_name: "", status_category: "todo", workspace_id: 0, created_at: 1, ...r }) as Relation;

describe("dependencies split by direction", () => {
  it("a hidden blocker is blocked_by, with nothing of the other gig but open", () => {
    const g = splitRelations(7, [rel({ to_gig_id: 7, to_key: "GIG-7", hidden: true, open: true })]);
    expect(g.blocked_by).toHaveLength(1);
    expect(g.blocked_by[0]).toMatchObject({ other: 0, key: "", title: "", hidden: true, open: true, dir: "blocked_by" });
    expect(g.blocks).toHaveLength(0);
  });

  it("a hidden gig this one blocks, and a visible one of another workspace", () => {
    const g = splitRelations(7, [
      rel({ from_gig_id: 7, from_key: "GIG-7", hidden: true }),
      rel({ from_gig_id: 7, from_key: "GIG-7", to_gig_id: 9, to_key: "OPS-1", title: "there", workspace_id: 3 }),
    ]);
    expect(g.blocks.map((d) => [d.other, d.hidden ?? false, d.ws])).toEqual([
      [0, true, 0],
      [9, false, 3],
    ]);
    // the picker leaves out the visible one; a hidden one's 0 matches no gig
    expect([...linkedIds(g)]).toEqual([0, 9]);
  });
});
