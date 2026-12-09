// The Costs and Customers tabs' states (screens/costs, States;
// screens/customers-and-cash, States; Opening at a Segment): no recurring
// expense, the ledger's kinds and signs, a failed ledger or chart whose
// Try again waits, with its hint, only while a connection is on its way
// (Game left and an ended game read), the figures not current, the bankruptcy
// sentence's bound,
// a segment opened from the map (focus on its heading after a click, left
// on the map after its keys), and an unknown segment opening the panel at
// its top. Every amount is
// the server's string, written by the Formats.
// @test-link [[rule_player_view_costs_block]]
// @test-link [[rule_ui_holds_no_rule]]
// @test-link [[rule_ui_reads_player_view_only]]
// @test-link [[ui_game_screen_regions]]
// @test-link [[specification_game_screen_modes]]
import { flushPromises, mount } from "@vue/test-utils";
import { computed, defineComponent, h, ref } from "vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../src/api/client";
import type { State } from "../src/api/types.gen";
import CostsTab from "../src/components/rail/CostsTab.vue";
import CustomersTab from "../src/components/rail/CustomersTab.vue";
import { gameMode, gameScreenKey, tryAgainWait, type GameScreen } from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { GameStore, type GameModel, type LedgerRow } from "../src/stores/game";

const state = {
  api: 1,
  view: "player",
  tick: 60,
  time: "2027-01-04T09:30:00Z",
  start: "2027-01-04T00:00:00Z",
  end: "2027-02-15T00:00:00Z",
  status: "running",
  until: null,
  held_by: [],
  scenario: { id: "s", title: "S", briefing: "", currency: "USD" },
  objectives: [],
  boxes: [
    { id: "app", kind: "server", label: "App server", size: { id: "vm-1" }, action: null },
    { id: "db", kind: "database", label: "Database", size: { id: "db-1" }, action: null },
  ],
  lines: [
    { from: "shops", to: "app" },
    { from: "app", to: "db" },
  ],
  segments: [
    {
      id: "shops",
      label: "Shops",
      price_per_month: "1250.00",
      utc_offset: "-05:00",
      customers: 0,
    },
  ],
  customers: 0,
  mrr: "0.00",
  cash: "-120.00",
  unbilled: "12.34",
  costs: {
    recurring_expenses: [],
    overdraft: "500.00",
    boxes: [
      { id: "app", price_per_month: "15.00" },
      { id: "db", price_per_month: "25.00" },
    ],
    hosting_per_month: "40.00",
    expenses_per_month: "0.00",
    total_per_month: "40.00",
    unbilled: "12.34",
  },
  alerts: [],
} as unknown as State;

function screenFor(over: Partial<GameModel>) {
  const store = new GameStore("s-1", { lease: () => null });
  Object.assign(
    store.model,
    { state: structuredClone(state), status: "running", connection: "connected" },
    over,
  );
  const model = store.model;
  const speed = new SpeedTracker({ model, listen: () => () => {} });
  const stale = ref(false);
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    wait: computed(() => tryAgainWait(model)),
    stale,
    speed,
    drawer: ref(null),
    showTab: () => {},
    toggleDrawer: () => {},
    leave: async () => {},
  };
  return { screen, store, model, stale };
}

