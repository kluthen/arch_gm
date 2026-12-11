// The words of the Suppliers drawer (screens/suppliers): a supplier's kind
// tag, what it covers and its business hours; a repair ticket's part, its
// status chip and its thread. Every instant, clock and status is the
// server's, written and never computed; a supplier, a site, a box and a
// part are named by their labels in the view, looked up by id.
// @spec-link [[req_supplier_interface]]
// @spec-link [[rule_supplier_kinds]]
// @spec-link [[rule_repair_ticket_statuses]]
// @spec-link [[rule_repair_clocks]]
// @spec-link [[rule_ui_holds_no_rule]]
import type { State } from "./api/types.gen";
import { minuteInstant, utcOffset } from "./format";
import { hardwarePart, siteOf, type RepairTicket, type Supplier } from "./hardware";
import { fill, messages } from "./messages";
import { partName } from "./partRow";

const s = messages.suppliers;

type View = Pick<State, "boxes" | "sites" | "inventory" | "suppliers" | "tickets"> | null;

/** A value the UI does not know, as sent: underscores as spaces. */
const asSent = (value: string) => value.replaceAll("_", " ");

/** A supplier's kind tag: "LANDLORD", "ISP", "VENDOR", another kind as sent in capitals. */
export function kindTag(kind: string): string {
  return s.kinds[kind] ?? asSent(kind).toUpperCase();
}

/** Labels joined with ", " and a final " and ". */
export function joinAnd(labels: readonly string[]): string {
  if (labels.length <= 1) return labels[0] ?? "";
  return `${labels.slice(0, -1).join(s.listComma)}${s.listAnd}${labels.at(-1) ?? ""}`;
}

const siteLabel = (view: View, site: string) => siteOf(view, site)?.label ?? site;
const boxLabel = (view: View, box: string) => view?.boxes.find((b) => b.id === box)?.label ?? box;

/** A part by its Part Row name; a part the inventory does not list, its id as sent. */
export function partWords(view: View, part: string): string {
  const found = hardwarePart(view, part);
  return found === undefined ? part : partName(found.part);
}

/**
 * Where a part stands, for its repair ticket: its box's label for a part
 * in a box, its site's otherwise; null when the inventory does not list it.
 */
export function partWhere(view: View, part: string): string | null {
  const found = hardwarePart(view, part);
  if (found === undefined) return null;
  return found.part.box === null ? siteLabel(view, found.site) : boxLabel(view, found.part.box);
}

/** A New Repair Ticket option, a part as its repair ticket names it: "Internet line line1 · The office". */
export function partOption(view: View, part: string): string {
  const where = partWhere(view, part);
  const name = partWords(view, part);
  return where === null ? name : `${name}${fill(s.ticketWhere, { where })}`;
}

/** A part and its site in a sentence: "Internet line line1 at The office". */
function partAtSite(view: View, part: string): string {
  const found = hardwarePart(view, part);
  const name = partWords(view, part);
  return found === undefined
    ? name
    : fill(s.partAt, { part: name, site: siteLabel(view, found.site) });
}

/**
 * What a supplier repairs, by kind: the landlord the network at its
 * sites, an ISP its lines with their sites, a vendor the parts of its
 * boxes under a support contract (the words before the term and the
 * term, so that the card marks it), any other kind its parts, or its
 * sites when it gives none.
 */
export function coversWords(
  view: View,
  supplier: Pick<Supplier, "kind" | "covers">,
): { text: string; term: string | null } {
  const { sites, parts } = supplier.covers;
  switch (supplier.kind) {
    case "landlord":
      return {
        text: fill(s.coversLandlord, { sites: joinAnd(sites.map((x) => siteLabel(view, x))) }),
        term: null,
      };
    case "isp":
      return {
        text: fill(s.coversIsp, { parts: parts.map((p) => partAtSite(view, p)).join(s.listComma) }),
        term: null,
      };
    case "vendor": {
      const boxes: string[] = [];
      for (const p of parts) {
        const box = hardwarePart(view, p)?.part.box;
        if (box !== null && box !== undefined && !boxes.includes(box)) boxes.push(box);
      }
      return {
        text: fill(s.coversVendorBefore, {
          boxes: joinAnd(boxes.map((b) => boxLabel(view, b))),
        }),
        term: s.coversVendorTerm,
      };
    }
    default: {
      const named =
        parts.length > 0
          ? parts.map((p) => partWords(view, p))
          : sites.map((x) => siteLabel(view, x));
      return { text: fill(s.coversOther, { parts: named.join(s.listComma) }), term: null };
    }
  }
}

