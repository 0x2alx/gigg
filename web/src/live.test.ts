import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { backoff, boardReload, combine, countsChange, throttle, treeChange } from "./live";

describe("live helpers", () => {
  it("backs off from 5 s, doubling, capped at 5 min", () => {
    expect([1, 2, 3, 4].map(backoff)).toEqual([5000, 10000, 20000, 40000]);
    expect(backoff(20)).toBe(300000);
    expect(backoff(0)).toBe(5000);
  });
  it("combines stream states", () => {
    expect(combine([])).toBe("off");
    expect(combine(["off", "connecting"])).toBe("connecting");
    expect(combine(["off", "live", "connecting"])).toBe("live");
  });
  it("classifies actions", () => {
    expect(countsChange("gig.moved")).toBe(true);
    expect(countsChange("comment.created")).toBe(true);
    expect(countsChange("label.created")).toBe(false);
    expect(treeChange("project.created")).toBe(true);
    expect(treeChange("member.set")).toBe(true);
    expect(treeChange("gig.created")).toBe(false);
  });
});

describe("board reloads", () => {
  const inView = new Set([1, 2]);
  const ev = (action: string, project_id: number | null) => ({ action, project_id });
  it("reloads for a project in view, workspace-wide events and anything that reaches other cards", () => {
    expect(boardReload(ev("comment.created", 1), inView)).toBe(true);
    expect(boardReload(ev("label.updated", null), inView)).toBe(true);
    expect(boardReload(ev("gig.moved", 9), inView)).toBe(true); // may unblock a card in view
    expect(boardReload(ev("relation.added", 9), inView)).toBe(true);
    expect(boardReload(ev("status.updated", 9), inView)).toBe(true);
    expect(boardReload(ev("project.created", 9), inView)).toBe(true);
    expect(boardReload(ev("something.new", 9), inView)).toBe(true);
  });
  it("skips a gig's own comments, checklist, attachments and runs out of view", () => {
    for (const a of ["comment.created", "checklist.updated", "attachment.created", "run.progress", "run.finished"]) {
      expect(boardReload(ev(a, 9), inView)).toBe(false);
    }
  });
});

describe("throttle", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("a lone call runs at once, with no trailing run", () => {
    const fn = vi.fn();
    const t = throttle(fn, 2000);
    t.call();
    expect(fn).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(5000);
    expect(fn).toHaveBeenCalledTimes(1);
  });
  it("a burst gives one leading and one trailing run per window", () => {
    const fn = vi.fn();
    const t = throttle(fn, 2000);
    for (let i = 0; i < 10; i++) t.call();
    expect(fn).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(1999);
    expect(fn).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(1);
    expect(fn).toHaveBeenCalledTimes(2);
    vi.advanceTimersByTime(5000);
    expect(fn).toHaveBeenCalledTimes(2);
  });
  it("a steady stream runs once per window instead of waiting for a pause", () => {
    const fn = vi.fn();
    const t = throttle(fn, 2000);
    for (let ms = 0; ms < 10_000; ms += 300) {
      t.call();
      vi.advanceTimersByTime(300);
    }
    // calls every 300 ms for 10 s: the leading run at 0, then one at 2, 4, 6, 8 and 10 s
    expect(fn).toHaveBeenCalledTimes(6);
  });
  it("cancel drops the pending trailing run", () => {
    const fn = vi.fn();
    const t = throttle(fn, 2000);
    t.call();
    t.call();
    t.cancel();
    vi.advanceTimersByTime(5000);
    expect(fn).toHaveBeenCalledTimes(1);
  });
});
