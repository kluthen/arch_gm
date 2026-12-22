// The data components (ui_common.css 4.6, 4.7, 4.8, 4.10): their states,
// "no data" never drawn or written as a zero, and an accessible name and
// role on each (the axe checks run where the screens place them).
import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { describe, expect, it, vi } from "vitest";
import type { HistorySample } from "../src/api/client";
import DataTable from "../src/components/DataTable.vue";
import Gauge, { gaugeSentence, type GaugeReading } from "../src/components/Gauge.vue";
import HistoryChart, { type HistoryRead } from "../src/components/HistoryChart.vue";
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
  // @test-link [[rule_gauge_shows_last_and_band]]
  it("shows the last value and the frame's min-max band", () => {
    const w = mount(Gauge, { props: { label: "CPU", reading: reading(23, 18, 31) } });
    expect(w.find(".gauge-value").text()).toBe("23%");
    expect(w.find(".gauge-fill").attributes("style")).toContain("width: 23%");
    const whisker = w.find(".gauge-whisker").attributes("style");
    expect(whisker).toContain("left: 18%");
    expect(whisker).toContain("width: 13%");
    expect(w.attributes("data-state")).toBeUndefined();
  });

  // @test-link [[rule_gauge_shows_last_and_band]]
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

  // @test-link [[rule_no_data_never_looks_like_zero]]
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

  // @test-link [[rule_ui_accessibility]]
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

// ---- The history chart ------------------------------------------------------

const MINUTE = 60_000;
const at = (ms: number) => new Date(ms).toISOString().replace(".000Z", "Z");

/** Minute samples from an instant, one per value. */
function samples(from: string, values: readonly (number | string | null)[]): HistorySample[] {
  const t = Date.parse(from);
  return values.map((value, i) => ({ time: at(t + i * MINUTE), value }));
}

/** A reader over a fixed series: the samples at or after from, and the calls made. */
function reader(all: () => HistorySample[]) {
  const read = vi.fn<HistoryRead>((from) =>
    Promise.resolve(all().filter((s) => Date.parse(s.time) >= Date.parse(from))),
  );
  return read;
}

// The design's Lone minute case: 09:30 to 10:30, no data from 10:05 to
// 10:09 and from 10:11 to 10:16, one valued minute at 10:10.
const loneValues: (number | null)[] = Array.from({ length: 61 }, (_, i) => {
  if ((i >= 35 && i <= 39) || (i >= 41 && i <= 46)) return null;
  if (i === 12) return 16;
  if (i === 25) return 27;
  if (i === 60) return 21;
  return 20;
});

async function chart(props: Record<string, unknown>, all: HistorySample[]) {
  const read = reader(() => all);
  const w = mount(HistoryChart, {
    props: {
      caption: "CPU utilisation",
      subject: "CPU utilisation",
      kind: "percent",
      clock: "2027-01-11T10:30:40Z",
      start: "2027-01-04T00:00:00Z",
      read,
      range: "1h",
      ...props,
    },
    attachTo: document.body,
  });
  await flushPromises();
  return { w, read };
}