/**
 * A supplier's business hours, as the Site tab's head writes a site's:
 * "09:00–18:00, Mon–Fri (UTC+01:00)"; each site named before its own when
 * it covers several. Null when the view gives none (a clock that counts
 * every hour).
 */
export function businessHoursWords(view: View, hours: Supplier["business_hours"]): string | null {
  if (hours === undefined || hours.length === 0) return null;
  const words = hours.map((h) => {
    const offset = siteOf(view, h.site)?.utc_offset;
    const text = fill(s.businessHours, {
      from: h.from,
      to: h.to,
      offset: offset === undefined ? "" : utcOffset(offset),
    }).trimEnd();
    return hours.length === 1
      ? text
      : fill(s.businessHoursAt, { site: siteLabel(view, h.site), hours: text });
  });
  return words.join(s.businessHoursSeparator);
}

/** A supplier's repair tickets, open (closed null, newest opened first) and closed (newest closed first). */
export function ticketsOf(
  view: View,
  supplier: string,
): { open: RepairTicket[]; closed: RepairTicket[] } {
  const mine = (view?.tickets ?? []).filter((t) => t.supplier === supplier);
  return {
    open: mine
      .filter((t) => t.closed === null)
      .toSorted((a, b) => Date.parse(b.opened) - Date.parse(a.opened)),
    closed: mine
      .filter((t) => t.closed !== null)
      .toSorted((a, b) => Date.parse(b.closed ?? "") - Date.parse(a.closed ?? "")),
  };
}

/** A repair ticket's status chip, from its status and whether it has closed. */
export function ticketChip(ticket: Pick<RepairTicket, "status" | "closed">): {
  cls: string;
  glyph: string;
  text: string;
} {
  if (ticket.status === "known_incident" && ticket.closed !== null) return s.knownIncidentClosed;
  return (
    s.statuses[ticket.status] ?? {
      cls: "chip-neutral",
      glyph: "",
      text: asSent(ticket.status).toUpperCase(),
    }
  );
}

/** One dated event of a repair ticket's thread. */
export interface ThreadEvent {
  readonly event: "opened" | "expected" | "known_incident" | "closed";
  readonly at: string;
  /** The instant, as a Minute instant. */
  readonly time: string;
  /** The words after the instant, around an optional term. */
  readonly before: string;
  readonly term: string | null;
  readonly after: string;
  /** An Expected by still ahead of the clock (display only). */
  readonly future: boolean;
}

/**
 * A repair ticket's thread, its dated events in time order: Opened (with
 * what was reported), Expected by, Known incident when it became one,
 * Closed by its status.
 */
export function threadOf(view: View, ticket: RepairTicket, clock: string): ThreadEvent[] {
  const event = (
    kind: ThreadEvent["event"],
    at: string,
    before: string,
    term: string | null = null,
    after = "",
  ): ThreadEvent => ({
    event: kind,
    at,
    time: minuteInstant(at),
    before,
    term,
    after,
    future: kind === "expected" && clock !== "" && Date.parse(at) > Date.parse(clock),
  });
  const about =
    ticket.about === null
      ? ""
      : (s.abouts[ticket.about] ?? fill(s.aboutAsSent, { about: asSent(ticket.about) }));
  const events = [
    event("opened", ticket.opened, `${s.eventOpened}${about}`),
    event("expected", ticket.expected_by, s.eventExpected),
  ];
  if (ticket.known_incident_at !== null) {
    const site = hardwarePart(view, ticket.part)?.site;
    events.push(
      event(
        "known_incident",
        ticket.known_incident_at,
        s.eventKnownBefore,
        s.eventKnownTerm,
        fill(s.eventKnownAfter, { site: site === undefined ? "" : siteLabel(view, site) }),
      ),
    );
  }
  if (ticket.closed !== null) {
    switch (ticket.status) {
      case "resolved":
        events.push(event("closed", ticket.closed, `${s.eventClosed}${s.closedResolved}`));
        break;
      case "no_fault_found":
        events.push(event("closed", ticket.closed, s.eventClosed, s.closedNoFaultTerm));
        break;
      case "known_incident":
        events.push(event("closed", ticket.closed, `${s.eventClosed}${s.closedKnownIncident}`));
        break;
      default:
        events.push(event("closed", ticket.closed, `${s.eventClosed}${asSent(ticket.status)}`));
    }
  }
  // In time order; events at the same instant keep the order above.
  return events.toSorted((a, b) => Date.parse(a.at) - Date.parse(b.at));
}
