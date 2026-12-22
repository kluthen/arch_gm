// The Part Row and the Repair Form (screens/site, Part Row and Repair
// Form) on ui-hardware's state: a part's name, model facts and status (a
// null status "not known", never working), its repair ticket's and
// pending swap's waits, More info, exactly the listing's actions (absent
// while watching), Open repair ticket asking the screen for the Suppliers
// drawer and sending nothing; the form's doers in the listing's order with
// the server's delay and cost, the default first and checked (the office's
// self, remote hands and contractor, the colo's self and contractor), its
// summary, one send on confirm, a refusal in words never resent, the
// listing's re-read, and a line's subscription.
// @test-link [[req_ui_sites_and_hardware]]
import { flushPromises, mount } from "@vue/test-utils";
import { computed, defineComponent, h, nextTick, ref, type PropType } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { ActionEntry } from "../src/actions";
import type { Actions, State } from "../src/api/types.gen";
import PartRow from "../src/components/rail/PartRow.vue";
import {
  gameMode,
  gameScreenKey,
  tryAgainWait,
  type GameScreen,
  type Mode,
  type SuppliersRequest,
} from "../src/gameScreen";
import { hardwarePart, type HardwarePart } from "../src/hardware";
import {
  curveRows,
  doerCost,
  doerWhen,
  doerWho,
  modelFigures,
  partName,
  statusChip,
  summary,
  withArticle,
} from "../src/partRow";
import { SpeedTracker } from "../src/speed";
import { GameStore } from "../src/stores/game";
import { uiHardware, uiHardwareBoxes } from "./ui-hardware";

// ui-hardware's listing entries an hour in, as archgm author actions --json
// prints them with every hardware action available (the colo given a spare
// disk for d3's swap): the server's doers, delays and costs.
const swapD1: ActionEntry = {
  kind: "swap_part",
  target: "d1",
  target_kind: "part",
  label: "Swap Disk d1 of App server",
  params: {
    by: {
      type: "enum",
      values: [
        { id: "remote_hands", delay: 0, cost: "60.00" },
        { id: "self", delay: 2400, cost: "6.00" },
        { id: "contractor", delay: 0, cost: "90.00" },
      ],
      optional: true,
    },
    model: {
      type: "enum",
      values: [
        { id: "hdd-4tb-nas", label: "4 TB NAS hard drive", price: "110.00", lead_time: 259200 },
      ],
    },
  },
};
const ticketD1: ActionEntry = {
  kind: "open_ticket",
  target: "d1",
  target_kind: "part",
  label: "Open a repair ticket on Disk d1 of App server",
  params: {
    about: {
      type: "enum",
      values: [{ id: "down" }, { id: "slow" }, { id: "other" }],
      optional: true,
    },
  },
  supplier: {
    id: "vendor:support-nbd",
    kind: "vendor",
    label: "Next-business-day hardware support",
  },
  expected_by: "2027-01-04T17:00:00Z",
  cost: "0.00",
  cost_note: "included",
};
const swapD3: ActionEntry = {
  kind: "swap_part",
  target: "d3",
  target_kind: "part",
  label: "Swap Disk d3 of Database",
  params: {
    by: {
      type: "enum",
      values: [
        { id: "self", delay: 7200, cost: "20.00" },
        { id: "contractor", delay: 0, cost: "120.00" },
      ],
      optional: true,
    },
    model: {
      type: "enum",
      values: [
        { id: "hdd-4tb-nas", label: "4 TB NAS hard drive", price: "110.00", lead_time: 259200 },
      ],
    },
  },
};
const installOffice: ActionEntry = {
  kind: "install_part",
  target: "office",
  target_kind: "site",
  label: "Install a part at The office",
  params: {
    model: {
      type: "enum",
      values: [{ id: "isp-pro", label: "Pro internet line", price: "70.00", lead_time: 864000 }],
    },
  },
};

const clock = "2027-01-04T01:00:00Z";

