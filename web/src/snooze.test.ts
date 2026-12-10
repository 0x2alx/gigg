import { describe, expect, it } from "vitest";
import type { Snooze } from "./api";
import { active, nextExpiry, snoozeWhen, untilFor } from "./snooze";

const now = new Date(2026, 11, 10, 10, 16).getTime();
const s = (gig_id: number, until: number | null): Snooze => ({ gig_id, workspace_id: 1, project_id: 1, until, snoozed_at: now - 1000 });

describe("snooze", () => {
  it("turns a choice into a time", () => {
    expect(untilFor("1d", now)).toBe(now + 86_400_000);
    expect(untilFor("1w", now)).toBe(now + 7 * 86_400_000);
    expect(untilFor("change", now)).toBeNull();
  });
  it("holds until its time, or until something changes", () => {
    expect(active(s(1, now + 1), now)).toBe(true);
    expect(active(s(1, now), now)).toBe(false);
    expect(active(s(1, null), now)).toBe(true);
    expect(active(undefined, now)).toBe(false);
  });
  it("says until when", () => {
    expect(snoozeWhen(null, now)).toBe("until something changes");
    expect(snoozeWhen(now + 86_400_000, now)).toBe("until tomorrow 10:16");
    expect(snoozeWhen(now + 3_600_000, now)).toBe("until today 11:16");
    expect(snoozeWhen(now + 3 * 86_400_000, now)).toMatch(/^until \S.* 10:16$/);
  });
  it("finds the next timed snooze to end", () => {
    expect(nextExpiry([s(1, null), s(2, now + 50), s(3, now + 10), s(4, now - 5)], now)).toBe(now + 10);
    expect(nextExpiry([s(1, null)], now)).toBeNull();
  });
});
