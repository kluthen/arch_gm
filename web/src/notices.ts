// Each notice in words (screens/game, Notice Wording; v0.2 MS §7.3, spec
// D133): the UI words a notice itself from its kind and its fields, in the
// screen's Formats (amounts with the scenario's currency, boxes and
// segments by their labels, instants as the clock shows them, objectives
// as the briefing words them, the end's reason in words). The server's
// `text` is shown only for a kind, or a field set, the wording does not
// know (spec D177): v0.2 renames nothing v0.1 ships. v0.3's kinds are
// worded the same way: accounts by their labels in their contract
// segment's accounts (lost ones included), offers by the notice's title.
// @spec-link [[rule_alerts_and_notices_never_look_alike]]
// @spec-link [[rule_ui_reads_player_view_only]]
// @spec-link [[module_ui_words]]
// v0.4's hardware notices name sites and boxes by their labels, a part as
// its row names it (its label in the inventory, else the notice's
// part_label), a model and a supplier by the notice's own labels, and carry
// the link their row adds: Open site, Open box or Open in Suppliers.
// @spec-link [[specification_ui_notice_wording]]
// @spec-link [[rule_notice_kinds]]
// @spec-link [[rule_hardware_notice_kinds]]
import {
  amount,
  count,
  countOf,
  gameDate,
  isZeroAmount,
  minuteInstant,
  shortTime,
  wholeField,
} from "./format";
import { fill, messages } from "./messages";
import {
  objectiveWords,
  outcomeShort,
  type ObjectiveScenario,
  type ObjectiveSpec,
} from "./objectives";

/** A notice as the journal or the stream gives it. */
export interface NoticeLike {
  readonly kind: string;
  readonly text: string;
  readonly fields?: readonly { readonly name: string; readonly value: string }[];
}

interface Named {
  readonly id: string;
  readonly label: string;
}

/**
 * What the wording reads of the game: the player view's names (boxes,
 * segments with a contract segment's accounts, offers), currency, clock
 * and objectives.
 */
export interface NoticeContext {
  readonly boxes: readonly Named[];
  readonly segments: readonly (Named & {
    readonly kind?: string;
    readonly accounts?: readonly Named[];
  })[];
  /** The state's offers: a notice naming one the state does not hold shows its text. */
  readonly offers?: readonly { readonly id: string }[];
  /** The state's sites, in a game with a hardware block. */
  readonly sites?: readonly Named[];
  /** The asset inventory, by site: a part is named by its label there. */
  readonly inventory?: readonly {
    readonly site: string;
    readonly parts: readonly { readonly id: string; readonly label: string }[];
  }[];
  readonly currency: string;
  /** The clock's instant: an "up at" on another day says its day. */
  readonly clock: string;
  readonly start: string;
  readonly end: string;
  readonly objectives: readonly ObjectiveSpec[];
}

export interface NoticeWords {
  readonly text: string;
  /** The game-started row's "Read the briefing" link follows the words. */
  readonly briefing: boolean;
  /** The offer_received row's "Read the offer" link follows the words: the offer's id. */
  readonly offer?: string;
  /**
   * A hardware notice's link after the words: Open site or Open box on a
   * site or box the state holds, with its label; Open in Suppliers on the
   * notice's repair ticket, with its part's name.
   */
  readonly link?: NoticeLink;
  /** The words start with a term (action_failed's "Could not reach"): its key and its words. */
  readonly term?: { readonly key: string; readonly words: string };
  /** The words are the server's text: the kind or its fields are not known here. */
  readonly fallback: boolean;
}

export type NoticeLink =
  | { readonly kind: "site"; readonly id: string; readonly label: string }
  | { readonly kind: "box"; readonly id: string; readonly label: string }
  | { readonly kind: "ticket"; readonly id: string; readonly part: string };

const n = messages.notices;

