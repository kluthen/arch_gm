// The Site tab (screens/site) on ui-hardware's state: the head (kind, id,
// local time and business hours, attended), where the player is and Go on
// site sent once with its words, who can help, power (null "not known",
// never on; battery with its end), the network and box parts as Part Rows
// in the panel's order with their statuses (null "not known" on the
// unattended colo), the array summary and its rebuild, spares and orders in
// transit, the open repair tickets opening the Suppliers drawer, the
// listing's entries routed to their rows and free places with one form
// open at a time, and the shop: this site's shown models by kind, the
// "More" models with their reason and no order control, the order form
// sending the count once with the server's price and lead time, its
// refusal in words; every action absent while watching.
// @test-link [[req_ui_sites_and_hardware]]
import { flushPromises, mount } from "@vue/test-utils";
import { computed, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { ActionEntry } from "../src/actions";
import type { Actions, State } from "../src/api/types.gen";
import SiteTab from "../src/components/rail/SiteTab.vue";
import {
  gameMode,
  gameScreenKey,
  tryAgainWait,
  type GameScreen,
  type SuppliersRequest,
  type TabRequest,
} from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { GameStore } from "../src/stores/game";
import { uiHardware, uiHardwareBoxes } from "./ui-hardware";

// ui-hardware's site entries an hour in, as archgm author actions --json
// prints them with every hardware action available.
const goOffice: ActionEntry = {
  kind: "go_on_site",
  target: "office",
  target_kind: "site",
  label: "Go to The office",
  params: {},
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
const orderOffice: ActionEntry = {
  kind: "order_part",
  target: "office",
  target_kind: "site",
  label: "Order a part for The office",
  params: {
    count: { type: "integer" },
    model: {
      type: "enum",
      values: [
        {
          id: "hdd-4tb-nas",
          label: "4 TB NAS hard drive",
          price: "110.00",
          lead_time: 259200,
          max_count: 10,
        },
        {
          id: "ups-1500va",
          label: "1500 VA UPS",
          price: "450.00",
          lead_time: 432000,
          max_count: 10,
        },
      ],
    },
  },
};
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
const everyEntry = [goOffice, installOffice, orderOffice, swapD1];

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
    boxes: uiHardwareBoxes.map((b) => ({ ...b, action: null })),
    lines: [],
    segments: [],
    ...uiHardware,
  }) as unknown as State;
}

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

interface Options {
  entries?: ActionEntry[] | null;
  status?: "running" | "ended";
  lease?: string | null;
}

function screenFor(state: State, site: string, o: Options = {}) {
  const store = new GameStore("ui-hardware-1", { lease: () => null });
  const entries = o.entries === undefined ? everyEntry : o.entries;
  const listing: Actions | null =
    entries === null ? null : { api: 1, tick: 3600, actions: entries, more_locked: true };
  Object.assign(store.model, {
    state,
    status: o.status ?? "running",
    connection: "connected",
    lease: o.lease === undefined ? "L" : o.lease,
    actions: listing,
    selectedSite: site,
  });
  const rereads: string[] = [];
  store.reread = (what) => void rereads.push(what);
  const model = store.model;
  const suppliers: SuppliersRequest[] = [];
  const tabs: TabRequest[] = [];
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    wait: computed(() => tryAgainWait(model)),
    stale: ref(false),
    speed: new SpeedTracker({ model, listen: () => () => {} }),
    drawer: ref(null),
    suppliers: ref({ at: "top" as const }),
    showTab: (request) => void tabs.push(request),
    toggleDrawer: () => {},
    openSuppliers: (request) => void suppliers.push(request),
    leave: vi.fn(async () => {}),
  };
  return { screen, store, rereads, suppliers, tabs };
}

function mountTab(state: State, site: string, o: Options = {}) {
  const s = screenFor(state, site, o);
  const wrapper = mount(SiteTab, {
    props: { site },
    global: { provide: { [gameScreenKey as symbol]: s.screen } },
    attachTo: document.body,
  });
  return { wrapper, ...s };
}

const text = (w: { text(): string }) => w.text().replace(/\s+/g, " ").trim();

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

