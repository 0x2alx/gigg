import { describe, expect, it } from "vitest";
import { holdSwitch } from "./panelClose";

describe("holdSwitch: another gig asked for while the panel holds unsaved text", () => {
  const dirty = () => true;
  const clean = () => false;
  it("holds when another gig is asked for and a field is dirty", () => {
    expect(holdSwitch("GIG-1", "GIG-2", null, dirty)).toBe(true);
  });
  it("switches when nothing is dirty", () => {
    expect(holdSwitch("GIG-1", "GIG-2", null, clean)).toBe(false);
  });
  it("never holds the first gig or the same gig", () => {
    expect(holdSwitch(undefined, "GIG-2", null, dirty)).toBe(false);
    expect(holdSwitch("GIG-1", "GIG-1", null, dirty)).toBe(false);
  });
  it("a move of the gig on screen (new key) is not a switch", () => {
    expect(holdSwitch("GIG-1", "OPS-7", "OPS-7", dirty)).toBe(false);
  });
  it("asks keep only when it is a switch (keep flashes the field)", () => {
    let asked = 0;
    const keep = () => (asked++, true);
    holdSwitch("GIG-1", "GIG-1", null, keep);
    holdSwitch("GIG-1", "OPS-7", "OPS-7", keep);
    expect(asked).toBe(0);
    holdSwitch("GIG-1", "GIG-2", null, keep);
    expect(asked).toBe(1);
  });
});
