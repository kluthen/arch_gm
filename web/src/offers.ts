// The offers as the Offers tab and the rail show them (screens/offers;
// flows/offers): the state's offers sorted into open and answered, each
// open offer's answers from the actions listing, and the words of an
// offer's category, status and deadline. Nothing here decides that an
// offer may be answered: an answer the listing omits has no button, one
// it lists has one; the offer's text, requirements and effects are the
// server's words, shown as given.
import type { Actions, State } from "./api/types.gen";
import { gameInstant, minuteInstant, timeLeft } from "./format";
import { fill, messages } from "./messages";
import { listingEntries, openOffers, type ActionEntry, type Offer } from "./stores/game";

export type { Offer };

const o = messages.offers;

/** The answers the listing gives an open offer: each present only when listed. */
export interface Answers {
  readonly accept: ActionEntry | null;
  readonly decline: ActionEntry | null;
}

/** An offer's answers from the listing's offer entries; both null before the listing is read. */
// @spec-link [[rule_ui_offers_exactly_the_listing]]
// @spec-link [[rule_offer_answer_actions]]
// @spec-link [[rule_ui_holds_no_rule]]
export function answersFor(listing: Actions | null, offer: string): Answers {
  const entries = listingEntries(listing, "offer").filter((a) => a.target === offer);
  return {
    accept: entries.find((a) => a.kind === "accept_offer") ?? null,
    decline: entries.find((a) => a.kind === "decline_offer") ?? null,
  };
}

/** The open offers, the soonest deadline first; equal deadlines by title, then by id. */
export function openSorted(state: Pick<State, "offers"> | null): Offer[] {
  return openOffers(state).sort(
    (a, b) =>
      Date.parse(a.deadline) - Date.parse(b.deadline) ||
      compare(a.title, b.title) ||
      compare(a.id, b.id),
  );
}

/**
 * The answered offers (accepted, declined or lapsed), the newest answer
 * first; equal instants in the reverse of the state's order.
 */
export function answeredSorted(state: Pick<State, "offers"> | null): Offer[] {
  const all = state?.offers ?? [];
  return all
    .map((offer, at) => ({ offer, at }))
    .filter(({ offer }) => offer.status !== "open")
    .sort(
      (a, b) =>
        Date.parse(b.offer.answered ?? "") - Date.parse(a.offer.answered ?? "") || b.at - a.at,
    )
    .map(({ offer }) => offer);
}

/** The count of open offers: the Offers tab's badge, none when 0. */
export function openCount(state: Pick<State, "offers"> | null): number {
  return openOffers(state).length;
}

/** The category's tag: "Business", "Tech", or the category as sent. */
export function categoryWords(category: string): string {
  return o.categories[category] ?? category;
}

/** An answered offer's chip: its words and class; null for an open one. */
// @spec-link [[rule_offer_accept_decline_lapse]]
export function statusChip(status: Offer["status"]): { text: string; className: string } | null {
  switch (status) {
    case "accepted":
      return { text: o.status.accepted ?? status, className: "chip chip-ok" };
    case "declined":
      return { text: o.status.declined ?? status, className: "chip chip-neutral" };
    case "lapsed":
      return { text: o.status.lapsed ?? status, className: "chip chip-warn" };
    default:
      return null;
  }
}

/** An answered offer's status line: "Accepted Tue 2027-02-02 · 10:14:05 UTC". */
// @spec-link [[rule_offer_accept_decline_lapse]]
export function statusLine(offer: Offer): string {
  const template = o.statusLine[offer.status];
  if (template === undefined || offer.answered === undefined) return "";
  return fill(template, { instant: gameInstant(offer.answered) });
}

/** The deadline's first line: "Answer by Thu 2027-02-04 09:00 UTC", its seconds dropped. */
export function answerBy(offer: Offer): string {
  return fill(o.answerBy, { deadline: minuteInstant(offer.deadline) });
}

/** The deadline's second line, from the clock the screen shows: "2 d 23 h 14 min left". */
// @spec-link [[rule_ui_holds_no_rule]]
export function offerTimeLeft(offer: Offer, clock: string): string {
  return timeLeft(offer.deadline, clock);
}

function compare(a: string, b: string): number {
  return a < b ? -1 : a > b ? 1 : 0;
}