describe("the Site tab's head and help", () => {
  it("shows the office's kind, label, id, local time, business hours and why it is attended", () => {
    const { wrapper } = mountTab(hardwareState(), "office");
    expect(text(wrapper.get('[data-part="kind"]'))).toBe("office");
    expect(wrapper.get("h2").text()).toBe("The office");
    expect(text(wrapper.get('[data-part="site-id"]'))).toBe("office");
    expect(text(wrapper.get('[data-part="site-clock"]'))).toBe(
      "02:00 local (UTC+01:00) · business hours 09:00–18:00, Mon–Fri",
    );
    expect(text(wrapper.get('[data-part="attended"]'))).toBe("◉ ATTENDEDRemote hands on site");
    expect(wrapper.get('[data-fact="remote-hands"]').text()).toBe("$60.00 a swap or install");
    expect(wrapper.get('[data-fact="contractor"]').text()).toBe("$90.00 a repair");
    expect(wrapper.find('[data-part="landlord-line"]').exists()).toBe(false);
  });

  it("shows the colo as shared premises, not attended, with no remote hands and the landlord's line", () => {
    const { wrapper } = mountTab(hardwareState(), "colo");
    expect(text(wrapper.get('[data-part="kind"]'))).toBe("shared premises");
    expect(wrapper.find('[data-part="attended"]').exists()).toBe(false);
    expect(wrapper.get('[data-fact="remote-hands"]').text()).toBe("None");
    expect(wrapper.get('[data-fact="contractor"]').text()).toBe("$120.00 a repair");
    expect(text(wrapper.get('[data-part="landlord-line"]'))).toBe(
      "The landlord repairs their network on a repair ticket.",
    );
  });

  it("deselects the site on Deselect", async () => {
    const { wrapper, store, tabs } = mountTab(hardwareState(), "office");
    await wrapper.get('button[aria-label="Deselect The office"]').trigger("click");
    expect(store.model.selectedSite).toBeNull();
    expect(tabs).toContainEqual({ tab: "box", site: null });
  });

  it("deselects on Escape in the panel and moves focus to the site's head on the map, as Deselect", async () => {
    // screens/site, Focus and Keyboard: Escape (ux D210).
    const map = document.createElement("div");
    map.dataset.region = "map";
    map.innerHTML =
      '<div data-site="office"><button class="map-site-hit">The office</button></div>';
    document.body.append(map);
    const { wrapper, store, tabs } = mountTab(hardwareState(), "office");
    const title = wrapper.get("h2");
    await title.trigger("keydown", { key: "Escape" });
    await flushPromises();
    expect(store.model.selectedSite).toBeNull();
    expect(tabs).toContainEqual({ tab: "box", site: null });
    expect(document.activeElement).toBe(map.querySelector(".map-site-hit"));
  });

  it("clears the selection when the view no longer holds the site", () => {
    const s = hardwareState();
    const { store, tabs } = mountTab(s, "annex");
    expect(store.model.selectedSite).toBeNull();
    expect(tabs).toContainEqual({ tab: "box", site: null });
  });
});

