// The Suppliers drawer (screens/suppliers) on ui-hardware's state: one
// card per supplier in the view's order, its kind, what it covers, its
// clock in the server's words and its business hours; the New Repair
// Ticket form offering exactly the listing's open_ticket entries naming
// the supplier, with the expected-by instant of the listing it reads as it
// opens (none while reading, words when the read fails) and its cost, sending
// open_ticket once (with about only when chosen), a refusal in words never
// resent; the repair tickets open and closed, their status chips and
// threads from the server's instants, Show all past three; the drawer's
// openers (a repair ticket, a new repair ticket with its part chosen); a
// read-only drawer while watching; and never a customer's support ticket.
// @test-link [[req_supplier_interface]]
// @test-link [[req_ui_sites_and_hardware]]
import { flushPromises, mount } from "@vue/test-utils";
import { computed, nextTick, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { ActionEntry } from "../src/actions";
import type { Actions, State } from "../src/api/types.gen";
import SuppliersDrawer from "../src/components/SuppliersDrawer.vue";
import {
  gameMode,
  gameScreenKey,
  tryAgainWait,
  type GameScreen,
  type SuppliersRequest,
} from "../src/gameScreen";
import type { RepairTicket } from "../src/hardware";
import { SpeedTracker } from "../src/speed";
import { GameStore } from "../src/stores/game";
import { joinAnd, kindTag, threadOf, ticketChip } from "../src/suppliers";
import { uiHardware, uiHardwareBoxes } from "./ui-hardware";

const clock = "2027-01-04T01:00:00Z";

const about = {
  type: "enum" as const,
  values: [{ id: "down" }, { id: "slow" }, { id: "other" }],
  optional: true,
};

/** An open_ticket entry as archgm author actions --json prints it. */
function ticketEntry(part: string, supplier: { id: string; kind: string; label: string }) {
  return {
    kind: "open_ticket",
    target: part,
    target_kind: "part",
    label: `Open a repair ticket on ${part}`,
    params: { about },
    supplier,
    expected_by: "2027-01-04T17:00:00Z",
    cost: "0.00",
    cost_note: "included",
  } as ActionEntry;
}

const landlord = { id: "landlord:colo", kind: "landlord", label: "The colo's landlord" };
const isp = { id: "isp:isp-pro", kind: "isp", label: "Pro internet line" };
const vendor = {
  id: "vendor:support-nbd",
  kind: "vendor",
  label: "Next-business-day hardware support",
};

const entries: ActionEntry[] = [
  ticketEntry("line2", landlord),
  ticketEntry("line1", isp),
  ticketEntry("d1", vendor),
  ticketEntry("d2", vendor),
];

function ticket(t: Partial<RepairTicket> & Pick<RepairTicket, "id" | "part">): RepairTicket {
  return {
    supplier: "vendor:support-nbd",
    part_label: t.part,
    about: null,
    opened: "2027-01-04T00:10:00Z",
    status: "open",
    expected_by: "2027-01-04T17:00:00Z",
    known_incident_at: null,
    closed: null,
    ...t,
  };
}

function hardwareState(tickets: RepairTicket[] = []): State {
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
    tickets,
  }) as unknown as State;
}

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function serve(answer: () => Response = () => json({ api: 1, tick: 3601 })) {
  const posted: unknown[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (_path: string, init?: RequestInit) => {
      if ((init?.method ?? "GET") === "POST") {
        posted.push(JSON.parse(String(init?.body)));
        return answer();
      }
      return json({});
    }),
  );
  return posted;
}

/** An answer to the form's read of the listing: loaded or failed, with the listing it read. */
type ListingAnswer = (loaded: boolean, fresh?: ActionEntry[]) => void;