/** A part notice's fields: the part, its label, then its box or its site. */
const PART = ["part", "part_label"] as const;
const PLACE = ["box", "site"] as const;
/** A repair ticket notice's fields. */
const TICKET = [
  "ticket",
  "supplier",
  "supplier_kind",
  "supplier_label",
  "part",
  "part_label",
  "status",
] as const;

/** Each kind's fields, by their API names: the required ones, then the optional ones. */
const KINDS: Readonly<Record<string, { fields: readonly string[]; optional?: readonly string[] }>> =
  {
    game_started: { fields: ["briefing"] },
    customers_lost: { fields: ["segment", "unhappy", "other"] },
    customers_won: { fields: ["segment", "count"], optional: ["source"] },
    billing: {
      fields: ["revenue", "charges", "expenses", "balance"],
      optional: ["invoice_payments"],
    },
    action_started: { fields: ["kind", "target"], optional: ["size", "up_at"] },
    action_completed: { fields: ["kind", "target"] },
    objective_met: { fields: ["index", "kind"] },
    objective_failed: { fields: ["index", "kind"] },
    game_ended: { fields: ["outcome", "reason"] },
    offer_received: { fields: ["offer", "title", "deadline"] },
    offer_accepted: { fields: ["offer", "title"] },
    offer_declined: { fields: ["offer", "title"] },
    offer_lapsed: { fields: ["offer", "title"] },
    marketing_push_announced: { fields: ["segment", "starts"] },
    marketing_push_started: { fields: ["segment", "ends"] },
    support_tickets: { fields: ["segment", "count", "since"] },
    social_spike: { fields: ["mentions"] },
    refund_requested: { fields: ["segment", "count", "amount"] },
    renewal_upcoming: { fields: ["segment", "account", "renewal", "outlook"] },
    account_renewed: { fields: ["segment", "account", "next_renewal"] },
    account_lost: { fields: ["segment", "account", "cause"] },
    segment_activated: { fields: ["segment"] },
    arrived_on_site: { fields: ["site"] },
    parts_delivered: { fields: ["site", "model", "model_label", "count"] },
    part_swapped: { fields: [...PART, "model", "model_label", "by"], optional: PLACE },
    part_installed: { fields: [...PART, "model", "model_label", "by"], optional: PLACE },
    line_installed: { fields: [...PART, "model", "model_label", "site"] },
    rebuild_started: { fields: ["box"], optional: ["ends"] },
    rebuild_finished: { fields: ["box"] },
    rebuild_failed: { fields: ["box", "cause"] },
    reinstall_finished: { fields: ["box"] },
    action_failed: { fields: ["kind", "target", "reason"] },
    ticket_opened: { fields: TICKET, optional: ["expected_by"] },
    ticket_updated: { fields: TICKET },
    ticket_resolved: { fields: TICKET },
  };

/** The kinds the UI words, in the table's order. */
export const WORDED_KINDS: readonly string[] = Object.keys(KINDS);

/** The billing notice's parts, in the order the row shows them. */
const BILLING_PARTS = ["revenue", "invoice_payments", "charges", "expenses"] as const;

/** Thrown inside the wording when the fields cannot be used: the server's text shows. */
class Unworded extends Error {}

const DECIMAL = /^-?\d+(?:\.\d+)?$/;

function fieldsOf(notice: NoticeLike): Map<string, string> {
  const spec = KINDS[notice.kind];
  if (spec === undefined) throw new Unworded();
  const known = new Set([...spec.fields, ...(spec.optional ?? [])]);
  const out = new Map<string, string>();
  for (const f of notice.fields ?? []) {
    if (!known.has(f.name) || out.has(f.name)) throw new Unworded();
    out.set(f.name, f.value);
  }
  for (const name of spec.fields) if (!out.has(name)) throw new Unworded();
  return out;
}

function field(fields: Map<string, string>, name: string, pattern?: RegExp): string {
  const value = fields.get(name);
  if (value === undefined || (pattern !== undefined && !pattern.test(value))) {
    throw new Unworded();
  }
  return value;
}

