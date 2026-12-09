// The data components (ui_common.css 4.6, 4.7, 4.8, 4.10): their states,
// "no data" never drawn or written as a zero, and an accessible name and
// role on each (the axe checks run where the screens place them).
// @test-link [[rule_no_data_never_looks_like_zero]]
// @test-link [[rule_gauge_shows_last_and_band]]
// @test-link [[rule_ui_accessibility]]
import { mount, type VueWrapper } from "@vue/test-utils";
import { describe, expect, it } from "vitest";
import Gauge, { gaugeSentence, type GaugeReading } from "../src/components/Gauge.vue";
import Progress from "../src/components/Progress.vue";
import ShareBar from "../src/components/ShareBar.vue";
import Stat from "../src/components/Stat.vue";

const reading = (last: number | null, min = last, max = last, extra = {}): GaugeReading => ({
  last,
  min,
  max,
  samples: 60,
  nodata_minutes: 0,
  ...extra,
});

/** The accessible name an aria-labelledby list gives. */
function labelledName(wrapper: VueWrapper, el: Element): string {
  return (el.getAttribute("aria-labelledby") ?? "")
    .split(" ")
    .map((id) => wrapper.find(`[id="${id}"]`).text())
    .join(" ");
}

describe("Gauge", () => {
  it("shows the last value and the frame's min-max band", () => {
    const w = mount(Gauge, { props: { label: "CPU", reading: reading(23, 18, 31) } });
    expect(w.find(".gauge-value").text()).toBe("23%");
    expect(w.find(".gauge-fill").attributes("style")).toContain("width: 23%");
    const whisker = w.find(".gauge-whisker").attributes("style");
    expect(whisker).toContain("left: 18%");
    expect(whisker).toContain("width: 13%");
    expect(w.attributes("data-state")).toBeUndefined();
  });

  it("keeps a spike inside the span in its band though the last value is low", () => {
    const w = mount(Gauge, { props: { label: "CPU", reading: reading(4, 2, 97) } });
    expect(w.find(".gauge-value").text()).toBe("4%");
    expect(w.find(".gauge-whisker").attributes("style")).toContain("width: 95%");
    expect(w.attributes("aria-label")).toBe("CPU 4%, range 2 to 97%");
  });

  it("draws equal min and max as a single tick", () => {
    const w = mount(Gauge, { props: { label: "MEM", reading: reading(41) } });
    expect(w.find(".gauge-whisker").attributes("style")).toContain("width: 0%");
  });

  it("never shows no data as 0%: its own words, a hatched track, no fill or whisker", () => {
    const zero = mount(Gauge, { props: { label: "CPU", reading: reading(0) } });
    const none = mount(Gauge, { props: { label: "CPU", reading: reading(null) } });
    expect(zero.find(".gauge-value").text()).toBe("0%");
    expect(zero.attributes("data-state")).toBeUndefined();
    expect(zero.find(".gauge-fill").exists()).toBe(true);
    expect(none.find(".gauge-value").text()).toBe("⊘ no data");
    expect(none.attributes("data-state")).toBe("nodata");
    expect(none.find(".gauge-fill").exists()).toBe(false);
    expect(none.find(".gauge-whisker").exists()).toBe(false);
    expect(zero.attributes("aria-label")).toBe("CPU 0%, range 0 to 0%");
    expect(none.attributes("aria-label")).toBe("CPU no data");
    expect(mount(Gauge, { props: { label: "CPU", reading: null } }).text()).toBe("CPU⊘ no data");
  });

  it("marks an alert with its glyph, and lets no data win", () => {
    const firing = mount(Gauge, {
      props: { label: "CPU", reading: reading(92), alert: "firing" as const },
    });
    expect(firing.attributes("data-state")).toBe("alert");
    expect(firing.find(".gauge-value").text()).toBe("▲ 92%");
    const acked = mount(Gauge, {
      props: { label: "CPU", reading: reading(92), alert: "acknowledged" as const },
    });
    expect(acked.find(".gauge-value").text()).toBe("△ 92%");
    const blank = mount(Gauge, {
      props: { label: "CPU", reading: reading(null), alert: "firing" as const, nodataAlert: true },
    });
    expect(blank.attributes("data-state")).toBe("nodata");
    expect(blank.attributes("data-alert")).toBe("true");
    expect(blank.find(".gauge-value").text()).toBe("⊘ no data");
  });

  it("marks a gap in the span and holds it through frames with no new sample", async () => {
    const w = mount(Gauge, {
      props: { label: "CPU", reading: reading(23, 18, 31, { nodata_minutes: 3 }) },
    });
    expect(w.attributes("data-gap")).toBe("true");
    expect(w.attributes("aria-label")).toBe("CPU 23%, range 18 to 31%, with minutes of no data");
    await w.setProps({ reading: reading(23, 18, 31, { samples: 0 }) });
    expect(w.attributes("data-gap")).toBe("true");
    await w.setProps({ reading: reading(25, 25, 25, { samples: 1 }) });
    expect(w.attributes("data-gap")).toBeUndefined();
    await w.setProps({ reading: reading(null, null, null, { nodata_minutes: 1 }) });
    expect(w.attributes("data-gap")).toBeUndefined();
  });

  it("marks data not current, and says so in its name", () => {
    const w = mount(Gauge, { props: { label: "CPU", reading: reading(23, 18, 31), stale: true } });
    expect(w.attributes("data-stale")).toBe("true");
    expect(w.attributes("aria-label")).toBe("Last known CPU 23%, range 18 to 31%");
    expect(gaugeSentence("CPU", reading(null), { stale: true })).toBe("Last known CPU no data");
  });

  it("has a role and an accessible name, its parts hidden", () => {
    const w = mount(Gauge, { props: { label: "MEM", reading: reading(41) } });
    expect(w.attributes("role")).toBe("img");
    expect(w.attributes("aria-label")).toBe("MEM 41%, range 41 to 41%");
    for (const part of w.findAll(".gauge > *")) {
      expect(part.attributes("aria-hidden")).toBe("true");
    }
  });
});

