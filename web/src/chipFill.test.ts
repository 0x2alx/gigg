import { describe, expect, it } from "vitest";
import { BUILTINS, DATA_COLORS, mix, ratio } from "./theme";

// The board's project chips are filled with their workspace colour (theme.css, .bf-proj): 14% off,
// 24% included, 34% on, mixed into the surface. The theme's own text colour must stay readable (WCAG AA)
// on each fill, in every built-in theme and for every data colour a workspace gets by default.
describe("project chip fill", () => {
  for (const t of BUILTINS) {
    it(`keeps text readable in ${t.id}`, () => {
      const low: string[] = [];
      for (const c of DATA_COLORS)
        for (const share of [0.14, 0.24, 0.34]) {
          const r = ratio(t.text, mix(t.surface, c, share));
          if (r < 4.5) low.push(`${c} at ${share}: ${r.toFixed(2)}`);
        }
      expect(low).toEqual([]);
    });
  }
});