function whole(fields: Map<string, string>, name: string): number {
  const value = wholeField(field(fields, name));
  if (value === null) throw new Unworded();
  return value;
}

function label(list: readonly Named[], id: string): string {
  const found = list.find((x) => x.id === id);
  if (found === undefined) throw new Unworded();
  return found.label;
}

/** An instant field, as the canonical form writes it (RFC 3339). */
function instant(fields: Map<string, string>, name: string): string {
  const value = field(fields, name);
  if (Number.isNaN(Date.parse(value))) throw new Unworded();
  return value;
}

/** The segment and the account a notice names, by their labels; a lost account included. */
function account(fields: Map<string, string>, ctx: NoticeContext) {
  const id = field(fields, "segment");
  const segment = ctx.segments.find((s) => s.id === id);
  if (segment === undefined) throw new Unworded();
  return {
    segment: segment.label,
    account: label(segment.accounts ?? [], field(fields, "account")),
  };
}

/** An offer the notice names, which the state must hold: by its title, in curly quotes. */
function offer(fields: Map<string, string>, ctx: NoticeContext) {
  const id = field(fields, "offer");
  if (!(ctx.offers ?? []).some((o) => o.id === id)) throw new Unworded();
  return { id, title: field(fields, "title") };
}

function actionWord(kind: string): string {
  const word = n.actions[kind];
  if (word === undefined) throw new Unworded();
  return word;
}

/** A part as its row names it: its label in the inventory, else the notice's part_label. */
function partName(fields: Map<string, string>, ctx: NoticeContext): string {
  const id = field(fields, "part");
  for (const inventory of ctx.inventory ?? []) {
    const part = inventory.parts.find((p) => p.id === id);
    if (part !== undefined) return part.label;
  }
  return field(fields, "part_label");
}

/** The site of the part a notice names, by its label; unworded when the inventory does not hold it. */
function partSite(fields: Map<string, string>, ctx: NoticeContext): string {
  const id = field(fields, "part");
  const inventory = (ctx.inventory ?? []).find((i) => i.parts.some((p) => p.id === id));
  if (inventory === undefined) throw new Unworded();
  return label(ctx.sites ?? [], inventory.site);
}

/** A doer in words: by you, by remote hands, by the contractor. */
function doer(fields: Map<string, string>): string {
  const words = n.doers[field(fields, "by")];
  if (words === undefined) throw new Unworded();
  return words;
}

/** A repair ticket's status as sent, underscores as spaces. */
function statusWords(fields: Map<string, string>): string {
  return field(fields, "status").replaceAll("_", " ");
}

const customers = (k: number) => count(k, n.customer, n.customers);

/** The game an objective in a notice belongs to, as the objective's words read it. */
function objectiveScenario(ctx: NoticeContext): ObjectiveScenario {
  return { start: ctx.start, end: ctx.end, currency: ctx.currency, segments: ctx.segments };
}

function objective(fields: Map<string, string>, ctx: NoticeContext, met: boolean): string {
  const index = whole(fields, "index");
  const number = index + 1;
  const spec = ctx.objectives.find((o) => o.index === index);
  const words = spec === undefined ? null : objectiveWords(spec, objectiveScenario(ctx));
  if (words === null || words.data !== undefined) {
    return fill(met ? n.objectiveMetBare : n.objectiveFailedBare, { n: number });
  }
  return fill(met ? n.objectiveMet : n.objectiveFailed, { n: number, objective: words.text });
}