function mountIn(component: object, props: object, screen: GameScreen) {
  const Host = defineComponent({ render: () => h(component, props) });
  return mount(Host, {
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
}

const entry = (n: number, kind: string, description: string, amount: string): LedgerRow => ({
  n,
  tick: n * 60,
  time: `2027-02-01T00:00:0${n}Z`,
  kind,
  subject: "x",
  description,
  amount,
  balance_after: "0.00",
});

/** History reads answer 500 from now on. */
function failHistory(): void {
  vi.stubGlobal(
    "fetch",
    vi.fn(
      async () =>
        new Response(
          JSON.stringify({ api: 1, error: { code: "internal_error", message: "boom" } }),
          { status: 500, headers: { "Content-Type": "application/json" } },
        ),
    ),
  );
}

/** The history reads fetch has answered. */
function historyReads(): number {
  const calls = (fetch as unknown as { mock: { calls: unknown[][] } }).mock.calls;
  return calls.filter(([path]) => String(path).includes("/history/")).length;
}

beforeEach(() => {
  vi.stubGlobal(
    "fetch",
    vi.fn(
      async () =>
        new Response(JSON.stringify({ api: 1, samples: [] }), {
          headers: { "Content-Type": "application/json" },
        }),
    ),
  );
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  document.body.innerHTML = "";
});

describe("the Costs tab", () => {
  it("shows no recurring expense as a row, its totals still shown", async () => {
    const { screen } = screenFor({ parts: loaded() });
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const rows = w.findAll('table[data-table="expenses"] tbody tr');
    expect(rows.map((r) => r.findAll("td").map((td) => td.text()))).toEqual([
      ["No recurring expenses.", ""],
      ["Expenses total", "$0.00"],
      ["Total monthly cost", "$40.00"],
    ]);
    expect(w.find('[data-figure="unbilled"]').text()).toBe("$12.34");
    expect(w.find(".empty-state").text()).toBe(
      "No money has moved yet. Revenue, hosting and expenses are entered at each billing.",
    );
  });

  it("lists the ledger newest first, signed, an unknown kind as its code", async () => {
    const ledger = [
      entry(1, "subscription_revenue", "Shops", "490.00"),
      entry(2, "hosting_charge", "App server", "-15.00"),
      entry(3, "refund", "Something new", "-1.50"),
    ];
    const { screen } = screenFor({ ledger, parts: loaded() });
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const rows = w.findAll('table[data-table="ledger"] tbody tr');
    const time = rows[0]?.findAll("td")[0];
    expect(time?.get("span[aria-hidden=true]").text()).toBe("02-01 00:00:03");
    expect(time?.get("span.visually-hidden").text()).toBe("Mon 2027-02-01 · 00:00:03 UTC");
    expect(rows.map((r) => r.findAll("td").map((td) => td.text()))).toEqual([
      ["02-01 00:00:03Mon 2027-02-01 · 00:00:03 UTC", "refund", "Something new", "−$1.50"],
      ["02-01 00:00:02Mon 2027-02-01 · 00:00:02 UTC", "Hosting charge", "App server", "−$15.00"],
      ["02-01 00:00:01Mon 2027-02-01 · 00:00:01 UTC", "Subscription revenue", "Shops", "+$490.00"],
    ]);
    expect(rows[0]?.findAll("td")[1]?.find("span.data").exists()).toBe(true);
    expect(rows[1]?.findAll("td")[1]?.find("span.data").exists()).toBe(false);
  });

  it("shows a failed ledger with Try again, disabled while reconnecting", async () => {
    const parts = loaded();
    parts.ledger = { status: "failed", error: new ApiError(500, "internal_error", "boom") };
    const { screen, store, model } = screenFor({ parts, connection: "reconnecting" });
    const reread = vi.spyOn(store, "reread");
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const error = w.find(".load-error");
    expect(error.text()).toContain("Could not load the ledger.");
    const button = error.get("button");
    expect(button.attributes("aria-disabled")).toBe("true");
    expect(error.find(".field-hint").text()).toBe("Reconnecting…");
    await button.trigger("click");
    expect(reread).not.toHaveBeenCalled();
    model.connection = "connected";
    await flushPromises();
    await w.get(".load-error button").trigger("click");
    expect(reread).toHaveBeenCalledWith("ledger");
  });

  it.each([
    ["connecting", "Connecting…"],
    ["reconnecting", "Reconnecting…"],
    ["unreachable", "Reconnecting…"],
  ] as const)(
    "disables a failed ledger's and chart's Try again while %s, described by %s",
    async (connection, words) => {
      failHistory();
      const parts = loaded();
      parts.ledger = { status: "failed", error: new ApiError(500, "internal_error", "boom") };
      const { screen, store, model } = screenFor({ parts });
      const reread = vi.spyOn(store, "reread");
      const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
      await flushPromises();
      expect(w.get(".chart-message button").attributes("aria-disabled")).toBeUndefined();
      expect(w.find(".chart-message .field-hint").exists()).toBe(false);
      expect(w.find(".load-error .field-hint").exists()).toBe(false);
      model.connection = connection;
      await flushPromises();
      const ledgerRetry = w.get(".load-error button");
      expect(ledgerRetry.attributes("aria-disabled")).toBe("true");
      const ledgerHint = document.getElementById(ledgerRetry.attributes("aria-describedby")!);
      expect(ledgerHint?.textContent).toBe(words);
      expect(ledgerHint?.classList.contains("field-hint")).toBe(true);
      await ledgerRetry.trigger("click");
      expect(reread).not.toHaveBeenCalled();
      const chartRetry = w.get(".chart-message button");
      expect(chartRetry.attributes("aria-disabled")).toBe("true");
      // A visible hint under the chart's Try again, describing it.
      const chartHint = w.get(".chart-message .field-hint");
      expect(chartHint.text()).toBe(words);
      expect(chartHint.classes()).not.toContain("visually-hidden");
      expect(chartRetry.attributes("aria-describedby")).toBe(chartHint.attributes("id"));
      const reads = historyReads();
      await chartRetry.trigger("click");
      await flushPromises();
      expect(historyReads()).toBe(reads);
    },
  );

  it.each([
    ["in Game left", { connection: "left" }],
    ["once ended", { status: "ended", connection: "ended" }],
    ["once ended, whatever the connection", { status: "ended", connection: "reconnecting" }],
  ] as const)("reads a failed ledger and chart %s, with no hint", async (_, over) => {
    failHistory();
    const parts = loaded();
    parts.ledger = { status: "failed", error: new ApiError(500, "internal_error", "boom") };
    const { screen, store } = screenFor({ parts, ...over });
    const reread = vi.spyOn(store, "reread").mockImplementation(() => {});
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    expect(historyReads()).toBe(1);
    const ledgerRetry = w.get(".load-error button");
    expect(ledgerRetry.attributes("aria-disabled")).toBeUndefined();
    expect(ledgerRetry.attributes("aria-describedby")).toBeUndefined();
    expect(w.find(".load-error .field-hint").exists()).toBe(false);
    await ledgerRetry.trigger("click");
    expect(reread).toHaveBeenCalledWith("ledger");
    const retry = w.get(".chart-message button");
    expect(retry.attributes("aria-disabled")).toBeUndefined();
    expect(w.find(".chart-message .field-hint").exists()).toBe(false);
    await retry.trigger("click");
    await flushPromises();
    expect(historyReads()).toBe(2);
  });

  it("marks the figures not current, the tables keeping their values", async () => {
    const { screen, stale } = screenFor({ parts: loaded() });
    stale.value = true;
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    for (const name of ["monthly", "unbilled"]) {
      const fig = w.get(`[data-figure="${name}"]`);
      expect(fig.attributes("data-stale")).toBe("true");
      expect(fig.element.parentElement?.textContent).toContain(" · last known");
    }
    expect(w.find('table[data-table="hosting"] tbody tr td:last-child').text()).toBe("$15.00");
  });
});

describe("the Customers tab", () => {
  it.each(["connecting", "reconnecting", "unreachable"] as const)(
    "disables a failed chart's Try again while %s",
    async (connection) => {
      failHistory();
      const { screen, model } = screenFor({ parts: loaded() });
      const w = mountIn(CustomersTab, { request: { tab: "customers" } }, screen);
      await flushPromises();
      const retries = () => w.findAll(".chart-message button");
      expect(retries().length).toBeGreaterThan(0);
      for (const b of retries()) expect(b.attributes("aria-disabled")).toBeUndefined();
      model.connection = connection;
      await flushPromises();
      for (const b of retries()) expect(b.attributes("aria-disabled")).toBe("true");
      const reads = historyReads();
      await retries()[0]!.trigger("click");
      await flushPromises();
      expect(historyReads()).toBe(reads);
    },
  );

  it.each([
    ["once ended", { status: "ended", connection: "ended" }],
    ["in Game left", { connection: "left" }],
  ] as const)("keeps the charts readable %s, their Try again enabled", async (_, over) => {
    failHistory();
    const { screen } = screenFor({ parts: loaded(), ...over });
    const w = mountIn(CustomersTab, { request: { tab: "customers" } }, screen);
    await flushPromises();
    const reads = historyReads();
    expect(reads).toBeGreaterThan(0);
    const retry = w.findAll(".chart-message button")[0]!;
    expect(retry.attributes("aria-disabled")).toBeUndefined();
    await retry.trigger("click");
    await flushPromises();
    expect(historyReads()).toBe(reads + 1);
  });

  it("shows zero as a value, a negative cash, and the overdraft as the bankruptcy bound", async () => {
    const { screen } = screenFor({});
    const w = mountIn(CustomersTab, { request: { tab: "customers" } }, screen);
    await flushPromises();
    expect(w.get('[data-figure="customers"]').text()).toBe("0");
    expect(w.get('[data-figure="segment-shops"]').text()).toBe("0");
    expect(w.get('[data-figure="segment-shops"]').attributes("aria-label")).toBe("0 customers");
    expect(w.get('[data-fact="price"]').text()).toBe("$1,250.00 a month per customer");
    expect(w.get('[data-fact="local-time"]').text()).toBe("04:30 (UTC-05:00)");
    expect(w.get('[data-figure="cash"]').text()).toBe("−$120.00");
    expect(w.get('[data-fact="overdraft"]').text()).toBe("$500.00");
    expect(w.get('[data-part="bankruptcy"]').text()).toBe(
      "Bankruptcy if cash falls below −$500.00: the game is lost.",
    );
    expect(document.body.textContent).not.toMatch(/satisf/i);
  });

  it("opens an unknown segment at the top, focus left where it was", async () => {
    const { screen } = screenFor({});
    const scroller = document.createElement("div");
    scroller.className = "layout-rail-scroll";
    scroller.scrollTop = 40;
    document.body.append(scroller);
    const Host = defineComponent({
      render: () => h(CustomersTab, { request: { tab: "customers", segment: "nowhere" } }),
    });
    mount(Host, {
      global: { provide: { [gameScreenKey as symbol]: screen } },
      attachTo: scroller,
    });
    await flushPromises();
    expect(scroller.scrollTop).toBe(0);
    expect(document.activeElement).toBe(document.body);
  });

  /**
   * Opens the tab at the segment inside a rail scroller, from a map stand-in
   * that holds focus; the section sits 120 below the scroller's top.
   */
  async function openAt(activation: "click" | "keys") {
    const { screen } = screenFor({});
    const mapNode = document.createElement("button");
    document.body.append(mapNode);
    mapNode.focus();
    const scroller = document.createElement("div");
    scroller.className = "layout-rail-scroll";
    scroller.scrollTop = 40;
    document.body.append(scroller);
    vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (
      this: HTMLElement,
    ) {
      return new DOMRect(0, this.id === "segment-shops" ? 120 : 0, 0, 0);
    });
    const Host = defineComponent({
      render: () =>
        h(CustomersTab, { request: { tab: "customers", segment: "shops", activation } }),
    });
    const w = mount(Host, {
      global: { provide: { [gameScreenKey as symbol]: screen } },
      attachTo: scroller,
    });
    await flushPromises();
    return { w, mapNode, scroller };
  }

  it("opens a segment clicked on the map at the top, focus on its heading", async () => {
    const { w, scroller } = await openAt("click");
    expect(scroller.scrollTop).toBe(160);
    expect(document.activeElement).toBe(w.get("#segment-shops h3").element);
  });

  it("opens a segment activated by the map's keys at the top, focus left on the map", async () => {
    const { mapNode, scroller } = await openAt("keys");
    expect(scroller.scrollTop).toBe(160);
    expect(document.activeElement).toBe(mapNode);
  });
});

function loaded(): GameModel["parts"] {
  return {
    state: { status: "loaded" },
    alerts: { status: "loaded" },
    actions: { status: "loaded" },
    notices: { status: "loaded" },
    alertLog: { status: "loaded" },
    ledger: { status: "loaded" },
  };
}