describe("HistoryChart", () => {
  it("draws a gap as a gap and a lone minute as a point, and says so", async () => {
    const { w, read } = await chart({}, samples("2027-01-11T09:30:00Z", loneValues));
    expect(read).toHaveBeenCalledWith("2027-01-11T09:30:00Z");
    expect(w.findAll("rect.chart-gap")).toHaveLength(2);
    expect(w.findAll("circle.chart-point")).toHaveLength(1);
    expect(w.find("path.chart-line").attributes("d")).toMatch(/^M.*M.*M/);
    expect(w.find(".chart-summary").text()).toBe(
      "Last 1 h to 10:30:00 UTC: min 16%, max 27%, last 21%. " +
        "No data from 10:11:00 UTC to 10:16:00 UTC. No data from 10:05:00 UTC to 10:09:00 UTC.",
    );
    const labels = w.findAll("text.chart-axis-label").map((t) => t.text());
    expect(labels).toEqual(["100%", "0%", "09:30:00 UTC", "10:30:00 UTC"]);
    w.unmount();
  });

  // @test-link [[rule_no_data_never_looks_like_zero]]
  it("never draws no data as zero: a run of zeros is a line, a run of nulls a gap", async () => {
    const zeros = await chart({}, samples("2027-01-11T09:30:00Z", Array(61).fill(0)));
    expect(zeros.w.findAll("rect.chart-gap")).toHaveLength(0);
    expect(zeros.w.find(".chart-summary").text()).toContain("min 0%, max 0%, last 0%.");
    const nulls = await chart({}, samples("2027-01-11T09:30:00Z", Array(61).fill(null)));
    expect(nulls.w.findAll("rect.chart-gap")).toHaveLength(1);
    expect(nulls.w.find("path.chart-line").attributes("d")).toBe("");
    expect(nulls.w.find(".chart-summary").text()).toBe(
      "Last 1 h to 10:30:00 UTC: min no data, max no data, last no data. " +
        "No data from 09:30:00 UTC to 10:30:00 UTC.",
    );
    zeros.w.unmount();
    nulls.w.unmount();
  });

  // @test-link [[rule_ui_accessibility]]
  it("is a named slider described by its summary, moved by keys", async () => {
    const { w } = await chart({}, samples("2027-01-11T09:30:00Z", loneValues));
    const plot = w.find("svg.chart");
    expect(plot.attributes("role")).toBe("slider");
    expect(plot.attributes("tabindex")).toBe("0");
    const caption = w.find(`[id="${plot.attributes("aria-labelledby")}"]`);
    expect(caption.text()).toBe("CPU utilisation");
    const summary = w.find(`[id="${plot.attributes("aria-describedby")}"]`);
    expect(summary.classes()).toContain("chart-summary");

    await plot.trigger("focus");
    expect(w.find('[data-part="readout"]').text()).toBe("10:30:00 UTC · 21%");
    expect(plot.attributes("aria-valuetext")).toBe("10:30:00 UTC · 21%");
    await plot.trigger("keydown", { key: "ArrowLeft" });
    await plot.trigger("keydown", { key: "ArrowLeft" });
    await plot.trigger("keydown", { key: "ArrowLeft" });
    await plot.trigger("keydown", { key: "ArrowLeft" });
    await plot.trigger("keydown", { key: "ArrowLeft" });
    await plot.trigger("keydown", { key: "ArrowLeft" });
    expect(plot.attributes("aria-valuetext")).toBe("10:24:00 UTC · 20%");
    await plot.trigger("keydown", { key: "ArrowLeft" });
    expect(plot.attributes("aria-valuetext")).toBe("10:23:00 UTC · 20%");
    await plot.trigger("keydown", { key: "Home" });
    expect(plot.attributes("aria-valuetext")).toBe("09:30:00 UTC · 20%");
    await plot.trigger("keydown", { key: "ArrowRight", shiftKey: true });
    expect(plot.attributes("aria-valuetext")).toBe("10:30:00 UTC · 21%");
    await plot.trigger("keydown", { key: "Home" });
    await plot.trigger("keydown", { key: "ArrowRight", shiftKey: false });
    expect(plot.attributes("aria-valuenow")).toBe("1");
    for (let i = 0; i < 35; i++) await plot.trigger("keydown", { key: "ArrowRight" });
    expect(plot.attributes("aria-valuetext")).toBe("10:06:00 UTC · no data");
    await plot.trigger("keydown", { key: "End" });
    expect(plot.attributes("aria-valuenow")).toBe("60");
    await plot.trigger("blur");
    expect(w.find('[data-part="readout"]').exists()).toBe(false);
    w.unmount();
  });

  it("has a range toolbar, one tab stop, 24 h by default, that re-reads its range", async () => {
    const all = samples("2027-01-10T10:30:00Z", Array(1441).fill(50));
    const { w, read } = await chart({ range: undefined }, all);
    const toolbar = w.find('[role="toolbar"]');
    expect(toolbar.attributes("aria-label")).toBe("Range for CPU utilisation");
    const options = toolbar.findAll("button");
    expect(options.map((o) => o.text())).toEqual(["1 h", "6 h", "24 h", "14 d"]);
    expect(options.map((o) => o.attributes("aria-pressed"))).toEqual([
      "false",
      "false",
      "true",
      "false",
    ]);
    expect(options.map((o) => o.attributes("tabindex"))).toEqual(["-1", "-1", "0", "-1"]);
    expect(read).toHaveBeenLastCalledWith("2027-01-10T10:30:00Z");
    await options[2]?.trigger("keydown", { key: "ArrowRight" });
    expect(document.activeElement?.textContent?.trim()).toBe("14 d");
    await options[0]?.trigger("click");
    await flushPromises();
    expect(read).toHaveBeenLastCalledWith("2027-01-11T09:30:00Z");
    expect(w.find(".chart-summary").text()).toMatch(/^Last 1 h to 10:30:00 UTC/);
    w.unmount();
  });

  it("keeps a 25-minute gap visible over 14 days, with dates on its x axis", async () => {
    const values: (number | null)[] = Array.from({ length: 20_161 }, (_, i) => (i % 50) + 10);
    for (let i = 9_000; i < 9_025; i++) values[i] = null;
    const started = performance.now();
    const { w } = await chart(
      { range: "14d", start: "2026-12-01T00:00:00Z" },
      samples("2026-12-28T10:30:00Z", values),
    );
    const took = performance.now() - started;
    const gaps = w.findAll("rect.chart-gap");
    expect(gaps).toHaveLength(1);
    expect(Number.parseFloat(gaps[0]?.attributes("width") ?? "0")).toBeGreaterThanOrEqual(1);
    const labels = w.findAll("text.chart-axis-label").map((t) => t.text());
    expect(labels.slice(2)).toEqual(["Mon 2026-12-28", "Mon 2027-01-11"]);
    expect(w.find(".chart-summary").text()).toContain(
      "No data from Sun 01-03 16:30:00 UTC to Sun 01-03 16:54:00 UTC.",
    );
    expect(took).toBeLessThan(1000);
    w.unmount();
  });

  it("writes money and counts on an axis rounded to a step, with $0 below zero", async () => {
    const money = await chart(
      { kind: "money", caption: "Cash", subject: "cash" },
      samples("2027-01-11T09:30:00Z", [...Array(60).fill("539.00"), "-12.00"]),
    );
    const labels = money.w.findAll("text.chart-axis-label").map((t) => t.text());
    expect(labels.slice(0, 2)).toEqual(["$600.00", "−$100.00"]);
    expect(money.w.find("line.chart-zero").exists()).toBe(true);
    expect(labels).toContain("$0");
    expect(money.w.find(".chart-summary").text()).toContain(
      "min −$12.00, max $539.00, last −$12.00.",
    );
    const count = await chart(
      {
        kind: "count",
        caption: "Customers",
        subject: "customers",
        thresholds: [{ id: "customers-low", value: 9 }],
      },
      samples("2027-01-11T09:30:00Z", Array(61).fill(11)),
    );
    const countLabels = count.w.findAll("text.chart-axis-label").map((t) => t.text());
    expect(countLabels.slice(0, 2)).toEqual(["12", "0"]);
    expect(count.w.find("line.chart-threshold").exists()).toBe(true);
    expect(count.w.find("text.chart-threshold-label").text()).toBe("customers-low");
    money.w.unmount();
    count.w.unmount();
  });

  it("starts at the game's first minute when the game is younger than the range", async () => {
    const { w } = await chart(
      { range: "24h", start: "2027-01-11T10:00:00Z" },
      samples("2027-01-11T10:00:00Z", Array(31).fill(30)),
    );
    const labels = w.findAll("text.chart-axis-label").map((t) => t.text());
    expect(labels.slice(2)).toEqual(["start", "10:30:00 UTC"]);
    expect(w.find(".chart-summary").text()).toBe(
      "Since the start, Mon 2027-01-11 · 10:00:00 UTC: min 30%, max 30%, last 30%.",
    );
    w.unmount();
  });

  it("shows Loading, Empty and Error in the plot's place, the toolbar usable", async () => {
    let resolve: (s: HistorySample[]) => void = () => undefined;
    const pending = mount(HistoryChart, {
      props: {
        caption: "CPU utilisation",
        subject: "CPU utilisation",
        kind: "percent",
        clock: "2027-01-11T10:30:40Z",
        start: "2027-01-11T10:30:00Z",
        read: () => new Promise<HistorySample[]>((r) => (resolve = r)),
      },
    });
    expect(pending.find(".skeleton").exists()).toBe(true);
    expect(pending.find('[role="toolbar"]').exists()).toBe(true);
    resolve([]);
    await flushPromises();
    expect(pending.find(".chart-message").text()).toBe(
      "No history yet: the first minute is recorded at 10:31:00 UTC.",
    );

    const failing = mount(HistoryChart, {
      props: {
        caption: "CPU utilisation",
        subject: "CPU utilisation",
        kind: "percent",
        clock: "2027-01-11T10:30:40Z",
        start: "2027-01-04T00:00:00Z",
        read: () => Promise.reject(new Error("no answer")),
      },
    });
    await flushPromises();
    expect(failing.find(".chart-message p").text()).toBe(
      "Could not load the CPU utilisation history.",
    );
    const retry = failing.find(".chart-message button");
    expect(retry.text()).toBe("Try again");
    expect(retry.attributes("aria-disabled")).toBeUndefined();
    expect(failing.find(".chart-message .field-hint").exists()).toBe(false);
    for (const words of ["Connecting…", "Reconnecting…"]) {
      await failing.setProps({ wait: words });
      expect(retry.attributes("aria-disabled")).toBe("true");
      // A visible hint under the Try again, describing it.
      const described = failing.find(`[id="${retry.attributes("aria-describedby")}"]`);
      expect(described.text()).toBe(words);
      expect(described.classes()).toEqual(["field-hint"]);
    }
    // The connection made, the chart is read again (failing again here).
    await failing.setProps({ wait: null });
    await flushPromises();
    expect(failing.get(".chart-message button").attributes("aria-disabled")).toBeUndefined();
    expect(failing.find(".chart-message .field-hint").exists()).toBe(false);
  });

  it("marks data not current and follows the game minute by minute", async () => {
    let all = samples("2027-01-11T09:30:00Z", Array(61).fill(40));
    const growing = reader(() => all);
    const live = mount(HistoryChart, {
      props: {
        caption: "CPU utilisation",
        subject: "CPU utilisation",
        kind: "percent",
        clock: "2027-01-11T10:30:40Z",
        start: "2027-01-04T00:00:00Z",
        read: growing,
        range: "1h",
      },
    });
    await flushPromises();
    expect(growing).toHaveBeenCalledTimes(1);
    all = [...all, ...samples("2027-01-11T10:31:00Z", [55])];
    await live.setProps({ clock: "2027-01-11T10:31:05Z" });
    await new Promise((r) => setTimeout(r, 10));
    await flushPromises();
    expect(growing).toHaveBeenLastCalledWith("2027-01-11T10:30:00Z");
    expect(live.find(".chart-summary").text()).toBe(
      "Last 1 h to 10:31:00 UTC: min 40%, max 55%, last 55%.",
    );
    await live.setProps({ stale: true });
    expect(live.find("svg.chart").attributes("data-stale")).toBe("true");
    expect(live.find(".chart-summary").text()).toMatch(/Not current: reconnecting\.$/);
  });
});

