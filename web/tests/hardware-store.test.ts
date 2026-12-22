// The game store's v0.4 slices on ui-hardware's state (hardware.ts): each
// selector looks the server's values up and fills nothing in; a part whose
// status is null stays null, never working; a part entry of the listing
// reaches its part only, a site entry its site only.
// @test-link [[req_ui_sites_and_hardware]]
import { describe, expect, it } from "vitest";
import type { Actions, State } from "../src/api/types.gen";
import {
  arrayOf,
  hardwarePart,
  hasSuppliers,
  openTicketOf,
  partEntries,
  partsOfBox,
  partsOfSite,
  playerLocation,
  shopModelsFor,
  siteEntries,
  siteInventory,
  siteOf,
  siteOfBox,
  sites,
  sparesOf,
  supplierOf,
  ticketOf,
  type RepairTicket,
} from "../src/hardware";
import { uiHardware } from "./ui-hardware";

const state = uiHardware;
const ids = (xs: readonly { id: string }[]) => xs.map((x) => x.id);

describe("the hardware selectors on ui-hardware", () => {
  it("give the sites, each looked up by id", () => {
    expect(ids(sites(state))).toEqual(["office", "colo"]);
    expect(siteOf(state, "office")).toMatchObject({
      label: "The office",
      remote_hands: { cost: "60.00" },
      contractor: { cost: "90.00" },
      attended: true,
      known: true,
    });
    expect(siteOf(state, "colo")).toMatchObject({
      remote_hands: null,
      contractor: { cost: "120.00" },
      attended: false,
      known: false,
    });
    expect(siteOf(state, "elsewhere")).toBeUndefined();
  });

  it("give the player elsewhere from the start", () => {
    expect(playerLocation(state)).toEqual({
      site: null,
      travelling: null,
      arriving: null,
      then: [],
      started_at: null,
    });
  });

  it("give a hardware part by id with its site, its label as the view names it", () => {
    expect(hardwarePart(state, "d1")).toMatchObject({
      site: "office",
      part: {
        label: "Disk d1 of App server",
        model_label: "4 TB NAS hard drive",
        status: "working",
      },
    });
    expect(hardwarePart(state, "nope")).toBeUndefined();
  });

  // @test-link [[rule_hardware_status_known_only_where_someone_looks]]
  it("leave a status, an array state and a power the colo does not know null", () => {
    expect(hardwarePart(state, "d3")?.part.status).toBeNull();
    expect(arrayOf(state, "db")).toMatchObject({ level: "single", state: null });
    expect(siteInventory(state, "colo")?.power).toBeNull();
    expect(siteInventory(state, "office")?.power).toBe("on");
    for (const part of siteInventory(state, "colo")?.parts ?? []) {
      expect(part.status, part.id).toBeNull();
    }
  });

  it("give a box's parts and a site's own parts, in the game's part order", () => {
    expect(ids(partsOfBox(state, "app"))).toEqual(["d1", "d2", "p1"]);
    expect(ids(partsOfBox(state, "db"))).toEqual(["d3", "p2"]);
    expect(ids(partsOfSite(state, "office"))).toEqual(["sw1", "line1", "ups1"]);
    expect(siteOfBox(state, "db")).toBe("colo");
    expect(siteOfBox(state, "cloud-box")).toBeUndefined();
  });

  it("give the spares of a model and the shop's models for a site", () => {
    expect(sparesOf(state, "office", "hdd-4tb-nas")?.count).toBe(1);
    expect(sparesOf(state, "colo", "hdd-4tb-nas")).toBeUndefined();
    expect(ids(shopModelsFor(state, "colo"))).toEqual([
      "hdd-4tb-nas",
      "ssd-1tb",
      "psu-550w",
      "ups-1500va",
      "support-nbd",
    ]);
  });

  it("give the suppliers, and a part's open repair ticket as the server keeps it", () => {
    expect(hasSuppliers(state)).toBe(true);
    expect(hasSuppliers({ suppliers: [] } as unknown as State)).toBe(false);
    expect(hasSuppliers(null)).toBe(false);
    expect(supplierOf(state, "isp:isp-pro")?.label).toBe("Pro internet line");
    const ticket = (id: string, status: string, closed: string | null): RepairTicket => ({
      id,
      supplier: "isp:isp-pro",
      part: "line1",
      part_label: "Internet line line1 at The office",
      about: null,
      opened: "2027-01-04T00:02:00Z",
      status,
      expected_by: "2027-01-04T17:00:00Z",
      known_incident_at: null,
      closed,
    });
    const tickets = [
      ticket("ticket-1", "no_fault_found", "2027-01-04T10:00:00Z"),
      ticket("ticket-2", "known_incident", null),
    ];
    const withTickets = { ...state, tickets };
    expect(openTicketOf(withTickets, "line1")?.id).toBe("ticket-2");
    expect(openTicketOf(withTickets, "sw1")).toBeUndefined();
    expect(ticketOf(withTickets, "ticket-1")?.status).toBe("no_fault_found");
  });

  // @test-link [[specification_ui_v04_store_slices]]
  it("route a part entry to its part only and a site entry to its site only", () => {
    const entry = (kind: string, target: string, target_kind: string) => ({
      kind,
      target,
      target_kind,
      label: kind,
      params: {},
    });
    const actions: Actions = {
      api: 1,
      tick: 0,
      more_locked: false,
      actions: [
        entry("restart", "app", "box"),
        entry("go_on_site", "office", "site"),
        entry("go_on_site", "colo", "site"),
        entry("swap_part", "d1", "part"),
        entry("open_ticket", "line1", "part"),
        entry("swap_part", "office", "box"),
      ],
    };
    expect(partEntries(actions, "d1").map((a) => a.kind)).toEqual(["swap_part"]);
    expect(partEntries(actions, "office")).toEqual([]);
    expect(siteEntries(actions, "office").map((a) => a.kind)).toEqual(["go_on_site"]);
    expect(siteEntries(actions, "d1")).toEqual([]);
    expect(partEntries(null, "d1")).toEqual([]);
  });

  // @test-link [[specification_ui_v04_store_slices]]
  it("hold no hardware slice in a game without a hardware block", () => {
    const bare = {} as State;
    expect(sites(bare)).toEqual([]);
    expect(playerLocation(bare)).toBeUndefined();
    expect(partsOfBox(bare, "app")).toEqual([]);
    expect(hasSuppliers(bare)).toBe(false);
  });
});
