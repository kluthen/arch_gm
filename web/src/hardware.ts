// The game store's v0.4 slices, read from one place: the player view's
// sites, the player's location, the asset inventory, the shop, suppliers
// and repair tickets, held in the state as the server sent them. Every
// selector looks a value up and derives nothing: a null status, array
// state or power stays null, shown as not known, never as working; every
// instant is the server's. A part, a site and a supplier are named by
// their labels in the view. The inventory's parts are hardware parts,
// apart from the store's read parts (stores/game.ts's Part).
// @spec-link [[req_ui_sites_and_hardware]]
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
// @spec-link [[rule_ui_holds_no_rule]]
import type { State } from "./api/types.gen";
import { listingEntries, type ActionEntry } from "./stores/game";

type Hardware = Pick<State, "sites" | "player" | "inventory" | "shop" | "suppliers" | "tickets">;
type Listing = Parameters<typeof listingEntries>[0];

export type Site = NonNullable<State["sites"]>[number];
export type PlayerLocation = NonNullable<State["player"]>;
export type SiteInventory = NonNullable<State["inventory"]>[number];
/** A part of the asset inventory: one piece of hardware installed on a site. */
export type HardwarePart = SiteInventory["parts"][number];
export type SiteArray = SiteInventory["arrays"][number];
export type Spare = SiteInventory["spares"][number];
export type ShopModel = NonNullable<State["shop"]>["models"][number];
export type Supplier = NonNullable<State["suppliers"]>[number];
export type RepairTicket = NonNullable<State["tickets"]>[number];

/** The view's sites, in scenario order; none in a game without a hardware block. */
export function sites(state: Hardware | null): readonly Site[] {
  return state?.sites ?? [];
}

/** A site by its id; undefined when the view does not hold it. */
export function siteOf(state: Hardware | null, id: string): Site | undefined {
  return sites(state).find((s) => s.id === id);
}

/** A site's label in the view; its id when the view does not hold it. */
// @spec-link [[specification_ui_v04_store_slices]]
export function siteLabel(state: Hardware | null, id: string): string {
  return siteOf(state, id)?.label ?? id;
}

/** A site's asset inventory; undefined when the view does not hold it. */
export function siteInventory(state: Hardware | null, site: string): SiteInventory | undefined {
  return state?.inventory?.find((i) => i.site === site);
}

/** A hardware part by its id, with the site it stands on; undefined when the inventory does not hold it. */
export function hardwarePart(
  state: Hardware | null,
  id: string,
): { part: HardwarePart; site: string } | undefined {
  for (const inventory of state?.inventory ?? []) {
    const part = inventory.parts.find((p) => p.id === id);
    if (part !== undefined) return { part, site: inventory.site };
  }
  return undefined;
}

/** The parts of a box, in the game's part order: none for a box with no site. */
export function partsOfBox(state: Hardware | null, box: string): HardwarePart[] {
  return (state?.inventory ?? []).flatMap((i) => i.parts.filter((p) => p.box === box));
}

/** The parts of a site itself (its switch, lines, UPS), in the game's part order. */
export function partsOfSite(state: Hardware | null, site: string): HardwarePart[] {
  return siteInventory(state, site)?.parts.filter((p) => p.box === null) ?? [];
}

/** The site a box stands on, by the inventory; undefined for a box with no site (the cloud). */
export function siteOfBox(state: Hardware | null, box: string): string | undefined {
  return state?.inventory?.find(
    (i) => i.arrays.some((a) => a.box === box) || i.parts.some((p) => p.box === box),
  )?.site;
}

/** A site box's array; undefined for a box with no site. */
export function arrayOf(state: Hardware | null, box: string): SiteArray | undefined {
  for (const inventory of state?.inventory ?? []) {
    const array = inventory.arrays.find((a) => a.box === box);
    if (array !== undefined) return array;
  }
  return undefined;
}

/** A supplier by its id; undefined when the view does not hold it. */
export function supplierOf(state: Hardware | null, id: string): Supplier | undefined {
  return state?.suppliers?.find((s) => s.id === id);
}

/** Whether the view gives at least one supplier: the Suppliers button's presence. */
export function hasSuppliers(state: Hardware | null): boolean {
  return (state?.suppliers?.length ?? 0) > 0;
}

/** A repair ticket by its id; undefined when the view does not hold it. */
export function ticketOf(state: Hardware | null, id: string): RepairTicket | undefined {
  return state?.tickets?.find((t) => t.id === id);
}

/**
 * A part's open repair ticket, as sent: the latest one the server has not
 * closed (a known incident stays open until its outage ends); undefined
 * when none.
 */
export function openTicketOf(state: Hardware | null, part: string): RepairTicket | undefined {
  return (state?.tickets ?? []).filter((t) => t.part === part && t.closed === null).at(-1);
}

/** The spares of a model on a site's shelf: its spares entry, undefined when none is listed. */
export function sparesOf(state: Hardware | null, site: string, model: string): Spare | undefined {
  return siteInventory(state, site)?.spares.find((s) => s.model === model);
}

/** The shop's models that may be ordered or installed for a site, in the shop's order. */
export function shopModelsFor(state: Hardware | null, site: string): ShopModel[] {
  return (state?.shop?.models ?? []).filter((m) => m.sites.includes(site));
}

/** Where the player is; undefined in a game without a hardware block. */
export function playerLocation(state: Hardware | null): PlayerLocation | undefined {
  return state?.player;
}

/** The listing's entries targeting one part: its row's actions, in the listing's order. */
// @spec-link [[specification_ui_v04_store_slices]]
export function partEntries(actions: Listing, part: string): ActionEntry[] {
  return listingEntries(actions, "part").filter((a) => a.target === part);
}

/** The listing's entries targeting one site: the Site tab's actions, in the listing's order. */
// @spec-link [[specification_ui_v04_store_slices]]
export function siteEntries(actions: Listing, site: string): ActionEntry[] {
  return listingEntries(actions, "site").filter((a) => a.target === site);
}