// ---- The data table ---------------------------------------------------------

describe("DataTable", () => {
  const columns = [
    { key: "box", label: "Box" },
    { key: "size", label: "Size", cellClass: "data" },
    { key: "price", label: "Per month", num: true },
  ];
  const rows = [
    { key: "app", cells: { box: "App server", size: "vm-1", price: "$15.00" }, selected: true },
    { key: "db", cells: { box: "Database", size: "vm-2", price: "$25.00" } },
    { key: "total", cells: { box: "Hosting total", size: "", price: "$40.00" }, total: true },
  ];

  it("is a table named by its caption, its heads as column headers", () => {
    const w = mount(DataTable, { props: { columns, rows, caption: "Hosting" } });
    expect(w.element.tagName).toBe("TABLE");
    expect(w.find("caption").text()).toBe("Hosting");
    expect(w.attributes("aria-label")).toBeUndefined();
    expect(w.findAll('th[scope="col"]').map((th) => th.text())).toEqual([
      "Box",
      "Size",
      "Per month",
    ]);
    expect(w.findAll("tbody tr")[0]?.findAll("td")[2]?.classes()).toContain("num");
    expect(w.findAll("tbody tr")[0]?.findAll("td")[1]?.classes()).toContain("data");
  });

  it("is named by its label without a caption, and hides a head where asked", () => {
    const w = mount(DataTable, {
      props: {
        columns: [...columns, { key: "actions", label: "Actions", hiddenLabel: true }],
        rows,
        label: "Games",
      },
    });
    expect(w.attributes("aria-label")).toBe("Games");
    expect(w.find("caption").exists()).toBe(false);
    expect(w.find("th .visually-hidden").text()).toBe("Actions");
  });

  it("marks the selected row and the total rows", () => {
    const w = mount(DataTable, { props: { columns, rows, caption: "Hosting" } });
    const trs = w.findAll("tbody tr");
    expect(trs.map((tr) => tr.attributes("data-selected"))).toEqual(["true", undefined, undefined]);
    expect(trs[2]?.classes()).toContain("row-total");
  });

  // @test-link [[rule_no_data_never_looks_like_zero]]
  it("never writes no data as a zero", () => {
    const w = mount(DataTable, {
      props: {
        columns: [
          { key: "rule", label: "Rule" },
          { key: "observed", label: "Observed", num: true },
        ],
        rows: [
          { key: "1", cells: { rule: "app-cpu-high", observed: "0%" } },
          { key: "2", cells: { rule: "app-nodata", observed: null } },
        ],
        label: "Alert log",
      },
    });
    const observed = w.findAll("tbody td.num");
    expect(observed.map((td) => td.text())).toEqual(["0%", "⊘ no data"]);
    expect(observed.map((td) => td.attributes("data-state"))).toEqual([undefined, "nodata"]);
  });

  it("labels its rows with row headers, and takes a cell slot", () => {
    const w = mount(DataTable, {
      props: {
        columns: [
          { key: "label", label: "" },
          { key: "bakeries", label: "Bakeries", num: true },
        ],
        rows: [{ key: "start", cells: { label: "At the start", bakeries: 10 } }],
        rowHeader: "label",
        caption: "Customers",
      },
      slots: { "cell-bakeries": "<b>{{ params.value }}</b>" },
    });
    expect(w.find("thead td").exists()).toBe(true);
    expect(w.find('tbody th[scope="row"]').text()).toBe("At the start");
    expect(w.find("tbody td b").text()).toBe("10");
  });
});