function hardwareState(): State {
  return structuredClone({
    api: 1,
    view: "player",
    tick: 3600,
    time: clock,
    start: "2027-01-04T00:00:00Z",
    end: "2027-02-15T00:00:00Z",
    status: "running",
    until: null,
    held_by: [],
    scenario: { id: "ui-hardware", title: "", briefing: "", currency: "USD" },
    objectives: [],
    boxes: uiHardwareBoxes,
    lines: [],
    segments: [],
    ...uiHardware,
  }) as unknown as State;
}

const part = (s: State, id: string): HardwarePart => {
  const found = hardwarePart(s, id);
  if (found === undefined) throw new Error(`no part ${id}`);
  return found.part;
};

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

interface Posted {
  path: string;
  body: unknown;
}

function serve(answer: () => Response = () => json({ api: 1, tick: 3601 })) {
  const posted: Posted[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string, init?: RequestInit) => {
      if ((init?.method ?? "GET") === "POST") {
        posted.push({ path, body: JSON.parse(String(init?.body)) });
        return answer();
      }
      return json({});
    }),
  );
  return posted;
}

function screenFor(state: State, connection: "connected" | "reconnecting" = "connected") {
  const store = new GameStore("ui-hardware-1", { lease: () => null });
  const listing: Actions = { api: 1, tick: 3600, actions: [], more_locked: false };
  Object.assign(store.model, {
    state,
    status: "running",
    connection,
    lease: "L",
    actions: listing,
  });
  const rereads: string[] = [];
  store.reread = (what) => void rereads.push(what);
  const model = store.model;
  const suppliers: SuppliersRequest[] = [];
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    wait: computed(() => tryAgainWait(model)),
    stale: ref(false),
    speed: new SpeedTracker({ model, listen: () => () => {} }),
    drawer: ref(null),
    suppliers: ref({ at: "top" as const }),
    showTab: () => {},
    toggleDrawer: () => {},
    openSuppliers: (request) => void suppliers.push(request),
    leave: vi.fn(async () => {}),
  };
  return { screen, rereads, suppliers };
}

/** A panel holding one row and its open form, as the Site tab and the Box tab do. */
const Panel = defineComponent({
  props: {
    part: { type: Object as PropType<HardwarePart>, default: undefined },
    place: { type: Object as PropType<{ site: string; box?: string }>, default: undefined },
    entries: { type: Array as PropType<ActionEntry[]>, required: true },
    mode: { type: String as PropType<Mode>, default: "playing" },
  },
  setup(props) {
    const form = ref<string | null>(null);
    const status = ref("");
    return () =>
      h("div", [
        h(PartRow, {
          part: props.part,
          place: props.place,
          entries: props.entries,
          mode: props.mode,
          form: form.value,
          markKind: true,
          markMore: true,
          "onUpdate:form": (kind: string | null) => (form.value = kind),
          onSent: (words: string) => (status.value = words),
        }),
        h("p", { "data-status": "" }, status.value),
      ]);
  },
});

