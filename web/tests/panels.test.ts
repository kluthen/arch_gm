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
// @test-link [[rule_ui_holds_no_rule]]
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
  receivables: { total: "0.00", invoices: [] },
  upcoming: [],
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
    suppliers: ref({ at: "top" as const }),
    openSuppliers: () => {},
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
      "No money has moved yet. Revenue, invoices, hosting and expenses are entered as they fall due.",
    );
    // Every line due on the 1st: no row says when it is paid.
    expect(w.find('[data-part="due"]').exists()).toBe(false);
  });

  it("says when each expense is paid once one is not due on the 1st", async () => {
    const { screen, model } = screenFor({ parts: loaded() });
    model.state!.costs.recurring_expenses = [
      { id: "tools", label: "Tools", amount: "40.00", due: "first_of_month" },
      { id: "payroll", label: "Salaries", amount: "3000.00", due: "last_working_day" },
      { id: "rent", label: "Rent", amount: "900.00", due: "mid_month" as "first_of_month" },
    ];
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const dues = w.findAll('table[data-table="expenses"] [data-part="due"]');
    expect(dues.map((d) => d.text())).toEqual([
      "paid on the 1st",
      "paid on the last working day",
      "mid_month",
    ]);
    expect(dues[0]?.classes()).toEqual(expect.arrayContaining(["text-sm", "ink-2"]));
    expect(dues[1]?.find(".data").exists()).toBe(false);
    expect(dues[2]?.find(".data").exists()).toBe(true);
  });

  it("names v0.3's ledger kinds in words", async () => {
    const ledger = [
      entry(1, "invoice_payment", "Acme & Co", "3000.00"),
      entry(2, "refund", "Bakeries", "-49.00"),
      entry(3, "offer_payment", "Cafe deal", "500.00"),
    ];
    const { screen } = screenFor({ ledger, parts: loaded() });
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const kinds = w.findAll('table[data-table="ledger"] tbody tr').map((r) => r.findAll("td")[1]);
    expect(kinds.map((k) => k?.text())).toEqual(["Offer payment", "Refund", "Invoice payment"]);
    for (const k of kinds) expect(k?.find(".data").exists()).toBe(false);
  });

  it("lists the ledger newest first, signed, an unknown kind as its code", async () => {
    const ledger = [
      entry(1, "subscription_revenue", "Shops", "490.00"),
      entry(2, "hosting_charge", "App server", "-15.00"),
      entry(3, "chargeback", "Something new", "-1.50"),
    ];
    const { screen } = screenFor({ ledger, parts: loaded() });
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const rows = w.findAll('table[data-table="ledger"] tbody tr');
    const time = rows[0]?.findAll("td")[0];
    expect(time?.get("span[aria-hidden=true]").text()).toBe("02-01 00:00:03");
    expect(time?.get("span.visually-hidden").text()).toBe("Mon 2027-02-01 · 00:00:03 UTC");
    expect(rows.map((r) => r.findAll("td").map((td) => td.text()))).toEqual([
      ["02-01 00:00:03Mon 2027-02-01 · 00:00:03 UTC", "chargeback", "Something new", "−$1.50"],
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

  // @test-link [[specification_game_screen_modes]]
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

  // @test-link [[specification_game_screen_modes]]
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

  // @test-link [[rule_player_view_costs_block]]
  it("shows a box on a site as owned, with no hosting charge, its size as any row", async () => {
    const { screen, model } = screenFor({ parts: loaded(), selectedBox: "db" });
    model.state!.costs.boxes = [
      { id: "app", price_per_month: "15.00" },
      { id: "db", price_per_month: "0.00", owned: true },
    ];
    model.state!.costs.hosting_per_month = "15.00";
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const rows = w.findAll('table[data-table="hosting"] tbody tr');
    expect(rows.map((r) => r.findAll("td").map((td) => td.text()))).toEqual([
      ["App server", "vm-1", "$15.00"],
      ["Selected: Database", "db-1", "Owned, no hosting charge"],
      ["Hosting total", "", "$15.00"],
    ]);
    const owned = rows[1]!.findAll("td")[2]!;
    expect(owned.classes()).toContain("num");
    expect(owned.get("span.ink-2").text()).toBe("Owned, no hosting charge");
    expect(rows[1]!.attributes("data-selected")).toBe("true");
    expect(rows[0]!.find("span.ink-2").exists()).toBe(false);
  });

  // @test-link [[rule_player_view_costs_block]]
  it("lists the service fees in the block's order, between the share bar and the expenses, with no total", async () => {
    const { screen, model } = screenFor({ parts: loaded(), selectedBox: "app" });
    model.state!.costs.service_fees = [
      { subject: "office-line", label: "Office internet line", amount: "45.00" },
      { subject: "app", label: "App server support contract", amount: "25.00" },
    ];
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const tables = w
      .findAll('[data-part="bill"] > *')
      .map((e) => e.attributes("data-table") ?? e.classes().join(" "));
    expect(tables).toEqual(["hosting", "share-bar", "service-fees", "expenses"]);
    const fees = w.get('table[data-table="service-fees"]');
    expect(fees.get("caption").text()).toBe("Service fees");
    expect(fees.find("caption .term").exists()).toBe(true);
    expect(fees.findAll("th").map((t) => t.text())).toEqual(["Service", "Per month"]);
    expect(fees.findAll("th")[1]!.classes()).toContain("num");
    expect(fees.findAll("tbody tr").map((r) => r.findAll("td").map((td) => td.text()))).toEqual([
      ["Office internet line", "$45.00"],
      ["App server support contract", "$25.00"],
    ]);
    expect(fees.find("tr.row-total").exists()).toBe(false);
    // The share bar: each box, then each fee, then the expenses.
    const bar = w.findAll(".share-bar i");
    expect(bar.map((i) => i.attributes("data-key"))).toEqual([
      "app",
      "db",
      "fee-0",
      "fee-1",
      "expenses",
    ]);
    expect(bar.map((i) => i.attributes("data-selected"))).toEqual([
      "true",
      undefined,
      undefined,
      undefined,
      undefined,
    ]);
    expect((bar[2]!.element as HTMLElement).style.flexGrow).toBe("45");
  });

  it.each([
    ["without a hardware block", undefined],
    ["with no fee paid", []],
  ])("shows no service fees table %s", async (_, fees) => {
    const { screen, model } = screenFor({ parts: loaded() });
    if (fees !== undefined) model.state!.costs.service_fees = fees;
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    expect(w.find('table[data-table="service-fees"]').exists()).toBe(false);
    expect(w.text()).not.toContain("Service fees");
  });

  it("names the hardware's ledger kinds in words", async () => {
    const ledger = [
      entry(1, "hardware_purchase", "2 × Disk 2 TB", "-180.00"),
      entry(2, "travel", "Trip to The office", "-6.00"),
      entry(3, "remote_hands_fee", "Remote hands at The office", "-30.00"),
      entry(4, "contractor_fee", "Contractor at The office", "-120.00"),
      entry(5, "service_fee", "Office internet line", "-45.00"),
    ];
    const { screen } = screenFor({ ledger, parts: loaded() });
    const w = mountIn(CostsTab, { request: { tab: "costs" } }, screen);
    await flushPromises();
    const kinds = w.findAll('table[data-table="ledger"] tbody tr').map((r) => r.findAll("td")[1]);
    expect(kinds.map((k) => k?.text())).toEqual([
      "Service fee",
      "Contractor fee",
      "Remote hands fee",
      "Travel",
      "Hardware purchase",
    ]);
    for (const k of kinds) expect(k?.find(".data").exists()).toBe(false);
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
  // @test-link [[specification_game_screen_modes]]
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

  // @test-link [[rule_ui_reads_player_view_only]]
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

  // @test-link [[ui_game_screen_regions]]
  it("opens a segment clicked on the map at the top, focus on its heading", async () => {
    const { w, scroller } = await openAt("click");
    expect(scroller.scrollTop).toBe(160);
    expect(document.activeElement).toBe(w.get("#segment-shops h3").element);
  });

  // @test-link [[ui_game_screen_regions]]
  it("opens a segment activated by the map's keys at the top, focus left on the map", async () => {
    const { mapNode, scroller } = await openAt("keys");
    expect(scroller.scrollTop).toBe(160);
    expect(document.activeElement).toBe(mapNode);
  });
});

// --- v0.3: segments by kind, accounts, signals, the next 30 days, receivables --------

type Seg = State["segments"][number];
type Acc = NonNullable<Seg["accounts"]>[number];

const account = (id: string, over: Partial<Acc> = {}): Acc => ({
  id,
  label: id.toUpperCase(),
  users: 120,
  contract_value: "12000.00",
  term_months: 12,
  term_start: "2026-06-01T00:00:00Z",
  renewal: "2027-06-01T00:00:00Z",
  invoicing: "quarterly",
  payment_terms_days: 60,
  status: "active",
  ...over,
});

const bakeries: Seg = {
  id: "bakeries",
  label: "Bakeries",
  price_per_month: "49.00",
  utc_offset: "+01:00",
  customers: 10,
  kind: "self_serve",
  active: true,
  mrr: "490.00",
  billing_period: "month",
  won: 12,
  won_acquisition: 0,
  won_push: 12,
  won_offer: 0,
  lost_unhappy: 0,
  lost_other: 0,
  customers_start: 10,
};

const firms = (accounts: Acc[], over: Partial<Seg> = {}): Seg => ({
  id: "firms",
  label: "Accounting firms",
  price_per_month: "0.00",
  utc_offset: "-05:00",
  customers: accounts.filter((a) => a.status === "active").length,
  kind: "contract",
  active: true,
  mrr: "1000.00",
  won: 0,
  won_acquisition: 0,
  won_push: 0,
  won_offer: 0,
  lost_unhappy: 0,
  lost_other: 0,
  customers_start: accounts.length,
  accounts,
  ...over,
});

/** The Customers tab over a v0.3 state: the given segments, receivables and upcoming rows. */
async function customersOf(over: Partial<State>, model: Partial<GameModel> = {}) {
  const made = screenFor(model);
  Object.assign(
    made.model.state!,
    { receivables: { total: "0.00", invoices: [] }, upcoming: [] },
    over,
  );
  const w = mountIn(CustomersTab, { request: { tab: "customers" } }, made.screen);
  await flushPromises();
  return { w, ...made };
}

const hello = (...names: string[]) =>
  ({ observables: names.map((name) => ({ name })) }) as unknown as GameModel["hello"];
const frame = (figures: Record<string, unknown>) =>
  ({ type: "frame", segments: {}, ...figures }) as unknown as GameModel["frame"];

describe("the Customers tab's v0.3 parts", () => {
  beforeEach(() => {
    document.documentElement.style.setProperty("--account-list-initial", "5");
    document.documentElement.style.setProperty("--upcoming-initial", "10");
  });
  afterEach(() => {
    document.documentElement.style.removeProperty("--account-list-initial");
    document.documentElement.style.removeProperty("--upcoming-initial");
  });

  it("shows each segment's kind, price, MRR and customers won from pushes", async () => {
    const yearly: Seg = {
      ...bakeries,
      id: "cafes",
      label: "Cafes",
      billing_period: "year",
      annual_price: "490.00",
      won_push: 0,
    };
    const { w, model } = await customersOf({
      segments: [
        bakeries,
        yearly,
        firms([account("acme")]),
        { ...bakeries, id: "x", kind: "new_kind" },
      ],
    });
    const seg = (id: string) => w.get(`section#segment-${id}`);
    expect(seg("bakeries").get(".kind-tag").text()).toBe("SELF-SERVE");
    expect(seg("firms").get(".kind-tag").text()).toBe("CONTRACT");
    expect(seg("x").get(".kind-tag").text()).toBe("new_kind");
    expect(seg("bakeries").get('[data-fact="price"]').text()).toBe("$49.00 a month per customer");
    expect(seg("cafes").get('[data-fact="price"]').text()).toBe("$490.00 a year per customer");
    expect(seg("bakeries").get('[data-fact="mrr"]').text()).toBe("$490.00");
    expect(seg("bakeries").get('[data-fact="won-push"]').text()).toBe("12");
    expect(seg("cafes").get('[data-fact="won-push"]').text()).toBe("0");
    // A contract segment: its accounts as its figure, no price, no pushes.
    expect(w.get('[data-figure="segment-firms"]').text()).toBe("1 account");
    expect(seg("firms").find('[data-fact="price"]').exists()).toBe(false);
    expect(seg("firms").find('[data-fact="won-push"]').exists()).toBe(false);
    expect(seg("firms").get('figcaption [data-part="caption"]').text()).toBe(
      "Accounts in Accounting firms",
    );
    // The segment's MRR follows the frames' <segment>.mrr once one carries it.
    model.frame = frame({ "bakeries.mrr": "539.00" });
    await flushPromises();
    expect(seg("bakeries").get('[data-fact="mrr"]').text()).toBe("$539.00");
  });

  it("lists a contract segment's accounts soonest renewal first, with their outlook", async () => {
    const { w } = await customersOf({
      segments: [
        firms([
          account("later", {
            label: "Later Ltd",
            renewal: "2027-09-01T00:00:00Z",
            outlook: "on_track",
          }),
          account("acme", {
            label: "Acme & Co",
            renewal: "2027-06-01T00:00:00Z",
            outlook: "at_risk",
          }),
          account("fresh", {
            label: "Fresh",
            renewal: "2027-12-01T00:00:00Z",
            term_months: 1,
            invoicing: "monthly",
            payment_terms_days: 0,
          }),
        ]),
      ],
    });
    const items = w.findAll("#accounts-firms li.account-item");
    expect(items.map((i) => i.get(".account-name").text())).toEqual([
      "Acme & Co",
      "Later Ltd",
      "Fresh",
    ]);
    const [acme, later, fresh] = items;
    expect(acme?.get('[data-part="outlook"]').text()).toBe("Renewal outlook: △ AT RISK");
    expect(acme?.get('[data-part="outlook"]').classes()).toEqual(["chip", "chip-warn"]);
    expect(acme?.get('[data-part="outlook"] .visually-hidden').text()).toBe("Renewal outlook:");
    expect(later?.get('[data-part="outlook"]').text()).toBe("Renewal outlook: ○ ON TRACK");
    expect(later?.get('[data-part="outlook"]').classes()).toEqual(["chip", "chip-info"]);
    expect(fresh?.find('[data-part="outlook"]').exists()).toBe(false);
    expect(acme?.get('[data-fact="users"]').text()).toBe("120");
    expect(acme?.get('[data-fact="contract-value"]').text()).toBe("$12,000.00 a year");
    expect(acme?.get('[data-fact="term"]').text()).toBe("12 months, renews Tue 2027-06-01");
    expect(acme?.get('[data-fact="invoicing"]').text()).toBe("Quarterly, net 60");
    expect(fresh?.get('[data-fact="term"]').text()).toBe("1 month, renews Wed 2027-12-01");
    expect(fresh?.get('[data-fact="invoicing"]').text()).toBe("Monthly, net 0");
    // The account terms are marked on the panel's first account only.
    expect(acme?.findAll("[data-term]").length).toBe(5);
    expect(later?.findAll("[data-term]").length).toBe(0);
    expect(w.get('[data-part="accounts"] .field-hint').text()).toBe(
      "Soonest renewal first. An account's outlook shows 30 days before its renewal.",
    );
    expect(w.find('[data-part="show-all"]').exists()).toBe(false);
    expect(w.find('[data-part="lost-accounts"]').exists()).toBe(false);
  });

  it("shows five accounts, then all on Show all, kept while the game screen is open", async () => {
    const accounts = [1, 2, 3, 4, 5, 6].map((n) =>
      account(`a${n}`, { renewal: `2027-0${n}-01T00:00:00Z` }),
    );
    const { w, screen } = await customersOf({ segments: [firms(accounts)] });
    expect(w.findAll("#accounts-firms li")).toHaveLength(5);
    const button = w.get('[data-part="show-all"]');
    expect(button.text()).toBe("Show all 6 accounts");
    expect(button.attributes("aria-expanded")).toBe("false");
    expect(button.attributes("aria-controls")).toBe("accounts-firms");
    await button.trigger("click");
    expect(w.findAll("#accounts-firms li")).toHaveLength(6);
    expect(w.get('[data-part="show-all"]').text()).toBe("Show fewer");
    expect(w.get('[data-part="show-all"]').attributes("aria-expanded")).toBe("true");
    // The tab mounted again, on the same game screen.
    w.unmount();
    const again = mountIn(CustomersTab, { request: { tab: "customers" } }, screen);
    await flushPromises();
    expect(again.findAll("#accounts-firms li")).toHaveLength(6);
  });

  it("lists lost accounts apart, the most recent loss first, with its date and cause", async () => {
    const lost = (id: string, at: string, cause: string) => {
      const { renewal: _renewal, ...left } = account(id, {
        label: id,
        status: "lost",
        lost_at: at,
        cause: cause as "unhappy",
      });
      void _renewal;
      return left;
    };
    const { w } = await customersOf({
      segments: [
        firms([
          lost("old", "2027-01-15T00:00:00Z", "unhappy"),
          lost("recent", "2027-02-01T00:00:00Z", "other"),
          lost("odd", "2027-01-20T00:00:00Z", "merged"),
        ]),
      ],
    });
    expect(w.get('[data-part="no-account"]').text()).toBe(
      "No active account. Accounts join only through offers.",
    );
    expect(w.get('[data-part="lost-accounts"] h5').text()).toBe("Lost");
    const items = w.findAll("#lost-accounts-firms li.account-item.account-lost");
    expect(items.map((i) => i.get(".account-loss").text())).toEqual([
      "Lost Mon 2027-02-01 · for other reasons",
      "Lost Wed 2027-01-20 · merged",
      "Lost Fri 2027-01-15 · unhappy with the service",
    ]);
    expect(items[1]?.find(".account-loss .data").text()).toBe("merged");
    expect(items[0]?.find(".chip").exists()).toBe(false);
    expect(items[0]?.find("dl").exists()).toBe(false);
  });

  it("says a contract segment without accounts has none", async () => {
    const { w } = await customersOf({ segments: [firms([])] });
    expect(w.get('[data-part="no-account"]').text()).toBe(
      "No accounts. Accounts join only through offers.",
    );
    expect(w.get('[data-figure="segment-firms"]').text()).toBe("0 accounts");
  });

  it("shows tickets and social mentions only when hello lists them, not yet known before a frame", async () => {
    const { w, model, stale } = await customersOf(
      { segments: [bakeries, firms([account("acme")])] },
      { hello: hello("customers", "bakeries.tickets", "social") },
    );
    expect(w.find('section#segment-firms [data-part="tickets"]').exists()).toBe(false);
    const tickets = w.get('[data-figure="tickets-bakeries"]');
    expect(tickets.text()).toBe("not yet known");
    expect(tickets.attributes("data-unknown")).toBe("true");
    expect(tickets.attributes("aria-label")).toBe(
      "Support tickets in the last hour: not yet known",
    );
    expect(w.get('[data-figure="social"]').attributes("aria-label")).toBe(
      "Social mentions in the last hour: not yet known",
    );
    // Not yet known is never marked as last known.
    stale.value = true;
    await flushPromises();
    expect(w.get('[data-figure="social"]').attributes("data-stale")).toBeUndefined();
    stale.value = false;
    model.frame = frame({ "bakeries.tickets": 4, social: 1 });
    await flushPromises();
    expect(w.get('[data-figure="tickets-bakeries"]').text()).toBe("4");
    expect(w.get('[data-figure="tickets-bakeries"]').attributes("data-unknown")).toBeUndefined();
    expect(w.get('[data-figure="tickets-bakeries"]').attributes("aria-label")).toBe(
      "4 support tickets in the last hour",
    );
    expect(w.get('[data-figure="social"]').attributes("aria-label")).toBe(
      "1 mention in the last hour",
    );
    expect(w.get('section#segment-bakeries [data-part="tickets"] .text-sm').text()).toBe(
      "Support tickets, last hour",
    );
    expect(w.findAll('figcaption [data-part="caption"]').map((c) => c.text())).toEqual([
      "Customers",
      "Support tickets from Bakeries, last hour",
      "Customers in Bakeries",
      "Accounts in Accounting firms",
      "Social mentions, last hour",
      "MRR",
      "Cash",
    ]);
    stale.value = true;
    await flushPromises();
    expect(w.get('[data-figure="social"]').attributes("data-stale")).toBe("true");
    expect(w.get('section#segment-bakeries [data-fact="mrr"]').text()).toBe("$490.00 · last known");
  });

  // @test-link [[rule_ui_reads_player_view_only]]
  it("leaves the signals out when hello does not list them", async () => {
    const { w } = await customersOf({ segments: [bakeries] }, { hello: hello("customers") });
    expect(w.find('[data-part="tickets"]').exists()).toBe(false);
    expect(w.find('[data-figure="social"]').exists()).toBe(false);
  });

  const row = (n: number, over: Partial<State["upcoming"][number]> = {}) => ({
    date: `2027-01-${String(n).padStart(2, "0")}T00:00:00Z`,
    kind: "subscription_revenue" as const,
    subject: "bakeries",
    label: `Bakeries, billing day ${n}`,
    amount: "49.00",
    estimate: true,
    ...over,
  });

  it("lists the next 30 days signed, labelled, estimates marked, ten then all", async () => {
    const upcoming = [
      row(5),
      row(6, {
        kind: "invoice_payment",
        subject: "acme",
        label: "Acme & Co",
        amount: "3000.00",
        estimate: false,
      }),
      row(7, {
        kind: "recurring_expense",
        subject: "payroll",
        label: "Salaries",
        amount: "-3000.00",
        estimate: false,
      }),
      row(8, {
        kind: "new_kind" as "hosting_charge",
        label: "Something",
        amount: "-1.00",
        estimate: false,
      }),
      ...[9, 10, 11, 12, 13, 14, 15, 16].map((n) => row(n)),
    ];
    const { w } = await customersOf({ segments: [bakeries], upcoming });
    const cells = () =>
      w
        .findAll('table[data-table="upcoming"] tbody tr')
        .map((r) => r.findAll("td").map((td) => td.text()));
    expect(cells()).toHaveLength(10);
    expect(cells().slice(0, 4)).toEqual([
      ["Tue 2027-01-05", "Subscription revenue: Bakeries, billing day 5", "+$49.00 estimate"],
      ["Wed 2027-01-06", "Invoice payment: Acme & Co", "+$3,000.00"],
      ["Thu 2027-01-07", "Recurring expense: Salaries", "−$3,000.00"],
      ["Fri 2027-01-08", "new_kind: Something", "−$1.00"],
    ]);
    const tr = w.findAll('table[data-table="upcoming"] tbody tr');
    expect(tr[0]?.get(".estimate").text()).toBe("estimate");
    expect(tr[1]?.find(".estimate").exists()).toBe(false);
    expect(tr[3]?.findAll("td")[1]?.find(".data").text()).toBe("new_kind");
    expect(w.findAll('table[data-table="upcoming"] th').map((t) => t.text())).toEqual([
      "Date",
      "Movement",
      "Amount",
    ]);
    const more = w.get('[data-part="show-all-upcoming"]');
    expect(more.text()).toBe("Show all 12 movements");
    await more.trigger("click");
    expect(cells()).toHaveLength(12);
    expect(w.get('[data-part="show-all-upcoming"]').text()).toBe("Show fewer");
  });

  it("words a service fee as any movement, its label as sent", async () => {
    const fee = (label: string, subject: string) =>
      row(1, {
        date: "2027-02-01T00:00:00Z",
        kind: "service_fee" as const,
        subject,
        label,
        amount: "-45.00",
        estimate: false,
      });
    const upcoming = [
      fee("Office internet line", "office-line"),
      fee("App server support contract", "app"),
    ];
    const { w } = await customersOf({ segments: [bakeries], upcoming });
    const tr = w.findAll('table[data-table="upcoming"] tbody tr');
    expect(tr.map((r) => r.findAll("td").map((td) => td.text()))).toEqual([
      ["Mon 2027-02-01", "Service fee: Office internet line", "−$45.00"],
      ["Mon 2027-02-01", "Service fee: App server support contract", "−$45.00"],
    ]);
    expect(tr[0]?.find(".data").exists()).toBe(false);
    expect(tr[0]?.find(".estimate").exists()).toBe(false);
  });

  it("dates a movement by its UTC day, whatever the browser's zone", async () => {
    const { w } = await customersOf({ segments: [bakeries], upcoming: [row(29)] });
    expect(w.get('table[data-table="upcoming"] td').text()).toBe("Fri 2027-01-29");
    expect(w.find('[data-part="show-all-upcoming"]').exists()).toBe(false);
  });

  it("says nothing is due when the next 30 days are empty, and leaves the receivables out without a contract", async () => {
    const { w } = await customersOf({ segments: [bakeries] });
    expect(w.findAll(".empty-state").map((e) => e.text())).toEqual([
      "Nothing is due in the next 30 days.",
    ]);
    expect(w.find('[data-figure="receivables"]').exists()).toBe(false);
  });

  it("lists the receivables soonest due first, each account by its label, with the total as sent", async () => {
    const lostOne = account("gone", {
      label: "Gone Inc",
      status: "lost",
      lost_at: "2027-01-02T00:00:00Z",
      cause: "other",
    });
    const invoice = (acc: string, due: string, amount = "3000.00", segment = "firms") => ({
      segment,
      account: acc,
      amount,
      issued: "2027-01-01T00:00:00Z",
      due,
    });
    const { w } = await customersOf({
      segments: [firms([account("acme", { label: "Acme & Co" }), lostOne])],
      receivables: {
        total: "9999.00",
        invoices: [
          invoice("acme", "2027-03-02T00:00:00Z"),
          invoice("gone", "2027-02-01T00:00:00Z", "750.00"),
          invoice("ghost", "2027-03-02T00:00:00Z", "1.00"),
        ],
      },
    });
    expect(w.get('[data-figure="receivables"]').text()).toBe("$9,999.00");
    const rows = w.findAll('table[data-table="receivables"] tbody tr');
    expect(rows.map((r) => r.findAll("td").map((td) => td.text()))).toEqual([
      ["Gone Inc", "$750.00", "Fri 2027-01-01", "Mon 2027-02-01"],
      ["Acme & Co", "$3,000.00", "Fri 2027-01-01", "Tue 2027-03-02"],
      ["ghost", "$1.00", "Fri 2027-01-01", "Tue 2027-03-02"],
    ]);
    expect(rows[2]?.find("td .data").text()).toBe("ghost");
    expect(rows[0]?.find("td .data").exists()).toBe(false);
  });

  it("names the segment after the account when the game has several contract segments, and says none is waiting", async () => {
    const other = firms([account("acme", { label: "Acme & Co" })], {
      id: "law",
      label: "Law firms",
    });
    const { w } = await customersOf({
      segments: [firms([account("acme", { label: "Acme & Co" })]), other],
      receivables: {
        total: "1.00",
        invoices: [
          {
            segment: "law",
            account: "acme",
            amount: "1.00",
            issued: "2027-01-01T00:00:00Z",
            due: "2027-01-31T00:00:00Z",
          },
        ],
      },
    });
    const cell = w.get('table[data-table="receivables"] tbody td');
    expect(cell.text()).toBe("Acme & Co · Law firms");
    expect(cell.get(".ink-2").text()).toBe(" · Law firms".trim());

    const empty = await customersOf({ segments: [firms([])] });
    expect(empty.w.get('[data-figure="receivables"]').text()).toBe("$0.00");
    expect(empty.w.findAll(".empty-state").map((e) => e.text())).toContain(
      "No invoice is waiting to be paid.",
    );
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
