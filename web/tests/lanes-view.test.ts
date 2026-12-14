// The Lanes view (screens/lanes): the groups and the slots they hold, the
// strands a line carries and where they run, a route's places, then the
// map region mounted on ui-more-boxes' view: the view switch, the legend,
// the strands and their dots, the panel's rows, showing one route at a
// time on the map and in words, the lanes through a selected box, and
// that no number of any lane's traffic reaches the view.
// @test-link [[rule_dots_decorative_until_monitored]]
// @test-link [[rule_lanes_exist_without_monitoring]]
// @test-link [[specification_ui_v05_store_slices]]
import { mount } from "@vue/test-utils";
import { computed, defineComponent, h, nextTick, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { State } from "../src/api/types.gen";
import LanesPanel from "../src/components/map/LanesPanel.vue";
import MapView from "../src/components/map/MapView.vue";
import {
  assignGroups,
  callsOf,
  legendOf,
  offsetPath,
  offsetsOf,
  placesOf,
  rowsOf,
  strandsOf,
  throughBox,
  type SlotMemory,
} from "../src/components/map/lanesView";
import { gameMode, gameScreenKey, tryAgainWait, type GameScreen } from "../src/gameScreen";
import type { Lane } from "../src/lanes";
import { SpeedTracker } from "../src/speed";
import { GameStore } from "../src/stores/game";
import { uiMoreBoxes } from "./ui-more-boxes";

const lanes = uiMoreBoxes.lanes as Lane[];

describe("the groups", () => {
  it("give each segment a slot in first-reach order, the neutral groups theirs", () => {
    const groups = assignGroups(new Map(), lanes, "segment");
    expect(groups).toEqual(["1", "1", "1", "2", "2", "internal", "internal", "third"]);
  });

  it("group by journey label, the same label of two segments being one group", () => {
    const groups = assignGroups(new Map(), lanes, "journey");
    // Log in (both segments), Checkout, Catalogue images, Reports; the fourth is Other.
    expect(groups.slice(0, 5)).toEqual(["1", "2", "3", "1", "other"]);
    const legend = legendOf(lanes, groups, "journey");
    expect(legend.map((l) => l.id)).toEqual(["1", "2", "3", "other", "internal", "third"]);
    expect(legend.slice(0, 3).map((l) => l.name)).toEqual([
      "Log in",
      "Checkout",
      "Catalogue images",
    ]);
  });

  it("keep a group's slot for the game: a later segment never repaints another", () => {
    const memory: SlotMemory = new Map();
    assignGroups(memory, lanes.slice(3, 5), "segment");
    // Only the firms are present: slot 1. Bakeries return: the next free slot.
    expect(assignGroups(memory, lanes.slice(3, 5), "segment")).toEqual(["1", "1"]);
    expect(assignGroups(memory, lanes, "segment").slice(0, 5)).toEqual(["2", "2", "2", "1", "1"]);
  });

  it("list only the groups present, with the hued groups' names", () => {
    const groups = assignGroups(new Map(), lanes, "segment");
    const legend = legendOf(lanes, groups, "segment");
    expect(legend).toEqual([
      { id: "1", name: "Bakeries" },
      { id: "2", name: "Accounting firms" },
      { id: "internal", name: null },
      { id: "third", name: null },
    ]);
  });
});

describe("the strands of a line", () => {
  const groups = assignGroups(new Map(), lanes, "segment");

  it("are one per group crossing it, in the legend's order, in either direction", () => {
    const line = { from: "api-gateway-1", to: "db-auth-1" };
    const strands = strandsOf(lanes, groups, line);
    expect(strands.map((s) => s.group)).toEqual(["1", "2"]);
    expect(strands.every((s) => s.forward && !s.backward)).toBe(true);
    // The same line named from its other end: every call runs against it.
    const back = strandsOf(lanes, groups, { from: "db-auth-1", to: "api-gateway-1" });
    expect(back.every((s) => !s.forward && s.backward)).toBe(true);
  });

  it("join the lanes of a group into one strand, and carry none on an unused line", () => {
    const line = { from: "api-gateway-1", to: "service-c-1" };
    expect(strandsOf(lanes, groups, line).map((s) => s.group)).toEqual(["2", "third"]);
    expect(strandsOf(lanes, groups, { from: "nas-1", to: "db-main-1" })).toEqual([]);
  });

  it("run beside the line, centred, mitred through a turn", () => {
    const path = [
      { x: 0, y: 0 },
      { x: 10, y: 0 },
      { x: 10, y: 10 },
    ];
    expect(offsetPath(path, 2)).toEqual([
      { x: 0, y: 2 },
      { x: 8, y: 2 },
      { x: 8, y: 10 },
    ]);
    expect(offsetsOf(3, 4)).toEqual([-4, 0, 4]);
    expect(offsetsOf(1, 4)).toEqual([0]);
    expect(offsetPath(path, 0)).toEqual(path);
  });
});

describe("a route", () => {
  it("lists its calls with their places, a box called twice with both", () => {
    const calls = callsOf(lanes, [2]);
    expect(calls.map((c) => [c.place, c.step.box])).toEqual([[1, "assets-1"]]);
    const checkout = placesOf(callsOf(lanes, [1]));
    expect(checkout.get("api-gateway-1")).toBe("1");
    expect(checkout.get("db-auth-1")).toBe("3");
    // A segment's two journeys through the same box.
    expect(placesOf(callsOf(lanes, [0, 1])).get("db-auth-1")).toBe("2 · 3");
  });

  it("is through the boxes it reaches", () => {
    expect(throughBox(lanes, "assets-1")).toEqual([2]);
    expect(throughBox(lanes, "nowhere")).toEqual([]);
  });

  it("makes the panel's rows: segments with journeys, workloads, third parties", () => {
    const rows = rowsOf(lanes, (p) => `${p}: inbound events`);
    expect(rows.customers.map((c) => [c.head.label, c.journeys.length])).toEqual([
      ["Bakeries", 3],
      ["Accounting firms", 2],
    ]);
    expect(rows.internal.map((r) => r.label)).toEqual(["Nightly invoice run", "Nightly export"]);
    expect(rows.third.map((r) => r.label)).toEqual(["Payment provider: inbound events"]);
    expect(rows.customers[0]?.journeys[1]?.name).toBe("Bakeries, Checkout");
  });
});

// --- The map region ------------------------------------------------------------

const lines = [
  ...new Map(
    lanes.flatMap((lane) =>
      lane.route.flatMap((s) =>
        s.from === undefined ? [] : [[`${s.from}>${s.box}`, { from: s.from, to: s.box }] as const],
      ),
    ),
  ).values(),
];

const state = {
  api: 1,
  view: "player",
  tick: 3600,
  time: "2027-01-04T01:00:00Z",
  status: "running",
  scenario: { id: "ui-more-boxes", title: "", briefing: "", currency: "USD" },
  objectives: [],
  segments: [
    { id: "bakeries", label: "Bakeries", kind: "self_serve", utc_offset: "+01:00", customers: 10 },
    {
      id: "firms",
      label: "Accounting firms",
      kind: "self_serve",
      utc_offset: "+01:00",
      customers: 6,
    },
  ],
  lines,
  lanes: uiMoreBoxes.lanes,
  third_parties: uiMoreBoxes.third_parties,
  boxes: uiMoreBoxes.boxes,
  costs: { boxes: [{ id: "assets-1", price_per_month: "0.00", price_gb_month: "0.023" }] },
} as unknown as State;

function mountMap(over: Partial<State> = {}) {
  const store = new GameStore("ui-more-boxes-1", { lease: () => null });
  Object.assign(store.model, {
    state: { ...structuredClone(state), ...over },
    status: "running",
    connection: "connected",
    lease: "L",
    alerts: { api: 1, tick: 3600, limit: 32, alerts: [] },
  });
  const model = store.model;
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    wait: computed(() => tryAgainWait(model)),
    stale: ref(false),
    speed: new SpeedTracker({ model, listen: () => () => {} }),
    drawer: ref(null),
    showTab: () => {},
    toggleDrawer: () => {},
    suppliers: ref({ at: "top" as const }),
    openSuppliers: () => {},
    leave: vi.fn(async () => {}),
  };
  const Host = defineComponent({ render: () => h(MapView) });
  const w = mount(Host, {
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
  return { w, store };
}

async function lanesView(over: Partial<State> = {}) {
  const made = mountMap(over);
  const view = made.w.find('[aria-label="Map view"]');
  await view.findAll("button")[1]?.trigger("click");
  return made;
}

afterEach(() => {
  document.body.innerHTML = "";
});

describe("the Lanes view", () => {
  it("opens on Boxes, and the switch brings the panel, the strands and the legend", async () => {
    const { w } = mountMap();
    const view = w.find('[aria-label="Map view"]');
    expect(view.findAll("button").map((b) => b.attributes("aria-pressed"))).toEqual([
      "true",
      "false",
    ]);
    expect(w.find(".lanes-panel").exists()).toBe(false);
    expect(w.find(".lane-strand").exists()).toBe(false);
    await view.findAll("button")[1]?.trigger("click");
    expect(w.find(".lanes-panel").exists()).toBe(true);
    // The box form control is absent, the boxes are the compact form, the lines have no path.
    expect(w.find('[aria-label="Box form"]').exists()).toBe(false);
    expect(w.findAll('.map-box-hit[data-form="compact"]')).toHaveLength(8);
    expect(w.findAll("path.map-line")).toHaveLength(0);
    expect(w.findAll("path.map-line-arrow").length).toBeGreaterThan(0);
    expect(w.find('[role="status"]').text()).toBe("Lanes view: 8 lanes, listed before the map.");
    // The legend opens with "not monitored", then the groups present.
    const legend = w.find(".map-bar-legend");
    expect(legend.text().startsWith("⊘ not monitored · ")).toBe(true);
    expect(legend.text()).toContain("Bakeries");
    expect(legend.text()).toContain("Accounting firms");
    expect(legend.text()).toContain("Internal traffic");
    expect(legend.text()).toContain("Third parties");
    expect(
      legend.findAll(".lane-swatch").map((s) => s.find("path").attributes("data-group")),
    ).toEqual(["1", "2", "internal", "third"]);
    w.unmount();
  });

  it("draws one strand per group on a line, with decorative dots in the group's colour", async () => {
    const { w } = await lanesView();
    const strands = w.findAll("g.lane-line");
    expect(strands.length).toBe(lines.length);
    // The gateway's line to the auth database carries two strands, one per segment.
    const groupsOf = strands.map((s) =>
      s.findAll(".lane-strand").map((p) => p.attributes("data-group")),
    );
    expect(groupsOf).toContainEqual(["1", "2"]);
    // Every strand is a path, nothing says how much it carries.
    for (const p of w.findAll(".lane-strand")) {
      expect(p.attributes("stroke-width")).toBeUndefined();
      expect(p.attributes("style")).toBeUndefined();
    }
    // A workload's lane starts at a box: its stub.
    expect(w.findAll(".lane-strands > path.lane-strand[data-group='internal']").length).toBe(2);
    for (const dot of w.findAll("circle.lane-dot")) {
      expect(["1", "2", "3", "other", "internal", "third"]).toContain(dot.attributes("data-group"));
    }
    w.unmount();
  });

  it("lists the rows by traffic source, each with the not-monitored reading slot", async () => {
    const { w } = await lanesView();
    const captions = w.findAll(".lanes-group-caption").map((c) => c.text());
    expect(captions).toEqual(["Customers", "Internal traffic", "Third parties"]);
    const rows = w.findAll("li.lane-row");
    expect(rows).toHaveLength(2 + 5 + 2 + 1);
    expect(rows[0]?.find(".lane-name").text()).toBe("Bakeries");
    expect(rows[1]?.attributes("data-depth")).toBe("1");
    expect(rows[1]?.find(".lane-name").text()).toBe("Log in");
    for (const row of rows) {
      expect(row.find(".lane-reading").text()).toBe("⊘ not monitored");
    }
    expect(w.find(".lane-show").attributes("aria-label")).toBe("Show route of Bakeries");
    expect(rows[1]?.find(".lane-show").attributes("aria-label")).toBe(
      "Show route of Bakeries, Log in",
    );
    expect(w.text()).toContain("Payment provider: inbound events");
    // No number reaches the panel's rows or the legend.
    expect(w.find(".lanes-list").text().replace(/⊘/g, "")).not.toMatch(/\d/);
    expect(w.find(".map-bar-legend").text()).not.toMatch(/\d/);
    w.unmount();
  });

  it("regroups on the colour switch, strands, legend and swatches at once", async () => {
    const { w } = await lanesView();
    const colour = w.find('[aria-label="Colour by"]');
    expect(colour.findAll("button").map((b) => b.attributes("aria-pressed"))).toEqual([
      "true",
      "false",
    ]);
    await colour.findAll("button")[1]?.trigger("click");
    const names = w.findAll(".map-bar-legend .legend-item").map((i) => i.text());
    expect(names.slice(0, 5)).toEqual([
      "Log in",
      "Checkout",
      "Catalogue images",
      "Other customers",
      "Internal traffic",
    ]);
    // A segment's head carries no swatch under journeys; its journeys carry theirs.
    const first = w.findAll("li.lane-row")[0];
    expect(first?.find("path.lane-strand").exists()).toBe(false);
    expect(w.findAll("li.lane-row")[1]?.find("path.lane-strand").attributes("data-group")).toBe(
      "1",
    );
    w.unmount();
  });

  it("shows one route at a time, on the map and in words, and hides it again", async () => {
    const { w } = await lanesView();
    const row = w.findAll("li.lane-row")[2] as ReturnType<typeof w.findAll>[number];
    expect(row.find(".lane-name").text()).toBe("Checkout");
    const button = row.find(".lane-show");
    await button.trigger("click");
    expect(button.attributes("aria-pressed")).toBe("true");
    expect(w.findAll('path.lane-strand[data-route="true"]')).toHaveLength(5);
    // Every strand not on the route is dimmed; the order marks stand on its boxes.
    const dimmed = w.findAll("g.lane-line .lane-strand[data-dim='true']");
    expect(dimmed.length).toBeGreaterThan(0);
    expect(w.findAll("g.lane-order").map((o) => o.text())).toContain("1");
    expect(w.find('g.lane-order[data-box="db-main-1"]').text()).toBe("5");
    expect(w.findAll("li.lane-row ol.lane-route-words")).toHaveLength(1);
    expect(row.findAll(".lane-route-words li").map((l) => l.text())).toEqual([
      "From Bakeries",
      "1 API gateway",
      "2 Auth service, from API gateway",
      "3 Auth database, from Auth service",
      "4 Invoices, from API gateway",
      "5 Main database, from Invoices",
    ]);
    expect(w.find('[role="status"]').text()).toBe(
      "Route of Bakeries, Checkout, shown: 5 calls, through API gateway, Auth service, Auth database, Invoices, Main database.",
    );
    // Another row's button unpresses it.
    const other = w.findAll("li.lane-row")[1]?.find(".lane-show");
    await other?.trigger("click");
    expect(button.attributes("aria-pressed")).toBe("false");
    expect(other?.attributes("aria-pressed")).toBe("true");
    expect(w.findAll('path.lane-strand[data-route="true"]')).toHaveLength(2);
    // Pressed again, hidden.
    await other?.trigger("click");
    expect(w.findAll('path.lane-strand[data-route="true"]')).toHaveLength(0);
    expect(w.findAll("g.lane-line .lane-strand[data-dim='true']")).toHaveLength(0);
    expect(w.find('[role="status"]').text()).toBe("Route hidden.");
    w.unmount();
  });

  it("shows a segment's route as all its journeys, each under its label, and Escape hides it", async () => {
    const { w } = await lanesView();
    const head = w.findAll("li.lane-row")[0] as ReturnType<typeof w.findAll>[number];
    const button = head.find(".lane-show");
    await button.trigger("click");
    const words = head.findAll(".lane-route-words li").map((l) => l.text());
    expect(words.slice(0, 3)).toEqual(["From Bakeries", "Log in", "1 API gateway"]);
    expect(words).toContain("Checkout");
    expect(words).toContain("Catalogue images");
    await button.trigger("keydown", { key: "Escape" });
    expect(button.attributes("aria-pressed")).toBe("false");
    expect(w.findAll('path.lane-strand[data-route="true"]')).toHaveLength(0);
    w.unmount();
  });

  it("narrows the panel to the lanes through a selected box, and Show all deselects it", async () => {
    const { w, store } = await lanesView();
    store.selectBox("assets-1");
    await nextTick();
    expect(w.find(".lanes-filter").text()).toContain("Through Catalogue images");
    const shown = w
      .findAll("li.lane-row")
      .filter((r) => r.attributes("data-outside") !== "true")
      .map((r) => r.find(".lane-name").text());
    expect(shown).toEqual(["Bakeries", "Catalogue images"]);
    expect(w.findAll(".lanes-group-caption").filter((c) => c.isVisible()).length).toBeGreaterThan(
      0,
    );
    // Strands of groups with no lane through the box are dimmed.
    expect(w.findAll("g.lane-line .lane-strand[data-dim='true']").length).toBeGreaterThan(0);
    // A route shown stays listed, even outside the filter.
    const hook = w.findAll("li.lane-row").find((r) => r.find(".lane-name").text() === "Reports");
    await hook?.find(".lane-show").trigger("click");
    expect(hook?.attributes("data-outside")).toBeUndefined();
    await hook?.find(".lane-show").trigger("click");
    await w.find(".lanes-filter button").trigger("click");
    expect(store.model.selectedBox).toBeNull();
    expect(w.find(".lanes-filter").exists()).toBe(false);
    w.unmount();
  });

  it("says no lane reaches a box nothing calls", async () => {
    const { w, store } = await lanesView();
    store.selectBox("nas-1");
    await nextTick();
    expect(
      w.findAll("li.lane-row").filter((r) => r.attributes("data-outside") !== "true"),
    ).toHaveLength(1);
    store.selectBox("vm-9");
    await nextTick();
    expect(w.find(".lanes-empty").text()).toBe("No lane reaches vm-9.");
    w.unmount();
  });

  it("collapses to its head, keeping the button, and back to Boxes hides panel and route", async () => {
    const { w } = await lanesView();
    const collapse = w.find(".lanes-head .btn");
    expect(collapse.attributes("aria-expanded")).toBe("true");
    expect(collapse.attributes("aria-label")).toBe("Collapse the lanes panel");
    await collapse.trigger("click");
    expect(w.find(".lanes-panel").attributes("data-collapsed")).toBe("true");
    expect(collapse.attributes("aria-expanded")).toBe("false");
    expect(collapse.attributes("aria-label")).toBe("Show the lanes panel");
    expect(collapse.text()).toBe("›");
    await collapse.trigger("click");
    expect(w.find(".lanes-panel").attributes("data-collapsed")).toBeUndefined();
    await w.findAll("li.lane-row")[2]?.find(".lane-show").trigger("click");
    await w.find('[aria-label="Map view"]').findAll("button")[0]?.trigger("click");
    expect(w.find(".lanes-panel").exists()).toBe(false);
    expect(w.findAll('path.lane-strand[data-route="true"]')).toHaveLength(0);
    expect(w.findAll("path.map-line").length).toBeGreaterThan(0);
    w.unmount();
  });

  it("reads 'no lanes' on a map no source reaches, its lines drawn as in Boxes", async () => {
    const { w } = await lanesView({ lanes: [] });
    expect(w.find(".lanes-empty").text()).toBe(
      "No lanes: no traffic source calls a box on this map.",
    );
    expect(w.find('[role="status"]').text()).toBe("Lanes view: no lanes.");
    expect(w.findAll(".lane-line .lane-strand")).toHaveLength(0);
    w.unmount();
  });
});

describe("the lanes panel states", () => {
  const base = {
    lanes: [] as Lane[],
    groups: [],
    rows: { customers: [], internal: [], third: [] },
    mode: "segment" as const,
    shown: null,
    box: null,
    through: new Set<number>(),
    collapsed: false,
    labelOf: (id: string) => id,
    loading: false,
    failed: false,
    stale: false,
    wait: null,
  };

  it("shows three skeleton rows while loading", () => {
    const w = mount(LanesPanel, { props: { ...base, loading: true } });
    expect(w.findAll(".skeleton")).toHaveLength(3);
  });

  it("says it could not load, with a Try again that waits while a connection is on its way", async () => {
    const w = mount(LanesPanel, { props: { ...base, failed: true } });
    expect(w.find(".load-error").text()).toContain("Could not load the lanes.");
    await w.find(".load-error button").trigger("click");
    expect(w.emitted("tryAgain")).toHaveLength(1);
    await w.setProps({ wait: "Reconnecting…" });
    await w.find(".load-error button").trigger("click");
    expect(w.emitted("tryAgain")).toHaveLength(1);
    expect(w.find(".load-error button").attributes("aria-disabled")).toBe("true");
  });

  it("marks its rows stale", () => {
    const rows = rowsOf(lanes, (p) => p);
    const w = mount(LanesPanel, {
      props: {
        ...base,
        lanes,
        groups: assignGroups(new Map(), lanes, "segment"),
        rows,
        stale: true,
      },
    });
    expect(w.findAll("li.lane-row").every((r) => r.attributes("data-stale") === "true")).toBe(true);
  });
});