function mountRow(
  screen: GameScreen,
  props: {
    part?: HardwarePart;
    place?: { site: string; box?: string };
    entries: ActionEntry[];
    mode?: Mode;
  },
) {
  return mount(Panel, {
    props,
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
}

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

describe("a part's words", () => {
  const s = hardwareState();

  it("names a part by its kind word and id", () => {
    expect(partName(part(s, "d1"))).toBe("Disk d1");
    expect(partName(part(s, "p1"))).toBe("Power supply p1");
    expect(partName(part(s, "sw1"))).toBe("Switch sw1");
    expect(partName(part(s, "line1"))).toBe("Internet line line1");
    expect(partName(part(s, "ups1"))).toBe("UPS ups1");
    expect(partName({ kind: "fan", id: "f1" })).toBe("f1");
  });

  // @test-link [[rule_part_shows_its_model_facts]]
  it("writes a model's figures by kind from its facts", () => {
    expect(modelFigures(part(s, "d1"), "USD")).toBe("4,000 GB · HDD");
    expect(modelFigures(part(s, "ups1"), "USD")).toBe("50 min runtime");
    expect(modelFigures(part(s, "line1"), "USD")).toBe("Pro · Pro internet line · $70.00 a month");
    expect(modelFigures(part(s, "line2"), "USD", true)).toBe("Pro");
    expect(modelFigures(part(s, "p1"), "USD")).toBeNull();
    expect(modelFigures(part(s, "sw1"), "USD")).toBeNull();
  });

  // @test-link [[rule_hardware_status_known_only_where_someone_looks]]
  it("never words a null status as working", () => {
    expect(statusChip("working")).toEqual({ cls: "chip-ok", text: "● WORKING" });
    expect(statusChip("failed")).toEqual({ cls: "chip-crit", text: "◆ FAILED" });
    expect(statusChip(null)).toEqual({ cls: "chip-unknown", text: "? NOT KNOWN" });
    expect(statusChip("smoking").cls).toBe("chip-unknown");
  });

  it("words a failure curve's bands in its unit", () => {
    const year = 365 * 86_400;
    expect(
      curveRows({
        unit: "afr",
        bands: [
          { from: 0, rate: 1.3 },
          { from: 8 * year, rate: 2.5 },
          { from: 10 * year, rate: 4.25 },
        ],
      }),
    ).toEqual([
      { age: "Age 0–8 years", rate: "1.3% a year" },
      { age: "Age 8–10 years", rate: "2.5% a year" },
      { age: "Age 10 years and over", rate: "4.25% a year" },
    ]);
    expect(curveRows({ unit: "per_year", bands: [{ from: 0, rate: 1 }] })).toEqual([
      { age: null, rate: "1 outage a year" },
    ]);
  });

  it("words a doer and the summary from the server's delay and cost", () => {
    expect(doerWho("self", true)).toBe("You, on site");
    expect(doerWho("self", false)).toBe("You, after travelling");
    expect(doerWho("remote_hands", false)).toBe("Remote hands");
    expect(doerWho("contractor", false)).toBe("Contractor");
    expect(doerWho("drone", false)).toBe("drone");
    expect(doerWhen(0)).toBe("now");
    expect(doerWhen(2400)).toBe("in 40 min");
    expect(doerWhen(22_680)).toBe("in 6 h 18 min");
    expect(doerCost("0.00", "USD")).toBe("no cost");
    expect(doerCost("40.00", "USD")).toBe("$40.00");
    expect(withArticle("8-port switch")).toBe("an 8-port switch");
    expect(withArticle("550 W power supply")).toBe("a 550 W power supply");

    const swap = {
      kind: "swap" as const,
      onSite: false,
      part: "Disk d1",
      model: "4 TB NAS hard drive",
      site: "The office",
      currency: "USD",
    };
    expect(summary({ ...swap, by: { id: "remote_hands", delay: 0, cost: "40.00" } })).toBe(
      "Remote hands swap Disk d1 for a 4 TB NAS hard drive now, for $40.00.",
    );
    expect(summary({ ...swap, onSite: true, by: { id: "self", delay: 0, cost: "0.00" } })).toBe(
      "You swap Disk d1 for a 4 TB NAS hard drive now, at no cost.",
    );
    expect(summary({ ...swap, by: { id: "self", delay: 2400, cost: "6.00" } })).toBe(
      "You travel to The office and swap Disk d1 for a 4 TB NAS hard drive on arrival, in 40 min, for $6.00.",
    );
    expect(summary({ ...swap, by: { id: "contractor", delay: 22_680, cost: "180.00" } })).toBe(
      "The contractor swaps Disk d1 for a 4 TB NAS hard drive in 6 h 18 min, for $180.00.",
    );
    expect(
      summary({
        kind: "install",
        onSite: false,
        model: "550 W power supply",
        site: "The office",
        box: "App server",
        currency: "USD",
        by: { id: "contractor", delay: 0, cost: "180.00" },
      }),
    ).toBe("The contractor installs a 550 W power supply in App server now, for $180.00.");
  });
});

describe("the part row", () => {
  // @test-link [[rule_part_shows_its_model_facts]]
  it("shows a part's name, model, figures and status", () => {
    serve();
    const s = hardwareState();
    const { screen } = screenFor(s);
    const row = mountRow(screen, { part: part(s, "d1"), entries: [swapD1, ticketD1] });
    expect(row.get("[data-part='name']").text()).toBe("Disk d1");
    expect(row.find("[data-part='name'] .term").exists()).toBe(true);
    expect(row.get("[data-part='model']").text()).toBe("4 TB NAS hard drive");
    expect(row.get("[data-part='figures']").text()).toBe("4,000 GB · HDD");
    expect(row.get("[data-part='status']").text()).toBe("● WORKING");
    expect(row.find("[data-part='landlords']").exists()).toBe(false);
  });

  // @test-link [[rule_hardware_status_known_only_where_someone_looks]]
  it("shows a part nobody looks at as not known, never working", () => {
    serve();
    const s = hardwareState();
    const { screen } = screenFor(s);
    for (const id of ["d3", "p2", "line2"]) {
      const row = mountRow(screen, { part: part(s, id), entries: [] });
      const chip = row.get("[data-part='status']");
      expect(chip.text()).toBe("? NOT KNOWN");
      expect(chip.classes()).toContain("chip-unknown");
      expect(row.text()).not.toContain("WORKING");
      row.unmount();
    }
  });

  it("tags the landlord's line and leaves its provider and fee out", () => {
    serve();
    const s = hardwareState();
    const { screen } = screenFor(s);
    const row = mountRow(screen, { part: part(s, "line2"), entries: [] });
    expect(row.get("[data-part='landlords']").text()).toBe("LANDLORD'S");
    expect(row.get("[data-part='figures']").text()).toBe("Pro");
  });

  it("opens More info with the dates, a line's repair clock and the disclosed curve", async () => {
    serve();
    const s = hardwareState();
    const d1 = part(s, "d1");
    d1.failure_curve = {
      unit: "afr",
      bands: [
        { from: 0, rate: 1.3 },
        { from: 8 * 365 * 86_400, rate: 2.5 },
      ],
    };
    const { screen } = screenFor(s);
    const row = mountRow(screen, { part: d1, entries: [] });
    const toggle = row.get("[data-part='more-toggle']");
    expect(toggle.attributes("aria-expanded")).toBe("false");
    expect(toggle.attributes("aria-label")).toBe("More info: Disk d1");
    await toggle.trigger("click");
    expect(toggle.attributes("aria-expanded")).toBe("true");
    expect(toggle.text()).toBe("More info");
    expect(row.get("[data-fact='installed']").text()).toBe("Sat 2025-03-01 · 1 year ago");
    expect(row.get("[data-fact='retires']").text()).toBe("Thu 2030-02-28 · in 3 years");
    expect(row.get("[data-fact='failure-curve']").text()).toContain("Age 0–8 years");
    expect(row.find("[data-fact='repair-clock']").exists()).toBe(false);

    const line = mountRow(screen, { part: part(s, "line1"), entries: [] });
    await line.get("[data-part='more-toggle']").trigger("click");
    expect(line.get("[data-fact='repair-clock']").text()).toBe("within 9 business hours");
    expect(line.get("[data-fact='installed']").text()).toBe("Mon 2027-01-04 · today");
    expect(line.find("[data-fact='retires']").exists()).toBe(false);

    // Closed again whenever the selection changes.
    screen.store.selectSite("office");
    await nextTick();
    expect(row.get("[data-part='more-toggle']").attributes("aria-expanded")).toBe("false");
  });

  // @test-link [[rule_pending_swap_shown]]
  it("shows the open repair ticket's and the pending swap's waits", () => {
    serve();
    const s = hardwareState();
    s.tickets = [
      {
        id: "ticket-1",
        supplier: "vendor:support-nbd",
        part: "d1",
        part_label: "Disk d1 of App server",
        about: null,
        opened: "2027-01-04T00:30:00Z",
        status: "open",
        expected_by: "2027-01-06T17:00:00Z",
        known_incident_at: null,
        closed: null,
      },
    ];
    const d1 = part(s, "d1");
    d1.pending = { action: "swap_part", at: "2027-01-04T01:40:00Z" };
    const { screen } = screenFor(s);
    const row = mountRow(screen, { part: d1, entries: [] });
    expect(row.get("[data-part='ticket-line']").text()).toBe(
      "Repair ticket open · expected by Wed 2027-01-06 17:00 UTC · 2 d 16 h 0 min left",
    );
    expect(row.get("[data-part='pending-line']").text()).toBe(
      "Swap on arrival · arrives 01:40:00 UTC · 40 min left",
    );
  });

  // @test-link [[rule_ui_offers_exactly_the_listing]]
  it("offers exactly the listing's actions, and none while watching", () => {
    serve();
    const s = hardwareState();
    const { screen } = screenFor(s);
    const row = mountRow(screen, { part: part(s, "d1"), entries: [swapD1, ticketD1] });
    const buttons = row.findAll("[data-part='actions'] button");
    expect(buttons.map((b) => b.text())).toEqual(["Swap…", "Open repair ticket"]);
    expect(buttons[0]?.attributes("aria-label")).toBe("Swap Disk d1…");
    const bare = mountRow(screen, { part: part(s, "p1"), entries: [] });
    expect(bare.find("[data-part='actions']").exists()).toBe(false);
    const watching = mountRow(screen, {
      part: part(s, "d1"),
      entries: [swapD1, ticketD1],
      mode: "watching",
    });
    expect(watching.find("[data-part='actions']").exists()).toBe(false);
  });

  // @test-link [[specification_ui_v04_screen_slots]]
  it("asks the screen for the Suppliers drawer at a new repair ticket, sending nothing", async () => {
    const posted = serve();
    const s = hardwareState();
    const { screen, suppliers } = screenFor(s);
    const row = mountRow(screen, { part: part(s, "d1"), entries: [ticketD1] });
    const button = row.get("[data-kind='open_ticket'] button");
    expect(button.attributes("aria-label")).toBe("Open repair ticket: Disk d1");
    // The drawer is on the page only while open: it is referenced only then.
    expect(button.attributes("aria-controls")).toBeUndefined();
    (screen.drawer as { value: string | null }).value = "suppliers";
    await nextTick();
    expect(button.attributes("aria-controls")).toBe("drawer-suppliers");
    (screen.drawer as { value: string | null }).value = null;
    expect(row.get("[data-kind='open_ticket'] .field-hint").text()).toBe(
      "Next-business-day hardware support repairs it · expected by 17:00:00 UTC · 16 h 0 min left",
    );
    await button.trigger("click");
    await flushPromises();
    expect(suppliers).toEqual([{ at: "new", supplier: "vendor:support-nbd", part: "d1" }]);
    expect(posted).toEqual([]);
  });

  it("keeps the controls in place, disabled, while reconnecting", () => {
    serve();
    const s = hardwareState();
    const { screen } = screenFor(s, "reconnecting");
    const row = mountRow(screen, {
      part: part(s, "d1"),
      entries: [swapD1, ticketD1],
      mode: "reconnecting",
    });
    const swap = row.get("[data-kind='swap_part']");
    expect(swap.attributes("aria-disabled")).toBe("true");
    expect(row.get("[data-kind='open_ticket'] .field-hint").text()).toMatch(/^Reconnecting… /);
  });
});

describe("the repair form", () => {
  async function openSwap(entries: ActionEntry[], id = "d1", playerSite: string | null = null) {
    const posted = serve();
    const s = hardwareState();
    if (playerSite !== null && s.player !== undefined) s.player.site = playerSite;
    const { screen, rereads } = screenFor(s);
    const row = mountRow(screen, { part: part(s, id), entries });
    await row.get("[data-kind='swap_part']").trigger("click");
    await nextTick();
    return { row, posted, rereads, s };
  }

  const doers = (row: Awaited<ReturnType<typeof openSwap>>["row"]) =>
    row.findAll(".doer-option").map((o) => ({
      by: o.attributes("data-by"),
      who: o.get(".doer-who").text(),
      when: o.get(".doer-when").text(),
      cost: o.get(".doer-cost").text(),
      checked: (o.get("input").element as HTMLInputElement).checked,
    }));

  // @test-link [[specification_ui_v04_screen_slots]]
  // @test-link [[rule_who_acts_on_a_repair]]
  it("offers the office's three doers in the listing's order, the default first and checked", async () => {
    const { row } = await openSwap([swapD1]);
    expect(row.get(".repair-form h4").text()).toBe("Swap Disk d1");
    expect(row.get("[data-kind='swap_part']").attributes("aria-expanded")).toBe("true");
    expect(document.activeElement).toBe(row.get("[data-part='replacement']").element);
    expect(row.findAll("[data-part='replacement'] option").map((o) => o.text())).toEqual([
      "4 TB NAS hard drive · 4,000 GB · 1 spare",
    ]);
    expect(doers(row)).toEqual([
      { by: "remote_hands", who: "Remote hands", when: "now", cost: "$60.00", checked: true },
      {
        by: "self",
        who: "You, after travelling",
        when: "in 40 min",
        cost: "$6.00",
        checked: false,
      },
      { by: "contractor", who: "Contractor", when: "now", cost: "$90.00", checked: false },
    ]);
    expect(row.get("[data-part='summary']").text()).toBe(
      "Remote hands swap Disk d1 for a 4 TB NAS hard drive now, for $60.00. After the swap, the array stays degraded, or lost, until you start a rebuild of App server.",
    );
    await row.get("[data-by='self'] input").trigger("click");
    expect(row.get("[data-part='summary']").text()).toMatch(
      /^You travel to The office and swap Disk d1 for a 4 TB NAS hard drive on arrival, in 40 min, for \$6\.00\./,
    );
  });

  it("words the player's own hands on site", async () => {
    const { row } = await openSwap([swapD1], "d1", "office");
    expect(row.get("[data-by='self'] .doer-who").text()).toBe("You, on site");
  });

  it("offers the colo's self and its contractor", async () => {
    const { row } = await openSwap([swapD3], "d3");
    expect(doers(row)).toEqual([
      {
        by: "self",
        who: "You, after travelling",
        when: "in 2 h 0 min",
        cost: "$20.00",
        checked: true,
      },
      { by: "contractor", who: "Contractor", when: "now", cost: "$120.00", checked: false },
    ]);
    expect(row.get("[data-part='replacement'] option").text()).toBe(
      "4 TB NAS hard drive · 4,000 GB · no spare",
    );
  });

  it("sends the action once on confirm and closes", async () => {
    const { row, posted, rereads } = await openSwap([swapD1]);
    await row.get("[data-by='contractor'] input").trigger("click");
    await row.get(".repair-form").trigger("submit");
    await flushPromises();
    expect(posted).toEqual([
      {
        path: "/v1/games/ui-hardware-1/actions",
        body: {
          kind: "swap_part",
          target: "d1",
          params: { model: "hdd-4tb-nas", by: "contractor" },
        },
      },
    ]);
    expect(rereads).toEqual(["actions", "state"]);
    expect(row.find(".repair-form").exists()).toBe(false);
    expect(row.get("[data-status]").text()).toBe("Swap of Disk d1 sent.");
  });

  it("closes on Cancel or Escape, sending nothing", async () => {
    const { row, posted } = await openSwap([swapD1]);
    await row.get("[data-part='cancel']").trigger("click");
    expect(row.find(".repair-form").exists()).toBe(false);
    await row.get("[data-kind='swap_part']").trigger("click");
    await row.get("[data-part='replacement']").trigger("keydown", { key: "Escape" });
    expect(row.find(".repair-form").exists()).toBe(false);
    expect(posted).toEqual([]);
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("shows a refusal in words under the confirm, never resending", async () => {
    const posted = serve(() =>
      json({ error: { code: "action_unavailable", message: "not now" } }, 409),
    );
    const s = hardwareState();
    const { screen } = screenFor(s);
    const row = mountRow(screen, { part: part(s, "d1"), entries: [swapD1] });
    await row.get("[data-kind='swap_part']").trigger("click");
    await row.get(".repair-form").trigger("submit");
    await flushPromises();
    expect(posted).toHaveLength(1);
    const words = row.get(".repair-form [data-part='refusal']");
    expect(words.text()).not.toBe("");
    expect(document.activeElement).toBe(words.element);
    expect(row.find(".repair-form").exists()).toBe(true);

    // The re-read listing no longer offers the swap: the form closes, the
    // words stay under the row's head.
    await row.setProps({ entries: [] });
    await flushPromises();
    expect(row.find(".repair-form").exists()).toBe(false);
    expect(row.get("[data-part='head-refusal']").text()).toBe(words.text());
    expect(posted).toHaveLength(1);
  });

  it("redraws its doers on a re-read listing, keeping the choice while offered", async () => {
    const { row } = await openSwap([swapD1]);
    await row.get("[data-by='contractor'] input").trigger("click");
    const fewer: ActionEntry = structuredClone(swapD1);
    const by = fewer.params.by;
    if (by?.values === undefined) throw new Error("no doers");
    by.values = by.values.filter((v) => v.id !== "self");
    await row.setProps({ entries: [fewer] });
    expect(doers(row).map((d) => [d.by, d.checked])).toEqual([
      ["remote_hands", false],
      ["contractor", true],
    ]);
    const noContractor: ActionEntry = structuredClone(fewer);
    const by2 = noContractor.params.by;
    if (by2?.values === undefined) throw new Error("no doers");
    by2.values = by2.values.filter((v) => v.id !== "contractor");
    await row.setProps({ entries: [noContractor] });
    expect(doers(row).map((d) => [d.by, d.checked])).toEqual([["remote_hands", true]]);
    expect(row.get("[data-part='summary']").text()).toMatch(/^Remote hands swap/);
  });

  it("subscribes to an internet line with no doer", async () => {
    const posted = serve();
    const s = hardwareState();
    const { screen } = screenFor(s);
    const row = mountRow(screen, { place: { site: "office" }, entries: [installOffice] });
    expect(row.get("[data-part='name']").text()).toBe("Free place on The office");
    expect(row.find("[data-part='status']").exists()).toBe(false);
    expect(row.find("[data-part='more-toggle']").exists()).toBe(false);
    await row.get("[data-kind='install_part']").trigger("click");
    expect(row.get(".repair-form h4").text()).toBe("Install a part on The office");
    expect(row.find("[data-part='doers']").exists()).toBe(false);
    expect(row.get("[data-part='replacement'] option").text()).toBe(
      "Pro internet line · $70.00 a month",
    );
    expect(row.get("[data-part='line-data']").text()).toBe("$70.00 a month · installed in 10 days");
    expect(row.get("[data-part='summary']").text()).toBe(
      "The ISP installs it in 10 days; billed monthly from the next 1st.",
    );
    expect(row.get("[data-part='confirm']").text()).toBe("Subscribe to Pro internet line");
    await row.get(".repair-form").trigger("submit");
    await flushPromises();
    expect(posted.map((p) => p.body)).toEqual([
      { kind: "install_part", target: "office", params: { model: "isp-pro" } },
    ]);
    expect(row.get("[data-status]").text()).toBe("Install sent.");
  });
});