describe("where the player is", () => {
  // @test-link [[rule_go_on_site_action]]
  it("says the player is elsewhere and sends go_on_site once, at once", async () => {
    const posted = serve();
    const { wrapper, rereads } = mountTab(hardwareState(), "office");
    expect(text(wrapper.get('[data-part="where-line"]'))).toBe("You are elsewhere");
    const go = wrapper.get('button[aria-label="Go on site: The office"]');
    const hint = wrapper.get(`#${go.attributes("aria-describedby")?.split(" ")[0] ?? ""}`);
    expect(hint.text()).toBe("40 min · $6.00 travel");
    await go.trigger("click");
    await flushPromises();
    expect(posted).toEqual([
      {
        path: "/v1/games/ui-hardware-1/actions",
        body: { kind: "go_on_site", target: "office", params: {} },
      },
    ]);
    expect(rereads).toEqual(expect.arrayContaining(["state", "actions"]));
    expect(wrapper.get('[data-part="site-status"]').text()).toBe("On your way to The office.");
    expect(document.activeElement).toBe(wrapper.get('[data-part="where-line"]').element);
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("shows a refused trip's words under the button and does not resend", async () => {
    const posted = serve(() =>
      json({ error: { code: "action_unavailable", message: "not now" } }, 409),
    );
    const { wrapper } = mountTab(hardwareState(), "office");
    await wrapper.get('button[aria-label="Go on site: The office"]').trigger("click");
    await flushPromises();
    expect(posted).toHaveLength(1);
    expect(wrapper.find('[data-part="where-refusal"]').exists()).toBe(true);
  });

  it("writes a trip here, a trip elsewhere and the player on another site", () => {
    const here = hardwareState();
    here.player = {
      site: null,
      travelling: "office",
      arriving: "2027-01-04T01:40:00Z",
      then: [],
      started_at: null,
    };
    expect(text(mountTab(here, "office").wrapper.get('[data-part="where-line"]'))).toBe(
      "Travelling here · arrives 01:40:00 UTC · 40 min left",
    );
    expect(text(mountTab(here, "colo").wrapper.get('[data-part="where-line"]'))).toBe(
      "Travelling to The office · arrives 01:40:00 UTC · 40 min left",
    );
    const at = hardwareState();
    at.player = { site: "colo", travelling: null, arriving: null, then: [], started_at: null };
    expect(text(mountTab(at, "office").wrapper.get('[data-part="where-line"]'))).toBe(
      "You are at The colo",
    );
    expect(text(mountTab(at, "colo").wrapper.get('[data-part="where-line"]'))).toBe("You are here");
  });

  it("holds a skeleton until the listing's first read, and Try again once it failed", () => {
    const loading = mountTab(hardwareState(), "office", { entries: null }).wrapper;
    expect(loading.find('[data-part="go-loading"] .skeleton').exists()).toBe(true);
    expect(loading.find('[data-part="go-on-site"]').exists()).toBe(false);

    const failed = screenFor(hardwareState(), "office", { entries: null });
    failed.store.model.parts.actions.status = "failed";
    const w = mount(SiteTab, {
      props: { site: "office" },
      global: { provide: { [gameScreenKey as symbol]: failed.screen } },
    });
    expect(text(w.get('[data-part="listing-error"]'))).toBe(
      "Could not load the actions for this site. Try again",
    );
  });
});

describe("power, network and boxes", () => {
  it("shows the office on power, its UPS, switch then line, and its box's parts", () => {
    const { wrapper } = mountTab(hardwareState(), "office");
    expect(text(wrapper.get('[data-part="power-state"]'))).toBe("● Power on");
    expect(
      wrapper.findAll('[data-part="power"] .part-row').map((r) => r.attributes("data-part-id")),
    ).toEqual(["ups1"]);
    expect(
      wrapper.findAll('[data-part="network"] .part-row').map((r) => r.attributes("data-part-id")),
    ).toEqual(["sw1", "line1", undefined]);
    expect(
      wrapper.findAll('[data-part="boxes"] .part-row').map((r) => r.attributes("data-part-id")),
    ).toEqual(["d1", "d2", "p1"]);
    expect(text(wrapper.get('[data-part="array"]'))).toBe("RAID 1 · 2 disks● OK");
    expect(wrapper.find('[data-part="no-ups"]').exists()).toBe(false);
  });

  // @test-link [[rule_hardware_status_known_only_where_someone_looks]]
  it("shows what is not known on the unattended colo as not known, never as working", () => {
    const { wrapper } = mountTab(hardwareState(), "colo");
    expect(text(wrapper.get('[data-part="power-state"] .chip'))).toBe("? NOT KNOWN");
    expect(wrapper.get('[data-part="power-state"] .chip').classes()).toContain("chip-unknown");
    for (const id of ["line2", "d3", "p2"]) {
      const chip = wrapper.get(`[data-part-id="${id}"] [data-part="status"]`);
      expect(chip.text()).toBe("? NOT KNOWN");
      expect(chip.classes()).toContain("chip-unknown");
    }
    expect(text(wrapper.get('[data-part="array"]'))).toBe("Single disk · 1 disk? NOT KNOWN");
    expect(text(wrapper.get('[data-part="no-ups"]'))).toBe(
      "No UPS: a power cut stops the site at once.",
    );
    expect(wrapper.text()).not.toContain("WORKING");
  });

  // @test-link [[rule_battery_ends_shown]]
  it("shows a site on battery with the server's battery end", () => {
    const s = hardwareState();
    const office = s.inventory?.[0];
    if (office === undefined) throw new Error("no office");
    office.power = "battery";
    office.battery_ends = "2027-01-04T01:50:00Z";
    const { wrapper } = mountTab(s, "office");
    expect(text(wrapper.get('[data-part="power-state"] .chip'))).toBe("△ ON BATTERY");
    expect(text(wrapper.get('[data-part="battery-line"]'))).toBe(
      "Battery runs out at 01:50:00 UTC · 50 min left",
    );
  });

  it("shows the player's rebuild with its end, and no rebuild line under a known loss", () => {
    const s = hardwareState();
    const app = s.boxes[0];
    if (app === undefined) throw new Error("no app");
    app.action = {
      kind: "rebuild",
      up_at: "2027-01-04T09:00:00Z",
      started_tick: 3000,
      done_tick: 32400,
    } as NonNullable<typeof app.action>;
    const shown = mountTab(s, "office").wrapper;
    expect(text(shown.get('[data-part="array-work"]'))).toBe(
      "Rebuilding · ends 09:00:00 UTC · 8 h 0 min left",
    );
    const array = s.inventory?.[0]?.arrays[0];
    if (array === undefined) throw new Error("no array");
    array.state = "lost";
    const lost = mountTab(s, "office").wrapper;
    expect(text(lost.get('[data-part="array-state"]'))).toBe("◆ LOST");
    expect(lost.find('[data-part="array-work"]').exists()).toBe(false);
  });

  // @test-link [[specification_ui_v04_screen_slots]]
  // @test-link [[rule_swap_part_action]]
  // @test-link [[rule_install_part_action]]
  // @test-link [[rule_who_acts_on_a_repair]]
  // @test-link [[rule_ui_offers_exactly_the_listing]]
  it("routes the listing's entries to their rows and keeps one form open", async () => {
    serve();
    const { wrapper } = mountTab(hardwareState(), "office");
    expect(wrapper.find('[data-part-id="d1"] button[aria-label="Swap Disk d1…"]').exists()).toBe(
      true,
    );
    expect(wrapper.find('[data-part-id="d2"] [data-kind="swap_part"]').exists()).toBe(false);
    const place = wrapper.get('[data-part="network"] [data-place="office"]');
    expect(text(place.get('[data-part="name"]'))).toBe("Free place on The office");

    await wrapper.get('[data-part-id="d1"] [data-kind="swap_part"]').trigger("click");
    expect(wrapper.findAll(".repair-form")).toHaveLength(1);
    const doers = wrapper
      .findAll(".doer-option")
      .map((o) => o.findAll("span").map((s) => s.text()));
    expect(doers).toEqual([
      ["Remote hands", "now", "$60.00"],
      ["You, after travelling", "in 40 min", "$6.00"],
      ["Contractor", "now", "$90.00"],
    ]);
    await wrapper.get('button[aria-label="Order 4 TB NAS hard drive…"]').trigger("click");
    expect(wrapper.findAll(".repair-form")).toHaveLength(0);
    expect(wrapper.findAll(".order-form")).toHaveLength(1);
    await place.get('[data-kind="install_part"]').trigger("click");
    expect(wrapper.findAll(".order-form")).toHaveLength(0);
    expect(wrapper.findAll(".repair-form")).toHaveLength(1);
  });

  it("shows no action while watching, and the rest read-only", () => {
    const { wrapper } = mountTab(hardwareState(), "office", { lease: null });
    expect(wrapper.find('[data-part="go-on-site"]').exists()).toBe(false);
    expect(wrapper.find('[data-part="actions"]').exists()).toBe(false);
    expect(wrapper.find('[data-shop="order"]').exists()).toBe(false);
    expect(wrapper.findAll(".part-row").length).toBeGreaterThan(0);
  });
});

describe("spares, orders and repair tickets", () => {
  it("lists the shelf and the orders in transit with their arrival", () => {
    const s = hardwareState();
    const office = s.inventory?.[0];
    if (office === undefined) throw new Error("no office");
    office.orders = [
      {
        model: "hdd-4tb-nas",
        model_label: "4 TB NAS hard drive",
        count: 2,
        arriving: "2027-01-07T01:00:00Z",
      },
    ];
    const { wrapper } = mountTab(s, "office");
    expect(text(wrapper.get('[data-part="shelf"]'))).toBe("1 × 4 TB NAS hard drive");
    expect(text(wrapper.get('[data-part="orders"]'))).toBe(
      "2 × 4 TB NAS hard drive · arrives Thu 2027-01-07 01:00 UTC · 3 d 0 h 0 min left",
    );
    const colo = mountTab(hardwareState(), "colo").wrapper;
    expect(text(colo.get('[data-part="shelf-none"]'))).toBe(
      "No spare on the shelf. Parts you order arrive here.",
    );
    expect(text(colo.get('[data-part="orders-none"]'))).toBe(
      "No order in transit. Order parts in the shop below.",
    );
  });

  // @test-link [[specification_ui_v04_screen_slots]]
  it("lists the open repair tickets on this site's parts, newest first, each opening the drawer", async () => {
    const s = hardwareState();
    const ticket = (id: string, part: string, opened: string, closed: string | null) => ({
      id,
      supplier: part === "line1" ? "isp:isp-pro" : "vendor:support-nbd",
      part,
      part_label: part,
      about: null,
      opened,
      status: closed === null ? (id === "ticket-2" ? "known_incident" : "open") : "resolved",
      expected_by: "2027-01-04T17:00:00Z",
      known_incident_at: null,
      closed,
    });
    s.tickets = [
      ticket("ticket-1", "d1", "2027-01-04T00:10:00Z", null),
      ticket("ticket-2", "line1", "2027-01-04T00:20:00Z", null),
      ticket("ticket-3", "d2", "2027-01-04T00:05:00Z", "2027-01-04T00:30:00Z"),
      ticket("ticket-4", "line2", "2027-01-04T00:30:00Z", null),
    ];
    const { wrapper, suppliers } = mountTab(s, "office");
    const rows = wrapper.findAll(".repair-ticket");
    expect(rows.map((r) => r.attributes("data-ticket"))).toEqual(["ticket-2", "ticket-1"]);
    expect(text(rows[0]?.get(".repair-ticket-head") ?? wrapper)).toBe(
      "REPAIR TICKETInternet line line1 · Pro internet line△ KNOWN INCIDENT",
    );
    expect(text(rows[1]?.get(".repair-ticket-head") ?? wrapper)).toBe(
      "REPAIR TICKETDisk d1 · Next-business-day hardware support○ OPEN",
    );
    expect(text(rows[1]?.get(".repair-ticket-due") ?? wrapper)).toBe(
      "expected by 17:00:00 UTC · 16 h 0 min left",
    );
    await wrapper
      .get('button[aria-label="Open in Suppliers: repair ticket on Disk d1"]')
      .trigger("click");
    await wrapper.get('[data-part="tickets-open-all"]').trigger("click");
    expect(suppliers).toEqual([{ at: "ticket", ticket: "ticket-1" }, { at: "top" }]);
  });

  it("says no repair ticket is open, and still offers every repair ticket", () => {
    const { wrapper } = mountTab(hardwareState(), "office");
    expect(wrapper.find('[data-part="tickets-none"]').exists()).toBe(true);
    expect(wrapper.find('[data-part="tickets-open-all"]').exists()).toBe(true);
    expect(wrapper.find('[data-part="action-locked"]').exists()).toBe(true);
  });
});

describe("the shop", () => {
  // @test-link [[rule_shop_lists_what_can_be_bought_now]]
  it("lists this site's shown models by kind, never a support contract, and the rest under More", async () => {
    const { wrapper } = mountTab(hardwareState(), "office");
    expect(text(wrapper.get('[data-part="shop"] h3'))).toBe("Buy parts for The office");
    expect(wrapper.findAll('[data-part="shop"] h4').map((h) => h.text())).toEqual([
      "Disks",
      "Power supplies",
      "Switches",
      "UPS",
      "Internet lines",
    ]);
    expect(wrapper.find('[data-model="support-nbd"]').exists()).toBe(false);
    const disk = wrapper.get('[data-group="disk"] [data-model="hdd-4tb-nas"]');
    expect(text(disk.get(".shop-item-figures"))).toBe(
      "4,000 GB · HDD · $110.00 · Arrives in about 3 days",
    );
    const line = wrapper.get('[data-model="isp-pro"]');
    expect(text(line.get(".shop-item-figures"))).toBe(
      "Pro · $70.00 a month · Installed in about 10 days",
    );
    expect(line.find('[data-shop="order"]').exists()).toBe(false);
    expect(wrapper.find('[data-model="psu-550w"] [data-shop="order"]').exists()).toBe(false);

    const toggle = wrapper.get('[data-shop="more-toggle"]');
    expect(toggle.text()).toBe("More: 1 not available now");
    expect(toggle.attributes("aria-expanded")).toBe("false");
    await toggle.trigger("click");
    const more = wrapper.get('[data-shop="more"] [data-model="ssd-1tb"]');
    expect(more.attributes("data-mark")).toBe("more");
    expect(more.get('[data-shop="reason"]').text()).toBe("Out of stock at the supplier");
    expect(more.find("button").exists()).toBe(false);
  });

  // @test-link [[rule_shop_lists_what_can_be_bought_now]]
  it("lists no network gear for shared premises: the server lists no such site for it", () => {
    const { wrapper } = mountTab(hardwareState(), "colo");
    expect(wrapper.findAll('[data-part="shop"] h4').map((h) => h.text())).toEqual([
      "Disks",
      "Power supplies",
      "UPS",
    ]);
  });

  // @test-link [[rule_order_part_action]]
  it("orders a count once with the server's price and lead time", async () => {
    const posted = serve();
    const { wrapper, rereads } = mountTab(hardwareState(), "office");
    const order = wrapper.get('button[aria-label="Order 4 TB NAS hard drive…"]');
    await order.trigger("click");
    expect(order.attributes("aria-expanded")).toBe("true");
    const input = wrapper.get('[data-shop="order-form"] input');
    expect(input.attributes("min")).toBe("1");
    expect(input.attributes("max")).toBe("10");
    expect(document.activeElement).toBe(input.element);
    await input.setValue("2");
    expect(wrapper.get('[data-shop="order-line"]').text()).toBe(
      "2 × $110.00 each · arrives in about 3 days",
    );
    await wrapper.get('[data-shop="order-form"]').trigger("submit");
    await flushPromises();
    expect(posted).toEqual([
      {
        path: "/v1/games/ui-hardware-1/actions",
        body: { kind: "order_part", target: "office", params: { model: "hdd-4tb-nas", count: 2 } },
      },
    ]);
    expect(rereads).toEqual(expect.arrayContaining(["state", "actions"]));
    expect(wrapper.find('[data-shop="order-form"]').exists()).toBe(false);
    expect(wrapper.get('[data-part="site-status"]').text()).toBe(
      "Order sent: 2 × 4 TB NAS hard drive.",
    );
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("shows a refused order's words, keeps the form and never resends", async () => {
    const posted = serve(() =>
      json({ error: { code: "invalid_params", message: "count: at most 10" } }, 422),
    );
    const { wrapper } = mountTab(hardwareState(), "office");
    await wrapper.get('button[aria-label="Order 4 TB NAS hard drive…"]').trigger("click");
    await wrapper.get('[data-shop="order-form"] input').setValue("40");
    await wrapper.get('[data-shop="order-form"]').trigger("submit");
    await flushPromises();
    expect(posted).toHaveLength(1);
    expect(wrapper.find('[data-shop="order-form"]').exists()).toBe(true);
    expect(wrapper.find('[data-shop="refusal"]').exists()).toBe(true);
    await wrapper.get('[data-shop="cancel"]').trigger("click");
    expect(wrapper.find('[data-shop="order-form"]').exists()).toBe(false);
    expect(posted).toHaveLength(1);
  });

  it("says the shop is empty when it lists nothing for the site", () => {
    const s = hardwareState();
    if (s.shop !== undefined) s.shop.models = [];
    const { wrapper } = mountTab(s, "office");
    expect(text(wrapper.get('[data-shop="empty"]'))).toBe(
      "Nothing to buy here now. Offers can open the shop.",
    );
  });
});
