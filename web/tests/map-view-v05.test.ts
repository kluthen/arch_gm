// The map region for more boxes (screens/game, Map: Third party, Line
// description, Map key, Compact form), mounted on ui-more-boxes' view: its
// third party a node of the first column, no button; its lines described;
// the box form the player chooses, with no line tag in the compact form;
// and the key's "↺ calls back" only on a map with a call back.
import { mount } from "@vue/test-utils";
import { computed, defineComponent, h, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { State } from "../src/api/types.gen";
import MapView from "../src/components/map/MapView.vue";
import { gameMode, gameScreenKey, tryAgainWait, type GameScreen } from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { GameStore } from "../src/stores/game";
import { uiHardware } from "./ui-hardware";
import { uiMoreBoxes } from "./ui-more-boxes";

const lines = [
  ["bakeries", "api-gateway-1"],
  ["firms", "api-gateway-1"],
  ["payment-provider", "api-gateway-1"],
  ["api-gateway-1", "service-a-1"],
  ["api-gateway-1", "service-b-1"],
  ["service-a-1", "db-auth-1"],
  ["service-b-1", "db-main-1"],
].map(([from, to]) => ({ from: from as string, to: to as string }));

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
  boxes: uiMoreBoxes.boxes.filter((b) => lines.some((l) => l.to === b.id)),
  costs: {
    boxes: [{ id: "assets-1", price_per_month: "0.00", price_gb_month: "0.023" }],
  },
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
  return mount(Host, {
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
}

afterEach(() => {
  document.body.innerHTML = "";
});

describe("the map for more boxes", () => {
  // @test-link [[rule_map_laid_out_from_architecture]]
  // @test-link [[rule_map_nodes_and_lines]]
  it("draws a third party as a first-column node, not a button, and describes its line", () => {
    const w = mountMap();
    const third = w.findAll("g.map-third-party-node");
    expect(third).toHaveLength(1);
    expect(third[0]?.text()).toContain("THIRD PARTY");
    expect(third[0]?.text()).toContain("Payment provider");
    expect(third[0]?.find("[role=button]").exists()).toBe(false);
    expect(w.find("p.visually-hidden").text()).toContain(
      "Payment provider, third party, to API gateway, not monitored.",
    );
    expect(w.findAll(".map-box-hit")).toHaveLength(5);
    w.unmount();
  });

  it("draws the compact form on the player's word, with no line tag, and back to full", async () => {
    const w = mountMap();
    expect(w.findAll(".map-line-tag").length).toBeGreaterThan(0);
    const form = w.find('[aria-label="Box form"]');
    await form.findAll("button")[1]?.trigger("click");
    expect(w.findAll('.map-box-hit[data-form="compact"]')).toHaveLength(5);
    expect(w.findAll(".map-line-tag")).toHaveLength(0);
    expect(form.findAll("button")[1]?.attributes("aria-pressed")).toBe("true");
    await form.findAll("button")[0]?.trigger("click");
    expect(w.findAll('.map-box-hit[data-form="compact"]')).toHaveLength(0);
    w.unmount();
  });

  // @test-link [[rule_map_laid_out_from_architecture]]
  // @test-link [[rule_map_nodes_and_lines]]
  // @test-link [[specification_ui_map_layout_inputs]]
  it("says 'calls back' in the key only on a map with a call back, and draws it as an arc", () => {
    expect(mountMap().find(".map-key").text()).not.toContain("calls back");
    const loop = mountMap({
      lines: [...lines, { from: "db-auth-1", to: "api-gateway-1" }],
      lanes: [],
    });
    expect(loop.find(".map-key").text()).toContain("↺ calls back");
    expect(loop.findAll('path.map-line[data-back="true"]')).toHaveLength(1);
    expect(loop.find("p.visually-hidden").text()).toContain(
      "Auth database calls back to API gateway, a circular dependency, not monitored.",
    );
    loop.unmount();
  });

  it("draws every line's tag after every line, a back line's included", () => {
    const loop = mountMap({
      lines: [...lines, { from: "db-auth-1", to: "api-gateway-1" }],
      lanes: [],
    });
    const parts = loop.findAll("path.map-line, .map-line-tag").map((x) => x.classes()[0]);
    const firstTag = parts.indexOf("map-line-tag");
    expect(firstTag).toBeGreaterThan(0);
    expect(parts.slice(0, firstTag).every((c) => c === "map-line")).toBe(true);
    expect(parts.slice(firstTag).every((c) => c === "map-line-tag")).toBe(true);
    loop.unmount();
  });

  it("gives a NAS its DISK gauge alone, whatever the state carries", () => {
    const withNas = mountMap({
      lines: [...lines, { from: "service-b-1", to: "nas-1" }],
      boxes: uiMoreBoxes.boxes
        .filter((b) => [...lines, { from: "service-b-1", to: "nas-1" }].some((l) => l.to === b.id))
        .map((b) => (b.id === "nas-1" ? { ...b, metrics: { cpu: 0, disk: 0, mem: 0 } } : b)),
      sites: uiHardware.sites,
      inventory: [
        {
          ...uiHardware.inventory[0],
          arrays: [{ box: "nas-1", level: "raid1", state: "ok", rebuild: null }],
        },
      ],
    } as unknown as Partial<State>);
    const name = withNas.find('[data-node="nas-1"]').attributes("aria-label") ?? "";
    expect(name).toContain("DISK 0%");
    expect(name).not.toContain("CPU");
    expect(name).not.toContain("MEM");
    withNas.unmount();
  });

  // ux D531 and D535: a durability game's servers and databases keep a
  // restore's room, and an encrypted box says so on its row.
  it("keeps a row's room on a server and a database only in a durability game", () => {
    const rows = (w: ReturnType<typeof mountMap>) => w.findAll('[data-row="array"]').length;
    const v04 = mountMap();
    const none = rows(v04);
    v04.unmount();
    const v05 = mountMap({ durability: {} } as unknown as Partial<State>);
    const room = state.boxes.filter((b) => b.kind === "server" || b.kind === "database").length;
    expect(room).toBeGreaterThan(0);
    expect(rows(v05) - none).toBe(room);
    v05.unmount();
  });

  it("words an encrypted box's row", () => {
    const first = state.boxes[0]!;
    const w = mountMap({
      boxes: state.boxes.map((b) => (b.id === first.id ? { ...b, encrypted: true } : b)),
    });
    expect(w.findAll('[data-row="array"]').map((r) => r.text())).toContain("◆ Encrypted");
    w.unmount();
  });
});