function word(notice: NoticeLike, ctx: NoticeContext): string {
  const fields = fieldsOf(notice);
  const money = (name: string) => amount(field(fields, name, DECIMAL), ctx.currency);
  switch (notice.kind) {
    case "game_started":
      return n.gameStarted;
    case "customers_lost": {
      const segment = label(ctx.segments, field(fields, "segment"));
      const unhappy = whole(fields, "unhappy");
      const other = whole(fields, "other");
      const values = { customers: customers(unhappy + other), segment, unhappy, other };
      if (unhappy > 0 && other > 0) return fill(n.customersLost, values);
      if (unhappy > 0) return fill(n.customersLostUnhappy, values);
      if (other > 0) return fill(n.customersLostOther, values);
      throw new Unworded();
    }
    case "customers_won": {
      const values = {
        customers: customers(whole(fields, "count")),
        segment: label(ctx.segments, field(fields, "segment")),
      };
      const source = fields.get("source") ?? "acquisition";
      if (source === "acquisition") return fill(n.customersWon, values);
      if (source === "push") return fill(n.customersWonPush, values);
      throw new Unworded();
    }
    case "billing": {
      // Every part is read (an absent one is zero); the row shows those not zero.
      const parts: string[] = [];
      for (const part of BILLING_PARTS) {
        const value = fields.get(part) ?? "0";
        if (!DECIMAL.test(value)) throw new Unworded();
        if (!isZeroAmount(value)) {
          parts.push(fill(n.billingParts[part], { amount: amount(value, ctx.currency) }));
        }
      }
      const balance = money("balance");
      if (parts.length === 0) return fill(n.billingNothing, { balance });
      return fill(n.billing, { parts: parts.join(n.billingJoin), balance });
    }
    case "action_started": {
      const kind = field(fields, "kind");
      const values = {
        action: actionWord(kind),
        box: label(ctx.boxes, field(fields, "target")),
        size: fields.get("size") ?? "",
      };
      // A resize names its new size; a restart has none.
      if ((kind === "resize") !== fields.has("size")) throw new Unworded();
      let text = fill(kind === "resize" ? n.actionStartedResize : n.actionStarted, values);
      const upAt = fields.get("up_at");
      if (upAt !== undefined) {
        if (Number.isNaN(Date.parse(upAt))) throw new Unworded();
        text += fill(n.dueUp, { time: shortTime(upAt, ctx.clock) });
      }
      return text;
    }
    case "action_completed":
      return fill(n.actionCompleted, {
        action: actionWord(field(fields, "kind")),
        box: label(ctx.boxes, field(fields, "target")),
      });
    case "objective_met":
      return objective(fields, ctx, true);
    case "objective_failed":
      return objective(fields, ctx, false);
    case "game_ended": {
      const outcome = field(fields, "outcome");
      if (outcome !== "won" && outcome !== "lost") throw new Unworded();
      const reason = outcomeShort(outcome, field(fields, "reason"), {
        list: ctx.objectives,
        scenario: objectiveScenario(ctx),
      });
      if (reason.data !== undefined) throw new Unworded();
      return fill(n.gameEnded, { outcome: n.outcomes[outcome], reason: reason.text });
    }
    case "offer_received": {
      const { title } = offer(fields, ctx);
      return fill(n.offerReceived, { title, deadline: minuteInstant(instant(fields, "deadline")) });
    }
    case "offer_accepted":
      return fill(n.offerAccepted, offer(fields, ctx));
    case "offer_declined":
      return fill(n.offerDeclined, offer(fields, ctx));
    case "offer_lapsed":
      return fill(n.offerLapsed, offer(fields, ctx));
    case "marketing_push_announced":
      return fill(n.pushAnnounced, {
        segment: label(ctx.segments, field(fields, "segment")),
        starts: minuteInstant(instant(fields, "starts")),
      });
    case "marketing_push_started":
      return fill(n.pushStarted, {
        segment: label(ctx.segments, field(fields, "segment")),
        ends: minuteInstant(instant(fields, "ends")),
      });
    case "arrived_on_site":
      return fill(n.arrivedOnSite, { site: label(ctx.sites ?? [], field(fields, "site")) });
    case "parts_delivered":
      return fill(n.partsDelivered, {
        spares: countOf(whole(fields, "count"), "spare"),
        site: label(ctx.sites ?? [], field(fields, "site")),
        model: field(fields, "model_label"),
      });
    case "part_swapped":
    case "part_installed":
      if (fields.has("box") === fields.has("site")) throw new Unworded();
      return fill(notice.kind === "part_swapped" ? n.partSwapped : n.partInstalled, {
        part: partName(fields, ctx),
        by: doer(fields),
        model: field(fields, "model_label"),
      });
    case "line_installed":
      return fill(n.lineInstalled, { part: partName(fields, ctx) });
    case "rebuild_started": {
      const box = label(ctx.boxes, field(fields, "box"));
      if (!fields.has("ends")) return fill(n.rebuildStartedBare, { box });
      return fill(n.rebuildStarted, { box, ends: shortTime(instant(fields, "ends"), ctx.clock) });
    }
    case "rebuild_finished":
      return fill(n.rebuildFinished, { box: label(ctx.boxes, field(fields, "box")) });
    case "rebuild_failed":
      // Any other cause adds nothing.
      return (
        fill(n.rebuildFailed, { box: label(ctx.boxes, field(fields, "box")) }) +
        (n.rebuildFailedCauses[field(fields, "cause")] ?? "")
      );
    case "reinstall_finished":
      return fill(n.reinstallFinished, { box: label(ctx.boxes, field(fields, "box")) });
    case "action_failed": {
      // Whatever the action and whatever the cause: the row never says why it could not reach.
      const box = label(ctx.boxes, field(fields, "target"));
      switch (field(fields, "reason")) {
        case "unreachable":
          return fill(n.actionFailedUnreachable, { box });
        case "no_replacement":
          return fill(n.actionFailedNoReplacement, { box });
        case "array_ok":
          return fill(n.actionFailedArrayOk, { box });
      }
      throw new Unworded();
    }
    case "ticket_opened": {
      const values = { supplier: field(fields, "supplier_label"), part: partName(fields, ctx) };
      if (!fields.has("expected_by")) return fill(n.ticketOpenedBare, values);
      return fill(n.ticketOpened, {
        ...values,
        expected: minuteInstant(instant(fields, "expected_by")),
      });
    }
    case "ticket_updated": {
      const part = partName(fields, ctx);
      if (field(fields, "status") === "known_incident") {
        return fill(n.ticketKnownIncident, { part, site: partSite(fields, ctx) });
      }
      return fill(n.ticketUpdated, { part, status: statusWords(fields) });
    }
    case "ticket_resolved": {
      const values = { part: partName(fields, ctx), supplier: field(fields, "supplier_label") };
      switch (field(fields, "status")) {
        case "resolved":
          return fill(n.ticketResolved, values);
        case "no_fault_found":
          return fill(n.ticketNoFaultFound, values);
        case "known_incident":
          return fill(n.ticketIncidentOver, values);
      }
      return fill(n.ticketClosed, { ...values, status: statusWords(fields) });
    }
    case "support_tickets":
      return fill(n.supportTickets, {
        tickets: countOf(whole(fields, "count"), "ticket"),
        segment: label(ctx.segments, field(fields, "segment")),
        since: shortTime(instant(fields, "since"), ctx.clock),
      });
    case "social_spike":
      return fill(n.socialSpike, { mentions: countOf(whole(fields, "mentions"), "mention") });
    case "refund_requested":
      return fill(n.refundRequested, {
        refunds: countOf(whole(fields, "count"), "refund"),
        segment: label(ctx.segments, field(fields, "segment")),
        amount: money("amount"),
      });
    case "renewal_upcoming": {
      const outlook = field(fields, "outlook");
      const template =
        outlook === "on_track" ? n.renewalOnTrack : outlook === "at_risk" ? n.renewalAtRisk : null;
      if (template === null) throw new Unworded();
      return fill(template, {
        ...account(fields, ctx),
        renewal: gameDate(instant(fields, "renewal")),
      });
    }
    case "account_renewed":
      return fill(n.accountRenewed, {
        ...account(fields, ctx),
        next: gameDate(instant(fields, "next_renewal")),
      });
    case "account_lost": {
      const cause = field(fields, "cause");
      const template =
        cause === "unhappy" ? n.accountLostUnhappy : cause === "other" ? n.accountLostOther : null;
      if (template === null) throw new Unworded();
      return fill(template, account(fields, ctx));
    }
    case "segment_activated":
      return fill(n.segmentActivated, { segment: label(ctx.segments, field(fields, "segment")) });
  }
  throw new Unworded();
}

