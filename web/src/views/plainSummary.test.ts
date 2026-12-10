import { describe, expect, it } from "vitest";
import { plainSummary } from "./viewsApi";

describe("plainSummary", () => {
  it("joins lines and list items, drops the common marks", () => {
    expect(plainSummary("Built the **API**; `ui` left.\n\n- review the copy\n* check _phones_\n1. ship\n## Next\n> quoted")).toBe(
      "Built the API; ui left. · review the copy · check phones · ship · Next · quoted",
    );
  });
  it("keeps plain text as is", () => expect(plainSummary("Waiting for review.")).toBe("Waiting for review."));
});
