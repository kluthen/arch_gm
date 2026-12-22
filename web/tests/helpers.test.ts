// The UI's one helper each: seconds into days, hours and minutes, a box by
// its id and its label, a site's label, the "acknowledged" test.
import { describe, expect, it } from "vitest";
import { isAcknowledged, isUnacknowledged } from "../src/acknowledge";
import { boxLabel, boxOf } from "../src/boxes";
import { siteLabel } from "../src/hardware";
import { dayParts } from "../src/time";

describe("dayParts", () => {
  it("splits seconds into days, hours, minutes and seconds, rounded down", () => {
    expect(dayParts(2 * 86_400 + 6 * 3600 + 18 * 60 + 5.9)).toEqual({ d: 2, h: 6, m: 18, s: 5 });
    expect(dayParts(59)).toEqual({ d: 0, h: 0, m: 0, s: 59 });
    expect(dayParts(0)).toEqual({ d: 0, h: 0, m: 0, s: 0 });
  });
});

describe("boxOf and boxLabel", () => {
  const view = {
    boxes: [
      { id: "web", label: "Web server" },
      { id: "db", label: "Database" },
    ],
  };

  it("finds a box by its id and words it by its label", () => {
    expect(boxOf(view, "db")?.label).toBe("Database");
    expect(boxLabel(view, "web")).toBe("Web server");
  });

  it("falls back to the id, or to nothing, for an unknown box or no view", () => {
    expect(boxOf(view, "nope")).toBeUndefined();
    expect(boxLabel(view, "nope")).toBe("nope");
    expect(boxOf(null, "web")).toBeUndefined();
    expect(boxLabel(null, "web")).toBe("web");
  });

  it("follows a box added to the same list", () => {
    const grown = { boxes: [{ id: "a", label: "A" }] };
    expect(boxOf(grown, "b")).toBeUndefined();
    grown.boxes.push({ id: "b", label: "B" });
    expect(boxLabel(grown, "b")).toBe("B");
  });

  // @test-link [[rule_ui_holds_no_rule]]
  it("sees a new list of the same length, as the store replaces the whole state on each read", () => {
    const before = { boxes: [{ id: "a", label: "A" }] };
    expect(boxLabel(before, "a")).toBe("A");
    const after = { boxes: [{ id: "b", label: "B" }] };
    expect(boxOf(after, "a")).toBeUndefined();
    expect(boxLabel(after, "b")).toBe("B");
  });
});

describe("siteLabel", () => {
  it("is the site's label, or its id when the view does not hold it", () => {
    const state = { sites: [{ id: "hq", label: "The office" }] } as never;
    expect(siteLabel(state, "hq")).toBe("The office");
    expect(siteLabel(state, "dc")).toBe("dc");
    expect(siteLabel(null, "dc")).toBe("dc");
  });
});

describe("the acknowledged test", () => {
  it("tells a firing alert nobody has acknowledged", () => {
    expect(isUnacknowledged({ state: "firing", acknowledged: false })).toBe(true);
    expect(isUnacknowledged({ state: "firing", acknowledged: true })).toBe(false);
    expect(isUnacknowledged({ state: "resolved", acknowledged: false })).toBe(false);
  });

  it("tells an acknowledged one by its state or by the firing flag", () => {
    expect(isAcknowledged({ state: "acknowledged", acknowledged: false })).toBe(true);
    expect(isAcknowledged({ state: "firing", acknowledged: true })).toBe(true);
    expect(isAcknowledged({ state: "firing", acknowledged: false })).toBe(false);
  });
});