/** The offer an offer_received notice's "Read the offer" link opens, once worded. */
function offerLink(notice: NoticeLike): string | undefined {
  if (notice.kind !== "offer_received") return undefined;
  return notice.fields?.find((f) => f.name === "offer")?.value;
}

/** The kinds whose row opens a box, by the field naming it. */
const BOX_LINKS: Readonly<Record<string, string>> = {
  rebuild_started: "box",
  rebuild_finished: "box",
  rebuild_failed: "box",
  reinstall_finished: "box",
  action_failed: "target",
};

/**
 * A worded hardware notice's link: its site or box when the state holds
 * it (no link otherwise), or its repair ticket, which stays in the view
 * for the whole game.
 */
function hardwareLink(notice: NoticeLike, ctx: NoticeContext): NoticeLink | undefined {
  const fields = new Map((notice.fields ?? []).map((f) => [f.name, f.value]));
  const site = (id: string | undefined): NoticeLink | undefined => {
    const found = (ctx.sites ?? []).find((s) => s.id === id);
    return found === undefined ? undefined : { kind: "site", id: found.id, label: found.label };
  };
  const box = (id: string | undefined): NoticeLink | undefined => {
    const found = ctx.boxes.find((b) => b.id === id);
    return found === undefined ? undefined : { kind: "box", id: found.id, label: found.label };
  };
  switch (notice.kind) {
    case "arrived_on_site":
    case "parts_delivered":
    case "line_installed":
      return site(fields.get("site"));
    case "part_swapped":
    case "part_installed":
      return fields.has("box") ? box(fields.get("box")) : site(fields.get("site"));
    case "ticket_opened":
    case "ticket_updated":
    case "ticket_resolved":
      return { kind: "ticket", id: fields.get("ticket") ?? "", part: partName(fields, ctx) };
  }
  const boxField = BOX_LINKS[notice.kind];
  return boxField === undefined ? undefined : box(fields.get(boxField));
}