function screenFor(
  state: State | null,
  listing: ActionEntry[] = entries,
  options: { lease?: string | null; stale?: boolean; holdListing?: boolean } = {},
) {
  const store = new GameStore("ui-hardware-1", { lease: () => null });
  const actions: Actions = { api: 1, tick: 3600, actions: listing, more_locked: false };
  Object.assign(store.model, {
    state,
    status: "running",
    connection: "connected",
    lease: options.lease === undefined ? "L" : options.lease,
    actions,
  });
  const rereads: string[] = [];
  store.reread = (what) => void rereads.push(what);
  // The form's reads of the listing: answered at once with the listing
  // held, or held for the test to answer.
  const listingReads: ListingAnswer[] = [];
  store.readListing = () =>
    new Promise<boolean>((done) => {
      const answer: ListingAnswer = (loaded, fresh) => {
        if (fresh !== undefined) {
          store.model.actions = { api: 1, tick: 3601, actions: fresh, more_locked: false };
        }
        done(loaded);
      };
      if (options.holdListing === true) listingReads.push(answer);
      else answer(true);
    });
  const model = store.model;
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    wait: computed(() => tryAgainWait(model)),
    stale: ref(options.stale === true),
    speed: new SpeedTracker({ model, listen: () => () => {} }),
    drawer: ref("suppliers"),
    suppliers: ref({ at: "top" as const }),
    showTab: () => {},
    toggleDrawer: () => {},
    openSuppliers: () => {},
    leave: vi.fn(async () => {}),
  };
  return { screen, rereads, store, listingReads };
}

