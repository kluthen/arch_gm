// A box's actions as the listing gives them (flows/act-on-a-box;
// screens/box-details, Components and Content), and the sending of an
// offer's answer (screens/offers): the listing's entries for
// the box, in its order, each turned into the control that sends it, and
// the words of an action in progress; a site's entries and the options
// they give (screens/site: going on site, an order, a free place's
// install), with the server's figures. Nothing here decides that an action
// is available: an entry the listing omits has no control, and one it
// lists has one. Sending an action sends it once; a refusal is turned into
// words, never resent.
// @spec-link [[rule_ui_offers_exactly_the_listing]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
import * as api from "./api/client";
import { ApiError, requestError } from "./api/client";
import type { Actions, State } from "./api/types.gen";
import { amount, memory, shortTime, wait } from "./format";
import { fill, messages } from "./messages";
import { fieldWords, type FieldWords, type RefusalContext } from "./refusals";

/** One entry of the actions listing. */
export type ActionEntry = Actions["actions"][number];

/** A size as the listing's size enum and the state give it. */
export type Size = State["boxes"][number]["size"];

/** An enum's value in the listing: a size, or a doer. */
type Option = NonNullable<ActionEntry["params"][string]["values"]>[number];

/** Whether an enum's value is a size, with its figures. */
function isSize(v: Option): v is Option & Size {
  return (
    v.vcpu !== undefined &&
    v.ram_mb !== undefined &&
    v.disk_gb !== undefined &&
    v.price_per_month !== undefined
  );
}

/** A box's action in progress, as the state carries it. */
export type ActionInProgress = NonNullable<State["boxes"][number]["action"]>;

/**
 * The control an entry gets.
 * - send: one button with the entry's label that sends it with no
 *   parameters (restart, and an unknown kind without parameters).
 * - resize: the size select and "Review resize…" (its sizes may be none).
 * - unsettable: an unknown kind with parameters, shown as its label.
 */
export type ActionControl =
  | { readonly kind: "send"; readonly entry: ActionEntry; readonly restart: boolean }
  | { readonly kind: "resize"; readonly entry: ActionEntry; readonly sizes: readonly Size[] }
  | { readonly kind: "unsettable"; readonly entry: ActionEntry };

/**
 * The listing's entries for a box, in the listing's order; null before the
 * listing is read. Only entries targeting a box: an offer's answers are the
 * Offers tab's.
 */
export function actionsFor(listing: Actions | null, box: string): ActionEntry[] | null {
  if (listing === null) return null;
  return listing.actions.filter((a) => a.target_kind === "box" && a.target === box);
}

/** The control an entry gets, by its kind and parameters. */
export function controlOf(entry: ActionEntry): ActionControl {
  if (entry.kind === "resize") {
    return { kind: "resize", entry, sizes: (entry.params.size?.values ?? []).filter(isSize) };
  }
  if (entry.kind === "restart" || Object.keys(entry.params).length === 0) {
    return { kind: "send", entry, restart: entry.kind === "restart" };
  }
  return { kind: "unsettable", entry };
}

/** A size as the resize select words it: "vm-2 · 2 vCPU · 4 GB · $30.00/mo". */
export function sizeWords(size: Size, currency: string): string {
  return fill(messages.box.sizeOption, {
    size: size.id,
    vcpu: size.vcpu,
    memory: memory(size.ram_mb),
    price: amount(size.price_per_month, currency),
  });
}

/**
 * The action's word: "Restarting", "Resizing to vm-2"; on a site box
 * "Rebuilding", "Reinstalling", "Booting"; or an unknown kind's id.
 */
export function actionWord(action: Pick<ActionInProgress, "kind" | "size">): string {
  const b = messages.box;
  switch (action.kind) {
    case "restart":
      return b.restarting;
    case "rebuild":
      return b.rebuilding;
    case "reinstall":
      return b.reinstalling;
    case "boot":
      return b.booting;
  }
  if (action.kind === "resize" && action.size !== undefined) {
    return fill(b.resizing, { size: action.size.id });
  }
  return action.kind;
}

/**
 * The progress line: "Restarting · up at 10:42:30 UTC", the time as the
 * clock shows it; a reinstall, which ends rather than comes up, in the
 * rail's wait form: "Reinstalling · ends 22:40:00 UTC · 11 h 58 min left".
 */
export function progressWords(action: ActionInProgress, clock: string): string {
  if (action.kind === "reinstall") {
    const w = wait(action.up_at, clock);
    return (
      fill(messages.box.progressEnds, { action: actionWord(action), time: w.at }) + (w.left ?? "")
    );
  }
  return fill(messages.box.progress, {
    action: actionWord(action),
    time: shortTime(action.up_at, clock),
  });
}

// --- A site's entries (screens/site, Components and Content) ------------------------

/** An enum's value in the listing: a part model, a doer, a size. */
export type ListingOption = Option;

/** The listing's entry of a kind for a site; undefined when it does not offer one. */
export function siteEntry(
  listing: Actions | null,
  site: string,
  kind: string,
): ActionEntry | undefined {
  return listing?.actions.find(
    (a) => a.target_kind === "site" && a.target === site && a.kind === kind,
  );
}

/** The listing's install_part entry for a box's free bay; undefined when none. */
export function boxInstallEntry(listing: Actions | null, box: string): ActionEntry | undefined {
  return listing?.actions.find(
    (a) => a.target_kind === "box" && a.target === box && a.kind === "install_part",
  );
}

/**
 * The listing's option of a model in an order_part entry, with the price,
 * lead time and count bound the server gives for it now; undefined when
 * the entry does not offer the model.
 */
export function orderOption(entry: ActionEntry | undefined, model: string): Option | undefined {
  return entry?.params.model?.values?.find((v) => v.id === model);
}

/** What a sent action came to: accepted, or refused with its words. */
export type Sent =
  | { readonly accepted: true }
  | { readonly accepted: false; readonly words: FieldWords | "wrong-address" };

/**
 * Sends one of the listing's entries, once, with its parameters. A
 * refusal comes back as its words (flows/connection, Refusals in Words);
 * an answer that never came, as the unreachable server's.
 */
export async function sendAction(
  game: string,
  entry: ActionEntry,
  boxLabel: string,
  params: Record<string, string | number> = {},
): Promise<Sent> {
  return post(game, entry, params, { op: "box-action", box: boxLabel });
}

/**
 * Sends an offer's answer, one of the listing's accept_offer or
 * decline_offer entries, once and with no parameters
 * (screens/offers, Open Offers: Sending); a refusal comes back in the
 * offer's words.
 */
export async function sendAnswer(game: string, entry: ActionEntry): Promise<Sent> {
  return post(game, entry, {}, { op: "offer-answer" });
}

async function post(
  game: string,
  entry: ActionEntry,
  params: Record<string, string | number>,
  context: RefusalContext,
): Promise<Sent> {
  try {
    await api.postAction(game, { kind: entry.kind, target: entry.target, params });
    return { accepted: true };
  } catch (err) {
    const error = requestError(err);
    if (!(error instanceof ApiError)) {
      return { accepted: false, words: { text: messages.home.unreachable } };
    }
    return { accepted: false, words: fieldWords(error, context) };
  }
}