/** action_failed's unreachable words start with the glossary's "unreachable". */
function leadTerm(notice: NoticeLike): NoticeWords["term"] {
  const unreachable = notice.fields?.some((f) => f.name === "reason" && f.value === "unreachable");
  if (notice.kind !== "action_failed" || unreachable !== true) return undefined;
  return { key: "unreachable", words: n.couldNotReach };
}

/** A notice in words: the UI's own wording, or the server's text for what it does not know. */
export function noticeWords(notice: NoticeLike, ctx: NoticeContext): NoticeWords {
  try {
    const text = word(notice, ctx);
    const offer = offerLink(notice);
    const link = hardwareLink(notice, ctx);
    const term = leadTerm(notice);
    return {
      text,
      briefing: notice.kind === "game_started",
      fallback: false,
      ...(offer === undefined ? {} : { offer }),
      ...(link === undefined ? {} : { link }),
      ...(term === undefined ? {} : { term }),
    };
  } catch (err) {
    if (!(err instanceof Unworded)) throw err;
    return { text: notice.text, briefing: false, fallback: true };
  }
}

/** The severity chip's class and words: an outline chip, never the alert's tag. */
export function severityChip(severity: string): { className: string; text: string } {
  switch (severity) {
    case "warning":
      return { className: "chip chip-warn", text: n.severity.warning };
    case "critical":
      return { className: "chip chip-crit", text: n.severity.critical };
    case "info":
      return { className: "chip chip-info", text: n.severity.info };
  }
  return { className: "chip chip-info", text: severity.toUpperCase() };
}