function mountDrawer(screen: GameScreen, request: SuppliersRequest = { at: "top" }) {
  return mount(SuppliersDrawer, {
    props: { request },
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
}

const card = (w: ReturnType<typeof mountDrawer>, id: string) => w.get(`[data-supplier="${id}"]`);

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

describe("the Suppliers drawer's cards", () => {
  // @test-link [[rule_supplier_kinds]]
  // @test-link [[rule_repair_clocks]]
  it("shows one card per supplier in the view's order, each in the server's words", async () => {
    const { screen } = screenFor(hardwareState());
    const w = mountDrawer(screen);
    await flushPromises();

    const cards = w.findAll(".supplier-card");
    expect(cards.map((c) => c.attributes("data-supplier"))).toEqual([
      "landlord:colo",
      "isp:isp-pro",
      "vendor:support-nbd",
    ]);
    expect(cards.map((c) => c.get("[data-part='supplier-kind']").text())).toEqual([
      "LANDLORD",
      "ISP",
      "VENDOR",
    ]);
    expect(cards.map((c) => c.get("h3").text())).toEqual([
      "The colo's landlord",
      "Pro internet line",
      "Next-business-day hardware support",
    ]);
    expect(cards.map((c) => c.get("[data-part='covers']").text())).toEqual([
      "Repairs the network at The colo",
      "Repairs Internet line line1 at The office",
      "Replaces failed parts of App server, under a support contract",
    ]);
    for (const c of cards) {
      expect(c.get("[data-part='clock']").text()).toBe("within 9 business hours");
      expect(c.get("[data-part='business-hours']").text()).toBe("09:00–18:00, Mon–Fri (UTC+01:00)");
    }
    // Terms once: business hours on the first card, support contract on the first vendor's.
    expect(cards[0]?.find("dt .term").exists()).toBe(true);
    expect(cards[1]?.find("dt .term").exists()).toBe(false);
    expect(cards[2]?.find("[data-part='covers'] .term").text()).toBe("support contract");
    expect(w.get("h2").element).toBe(document.activeElement);
  });

  // @test-link [[rule_supplier_kinds]]
  it("shows a clock with no business hours, and an unknown kind as sent", () => {
    const s = hardwareState();
    s.suppliers = [
      {
        id: "cloud_provider:x",
        kind: "cloud_provider",
        label: "Nimbus",
        covers: { sites: ["office"], parts: [] },
        clock: "best effort, 3 business days",
      },
    ];
    const { screen } = screenFor(s, []);
    const w = mountDrawer(screen);
    const c = card(w, "cloud_provider:x");
    expect(c.get("[data-part='supplier-kind']").text()).toBe("CLOUD PROVIDER");
    expect(c.get("[data-part='covers']").text()).toBe("Covers The office");
    expect(c.get("[data-part='clock']").text()).toBe("best effort, 3 business days");
    expect(c.find("[data-part='business-hours']").exists()).toBe(false);
    expect(c.get("[data-part='no-ticket']").text()).toBe(
      "No repair ticket with Nimbus yet. When something it repairs breaks, send one here; it stays listed with its outcome.",
    );
    expect(c.find("[data-part='new-ticket']").exists()).toBe(false);
  });

  it("joins labels with a final and, and tags kinds", () => {
    expect(joinAnd(["A"])).toBe("A");
    expect(joinAnd(["A", "B", "C"])).toBe("A, B and C");
    expect(kindTag("isp")).toBe("ISP");
    expect(kindTag("status_page")).toBe("STATUS PAGE");
  });

  it("shows loading skeletons until the view is first read", () => {
    const { screen } = screenFor(null);
    const w = mountDrawer(screen);
    expect(w.find("[data-part='suppliers-loading']").exists()).toBe(true);
    expect(w.findAll(".supplier-card")).toHaveLength(0);
  });
});

describe("the New Repair Ticket form", () => {
  it("offers exactly the listing's parts of its supplier, with the server's figures", async () => {
    const { screen } = screenFor(hardwareState());
    const w = mountDrawer(screen);
    const vendorCard = card(w, "vendor:support-nbd");
    const button = vendorCard.get("[data-part='new-ticket']");
    expect(button.attributes("aria-label")).toBe(
      "New repair ticket to Next-business-day hardware support",
    );
    expect(button.attributes("aria-expanded")).toBe("false");
    await button.trigger("click");
    await flushPromises();

    const form = vendorCard.get("form.ticket-form");
    expect(button.attributes("aria-expanded")).toBe("true");
    expect(form.attributes("aria-label")).toBe(
      "New repair ticket to Next-business-day hardware support",
    );
    const options = form.findAll("[data-part='ticket-part'] option");
    expect(options.map((o) => o.text())).toEqual(["Disk d1 · App server", "Disk d2 · App server"]);
    expect((form.get("[data-part='ticket-part']").element as HTMLSelectElement).value).toBe("d1");
    expect(form.get("[data-part='ticket-part']").element).toBe(document.activeElement);
    expect(form.findAll("[data-part='ticket-about'] option").map((o) => o.text())).toEqual([
      "Not said",
      "Down",
      "Slow",
      "Something else",
    ]);
    expect(form.get("[data-part='ticket-expected']").text()).toBe("17:00:00 UTC · 16 h 0 min left");
    expect(form.get("[data-part='ticket-cost']").text()).toBe("$0.00 · included");
    expect(form.get("[data-part='ticket-summary']").text()).toBe(
      "Next-business-day hardware support will look at Disk d1 in App server, expected by Mon 2027-01-04 17:00 UTC. A notice says when the repair ticket closes.",
    );
    // The empty sentence waits while the form is open.
    expect(vendorCard.find("[data-part='no-ticket']").exists()).toBe(false);
  });

  // @test-link [[rule_open_ticket_action]]
  // @test-link [[specification_ui_v04_screen_slots]]
  it("sends open_ticket once, about only when chosen, and says so", async () => {
    const posted = serve();
    const { screen, rereads } = screenFor(hardwareState());
    const w = mountDrawer(screen, { at: "new", supplier: "isp:isp-pro", part: "line1" });
    await flushPromises();
    const form = card(w, "isp:isp-pro").get("form");
    expect(form.get("[data-part='ticket-summary']").text()).toBe(
      "Pro internet line will look at Internet line line1 at The office, expected by Mon 2027-01-04 17:00 UTC. A notice says when the repair ticket closes.",
    );
    await form.get("[data-part='ticket-about']").setValue("slow");
    await form.trigger("submit");
    await flushPromises();
    expect(posted).toEqual([{ kind: "open_ticket", target: "line1", params: { about: "slow" } }]);
    expect(rereads).toEqual(["actions", "state"]);
    expect(card(w, "isp:isp-pro").find("form").exists()).toBe(false);
    expect(w.get("[data-part='suppliers-status']").text()).toBe(
      "Repair ticket sent to Pro internet line for Internet line line1.",
    );
    expect(card(w, "isp:isp-pro").get("h3").element).toBe(document.activeElement);

    // The re-read view shows the new repair ticket: focus moves to it.
    screen.model.state = hardwareState([
      ticket({ id: "ticket-1", part: "line1", supplier: "isp:isp-pro", about: "slow" }),
    ]);
    await flushPromises();
    expect(w.get("[data-ticket='ticket-1'] .repair-ticket-title").element).toBe(
      document.activeElement,
    );

    // Not said sends no about.
    await card(w, "landlord:colo").get("[data-part='new-ticket']").trigger("click");
    await card(w, "landlord:colo").get("form").trigger("submit");
    await flushPromises();
    expect(posted[1]).toEqual({ kind: "open_ticket", target: "line2", params: {} });
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("shows a refusal in words and keeps the form, never resending", async () => {
    const posted = serve(() =>
      json({ error: { code: "action_unavailable", message: "not now" } }, 409),
    );
    const { screen } = screenFor(hardwareState());
    const w = mountDrawer(screen, { at: "new", supplier: "vendor:support-nbd", part: "d2" });
    await flushPromises();
    const form = card(w, "vendor:support-nbd").get("form");
    expect((form.get("[data-part='ticket-part']").element as HTMLSelectElement).value).toBe("d2");
    await form.trigger("submit");
    await flushPromises();
    expect(posted).toHaveLength(1);
    expect(form.get("[data-part='ticket-refusal']").text()).not.toBe("");
    expect(card(w, "vendor:support-nbd").find("form").exists()).toBe(true);
  });

  // @test-link [[specification_ui_v04_store_slices]]
  it("reads the listing as it opens and shows that read's expected-by, never the one held", async () => {
    const posted = serve();
    const { screen, listingReads } = screenFor(hardwareState(), entries, { holdListing: true });
    const w = mountDrawer(screen);
    const vendorCard = card(w, "vendor:support-nbd");
    await vendorCard.get("[data-part='new-ticket']").trigger("click");
    await flushPromises();
    expect(listingReads).toHaveLength(1);

    // Reading: the row stays, its instant does not; Send is held.
    const form = vendorCard.get("form");
    const dd = form.get("[data-part='ticket-expected']");
    expect(dd.attributes("aria-busy")).toBe("true");
    expect(dd.find("time").exists()).toBe(false);
    expect(dd.text()).toBe("Loading…");
    expect(dd.get("span").classes()).toContain("ink-3");
    expect(form.get("[data-part='ticket-summary']").text()).toBe(
      "Next-business-day hardware support will look at Disk d1 in App server. A notice says when the repair ticket closes.",
    );
    const send = form.get("[data-part='ticket-send']");
    expect(send.attributes("aria-disabled")).toBe("true");
    const described = send.attributes("aria-describedby")!.split(" ");
    expect(described.map((id) => document.getElementById(id)?.textContent)).toContain("Loading…");
    await form.trigger("submit");
    await flushPromises();
    expect(posted).toHaveLength(0);
    // Changing the part does not read again.
    await form.get("[data-part='ticket-part']").setValue("d2");
    expect(listingReads).toHaveLength(1);

    // The read answers: its instant, not the held listing's.
    listingReads[0]!(
      true,
      entries.map((e) => ({ ...e, expected_by: "2027-01-04T18:00:00Z" })),
    );
    await flushPromises();
    const read = form.get("[data-part='ticket-expected']");
    expect(read.attributes("aria-busy")).toBeUndefined();
    expect(read.get("time").attributes("datetime")).toBe("2027-01-04T18:00:00Z");
    expect(form.get("[data-part='ticket-summary']").text()).toBe(
      "Next-business-day hardware support will look at Disk d2 in App server, expected by Mon 2027-01-04 18:00 UTC. A notice says when the repair ticket closes.",
    );
    expect(send.attributes("aria-disabled")).toBeUndefined();
    await form.trigger("submit");
    await flushPromises();
    expect(posted).toEqual([{ kind: "open_ticket", target: "d2", params: {} }]);
  });

  it("says a failed read in words, without an instant, and lets Send go", async () => {
    const posted = serve();
    const { screen, listingReads } = screenFor(hardwareState(), entries, { holdListing: true });
    const w = mountDrawer(screen, { at: "new", supplier: "isp:isp-pro", part: "line1" });
    await flushPromises();
    listingReads[0]!(false);
    await flushPromises();
    const form = card(w, "isp:isp-pro").get("form");
    const dd = form.get("[data-part='ticket-expected']");
    expect(dd.find("time").exists()).toBe(false);
    expect(dd.get("span.ink-2").text()).toBe(
      "Could not load it. The repair ticket will show it once sent.",
    );
    expect(form.get("[data-part='ticket-summary']").text()).toBe(
      "Pro internet line will look at Internet line line1 at The office. A notice says when the repair ticket closes.",
    );
    // A later read of the listing shows its figures.
    screen.model.actions = {
      api: 1,
      tick: 3602,
      actions: entries.map((e) => ({ ...e, expected_by: "2027-01-04T19:00:00Z" })),
      more_locked: false,
    };
    await flushPromises();
    expect(form.get("[data-part='ticket-expected'] time").attributes("datetime")).toBe(
      "2027-01-04T19:00:00Z",
    );
    listingReads.length = 0;
    await form.trigger("submit");
    await flushPromises();
    expect(posted).toEqual([{ kind: "open_ticket", target: "line1", params: {} }]);

    // The next opening reads again.
    await card(w, "isp:isp-pro").get("[data-part='new-ticket']").trigger("click");
    expect(listingReads).toHaveLength(1);
  });

  it("keeps one form open, closes on Cancel and Escape, then on the part gone", async () => {
    const { screen } = screenFor(hardwareState());
    const w = mountDrawer(screen);
    await card(w, "isp:isp-pro").get("[data-part='new-ticket']").trigger("click");
    await card(w, "landlord:colo").get("[data-part='new-ticket']").trigger("click");
    expect(w.findAll("form.ticket-form")).toHaveLength(1);
    expect(card(w, "landlord:colo").find("form").exists()).toBe(true);

    await card(w, "landlord:colo").get("[data-part='ticket-cancel']").trigger("click");
    await flushPromises();
    expect(w.findAll("form")).toHaveLength(0);
    expect(card(w, "landlord:colo").get("[data-part='new-ticket']").element).toBe(
      document.activeElement,
    );

    await card(w, "vendor:support-nbd").get("[data-part='new-ticket']").trigger("click");
    await card(w, "vendor:support-nbd").get("form").trigger("keydown", { key: "Escape" });
    expect(w.findAll("form")).toHaveLength(0);
    expect(w.emitted("close")).toBeUndefined();

    // The re-read listing drops the chosen part, then every part of the vendor's.
    await card(w, "vendor:support-nbd").get("[data-part='new-ticket']").trigger("click");
    screen.model.actions = {
      api: 1,
      tick: 3601,
      actions: entries.filter((e) => e.target !== "d1"),
      more_locked: false,
    };
    await flushPromises();
    const select = card(w, "vendor:support-nbd").get("[data-part='ticket-part']");
    expect((select.element as HTMLSelectElement).value).toBe("d2");
    screen.model.actions = {
      api: 1,
      tick: 3602,
      actions: entries.filter((e) => e.supplier?.id !== "vendor:support-nbd"),
      more_locked: false,
    };
    await flushPromises();
    expect(w.findAll("form")).toHaveLength(0);
    expect(card(w, "vendor:support-nbd").find("[data-part='new-ticket']").exists()).toBe(false);
    expect(w.get("[data-part='suppliers-status']").text()).toBe(
      "Next-business-day hardware support has no part to take a repair ticket on now.",
    );
  });

  it("is read-only while watching: no button and no form", async () => {
    const { screen } = screenFor(hardwareState(), entries, { lease: null });
    const w = mountDrawer(screen, { at: "new", supplier: "isp:isp-pro", part: "line1" });
    await flushPromises();
    expect(w.findAll("[data-part='new-ticket']")).toHaveLength(0);
    expect(w.findAll("form")).toHaveLength(0);
  });
});

describe("repair tickets", () => {
  const known = ticket({
    id: "ticket-5",
    part: "line2",
    supplier: "landlord:colo",
    opened: "2027-01-04T00:20:00Z",
    status: "known_incident",
    known_incident_at: "2027-01-04T17:00:00Z",
  });

  // @test-link [[rule_repair_ticket_statuses]]
  it("words each status chip from the server's status", () => {
    expect(ticketChip({ status: "open", closed: null }).text).toBe("OPEN");
    expect(ticketChip({ status: "resolved", closed: clock })).toMatchObject({
      cls: "chip-ok",
      text: "FIXED",
    });
    expect(ticketChip({ status: "no_fault_found", closed: clock }).cls).toBe("chip-neutral");
    expect(ticketChip({ status: "known_incident", closed: null }).cls).toBe("chip-warn");
    expect(ticketChip({ status: "known_incident", closed: clock }).cls).toBe("chip-neutral");
    expect(ticketChip({ status: "replaced_under_warranty", closed: clock })).toEqual({
      cls: "chip-neutral",
      glyph: "",
      text: "REPLACED UNDER WARRANTY",
    });
  });

  it("threads a repair ticket's events from the server's instants, in time order", () => {
    const s = hardwareState();
    const closed = { ...known, closed: "2027-01-05T08:15:00Z" };
    expect(
      threadOf(s, { ...closed, about: "down" }, clock).map(
        (e) => `${e.time}${e.before}${e.term ?? ""}${e.after}`,
      ),
    ).toEqual([
      "Mon 2027-01-04 00:20 UTC · Opened · reported down",
      "Mon 2027-01-04 17:00 UTC · Expected by",
      "Mon 2027-01-04 17:00 UTC · Known incident: a network outage at The colo; the repair ticket closes when the outage ends.",
      "Tue 2027-01-05 08:15 UTC · Closed: known incident, the outage is over",
    ]);
    expect(threadOf(s, known, clock)[1]?.future).toBe(true);
  });

  it("lists open repair tickets newest first, and closed ones behind Show all past three", async () => {
    const closed = (n: number, status: string) =>
      ticket({
        id: `ticket-${n}`,
        part: "d1",
        opened: `2027-01-0${n}T00:00:00Z`,
        expected_by: `2027-01-0${n}T09:00:00Z`,
        status,
        closed: `2027-01-0${n}T08:00:00Z`,
      });
    const { screen } = screenFor(
      hardwareState([
        closed(1, "resolved"),
        closed(2, "no_fault_found"),
        closed(3, "resolved"),
        closed(4, "replaced_under_warranty"),
        known,
        ticket({ id: "ticket-6", part: "d2", opened: "2027-01-04T00:30:00Z" }),
      ]),
      [],
    );
    const w = mountDrawer(screen, { at: "ticket", ticket: "ticket-1" });
    await flushPromises();

    const v = card(w, "vendor:support-nbd");
    expect(
      v.findAll("[data-part='open-tickets'] > li").map((l) => l.attributes("data-ticket")),
    ).toEqual(["ticket-6"]);
    // Opened at ticket-1, behind Show all: the list unfolds, its title focused.
    expect(
      v.findAll("[data-part='closed-tickets'] > li").map((l) => l.attributes("data-ticket")),
    ).toEqual(["ticket-4", "ticket-3", "ticket-2", "ticket-1"]);
    expect(w.get("[data-ticket='ticket-1'] .repair-ticket-title").element).toBe(
      document.activeElement,
    );
    const all = v.get("[data-part='show-all']");
    expect(all.text()).toBe("Show fewer");
    await all.trigger("click");
    expect(v.findAll("[data-part='closed-tickets'] > li")).toHaveLength(3);
    expect(all.text()).toBe("Show all 4 closed repair tickets");
    expect(all.attributes("aria-expanded")).toBe("false");

    const open = w.get("[data-ticket='ticket-6']");
    expect(open.get(".repair-ticket-title").text()).toBe("Disk d2 · App server");
    expect(open.get("[data-part='ticket-status']").text()).toBe("○ OPEN");
    expect(open.get("[data-part='ticket-due']").text()).toBe(
      "expected by 17:00:00 UTC · 16 h 0 min left",
    );
    expect(w.get("[data-ticket='ticket-2'] [data-part='ticket-status']").text()).toBe(
      "● NO FAULT FOUND",
    );
    expect(w.get("[data-ticket='ticket-2'] [data-event='closed']").text()).toBe(
      "Sat 2027-01-02 08:00 UTC · Closed: no fault found",
    );
    expect(w.get("[data-ticket='ticket-2'] [data-event='closed'] .term").text()).toBe(
      "no fault found",
    );
    expect(w.find("[data-ticket='ticket-2'] [data-part='ticket-due']").exists()).toBe(false);

    const k = w.get("[data-ticket='ticket-5']");
    expect(k.get("[data-part='ticket-status']").text()).toBe("△ KNOWN INCIDENT");
    expect(k.get("[data-event='known_incident'] .term").text()).toBe("Known incident");
    expect(k.get("[data-event='expected']").attributes("data-future")).toBe("true");
  });

  it("marks a status chip last known while not current", async () => {
    const { screen } = screenFor(hardwareState([ticket({ id: "ticket-1", part: "d1" })]), [], {
      stale: true,
    });
    const w = mountDrawer(screen);
    await nextTick();
    const chip = w.get("[data-ticket='ticket-1'] [data-part='ticket-status']");
    expect(chip.attributes("data-stale")).toBe("true");
    expect(chip.text()).toBe("Last known: ○ OPEN");
  });

  it("says repair ticket, never a ticket alone or a support ticket", async () => {
    const { screen } = screenFor(hardwareState([ticket({ id: "ticket-1", part: "d1" }), known]));
    const w = mountDrawer(screen, { at: "new", supplier: "isp:isp-pro", part: "line1" });
    await flushPromises();
    const text = w.text();
    expect(text).not.toMatch(/support ticket/i);
    expect(text.replace(/repair tickets?/gi, "")).not.toMatch(/ticket/i);
  });
});