describe("Stat", () => {
  it("reads as its label, value and sub-line, in a named group", () => {
    const w = mount(Stat, { props: { label: "Cash", value: "$800.00", sub: "overdraft $0.00" } });
    expect(w.attributes("role")).toBe("group");
    expect(labelledName(w, w.element)).toBe("Cash $800.00 overdraft $0.00");
    expect(w.find(".stat-value").text()).toBe("$800.00");
  });

  it("takes a term in its label slot", () => {
    const w = mount(Stat, {
      props: { value: "11" },
      slots: { label: '<button type="button" class="term">Customers</button>' },
    });
    expect(w.find(".stat-label button.term").text()).toBe("Customers");
    expect(labelledName(w, w.element)).toBe("Customers 11");
    expect(w.find(".stat-sub").exists()).toBe(false);
  });

  it("never writes no data as a zero", () => {
    const zero = mount(Stat, { props: { label: "Customers", value: "0" } });
    const none = mount(Stat, { props: { label: "Customers", value: null } });
    expect(zero.find(".stat-value").text()).toBe("0");
    expect(zero.attributes("data-state")).toBeUndefined();
    expect(none.find(".stat-value").text()).toBe("⊘ no data");
    expect(none.attributes("data-state")).toBe("nodata");
  });

  it("marks data not current: the label gains ' · last known'", () => {
    const w = mount(Stat, { props: { label: "Cash", value: "$800.00", stale: true } });
    expect(w.attributes("data-stale")).toBe("true");
    expect(w.find(".stat-label").text()).toBe("Cash · last known");
  });

  it("draws the result's large figure", () => {
    const w = mount(Stat, {
      props: { label: "Lowest cash reached", value: "$800.00", large: true },
    });
    expect(w.classes()).toContain("stat-lg");
  });
});

describe("Progress", () => {
  it("fills with the share of game time elapsed, named and valued", () => {
    const w = mount(Progress, {
      props: {
        from: 100,
        to: 160,
        at: 130,
        label: "Restarting App server",
        valueText: "Up at 10:42:30 UTC",
      },
    });
    expect(w.attributes("role")).toBe("progressbar");
    expect(w.attributes("aria-label")).toBe("Restarting App server");
    expect(w.attributes("aria-valuetext")).toBe("Up at 10:42:30 UTC");
    expect(w.attributes("aria-valuenow")).toBe("50");
    expect(w.find(".progress-fill").attributes("style")).toContain("width: 50%");
    expect(w.classes()).not.toContain("progress-neutral");
  });

  it("stays within its track and moves only with game time", async () => {
    const w = mount(Progress, { props: { from: 100, to: 160, at: 90, label: "Resizing" } });
    expect(w.find(".progress-fill").attributes("style")).toContain("width: 0%");
    await w.setProps({ at: 200 });
    expect(w.find(".progress-fill").attributes("style")).toContain("width: 100%");
    await w.setProps({ from: 5, to: 5, at: 5 });
    expect(w.attributes("aria-valuenow")).toBe("100");
  });

  it("draws the clock's neutral game progress", () => {
    const w = mount(Progress, {
      props: { from: 0, to: 10, at: 4, label: "Game progress", neutral: true },
    });
    expect(w.classes()).toContain("progress-neutral");
  });
});

describe("ShareBar", () => {
  const parts = [
    { key: "app", amount: "15.00", selected: true },
    { key: "db", amount: "25.00" },
    { key: "expenses", amount: "40.00" },
  ];

  it("sizes each part by its own amount as the CSS reads it, the selected one marked", () => {
    const w = mount(ShareBar, { props: { parts } });
    const segments = w.findAll("i");
    expect(segments.map((s) => s.attributes("style"))).toEqual([
      "flex-grow: 15;",
      "flex-grow: 25;",
      "flex-grow: 40;",
    ]);
    expect(segments.map((s) => s.attributes("data-selected"))).toEqual([
      "true",
      undefined,
      undefined,
    ]);
  });

  it("is hidden from assistive technology: the share's words say it", () => {
    const w = mount(ShareBar, { props: { parts } });
    expect(w.attributes("aria-hidden")).toBe("true");
  });
});
