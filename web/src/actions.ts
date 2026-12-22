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
// @spec-link [[rule_unavailable_actions_absent]]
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

/**
 * A size of the resize offer: its figures, and `too_small` when the server
 * marks it as unable to hold the box's disk in use.
 */
export type SizeOption = Size & { readonly too_small?: true };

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
  | { readonly kind: "resize"; readonly entry: ActionEntry; readonly sizes: readonly SizeOption[] }
  | { readonly kind: "unsettable"; readonly entry: ActionEntry };

/**
 * The listing's entries for a box, in the listing's order; null before the
 * listing is read. Only entries targeting a box: an offer's answers are the
 * Offers tab's.
 */
// @spec-link [[rule_ui_offers_exactly_the_listing]]
export function actionsFor(listing: Actions | null, box: string): ActionEntry[] | null {
  if (listing === null) return null;
  return listing.actions.filter((a) => a.target_kind === "box" && a.target === box);
}

/** The control an entry gets, by its kind and parameters. */
// @spec-link [[rule_ui_offers_exactly_the_listing]]
export function controlOf(entry: ActionEntry): ActionControl {
  if (entry.kind === "resize") {
    return { kind: "resize", entry, sizes: (entry.params.size?.values ?? []).filter(isSize) };
  }
  if (entry.kind === "restart" || Object.keys(entry.params).length === 0) {
    return { kind: "send", entry, restart: entry.kind === "restart" };
  }
  return { kind: "unsettable", entry };
}

/**
 * A size as the resize select words it: "vm-2 · 2 vCPU · 4 GB · $30.00/mo";
 * on a box with a disk gauge it adds its disk, "db-2 · 2 vCPU · 4 GB · 80 GB
 * disk · $30.00/mo", and a marked size says it is too small for the data in
 * use, "db-1 · too small for 31 GB in use · …" (`inUse` is the offer's
 * `used_gb`, the server's figure).
 */
// @spec-link [[rule_ui_holds_no_rule]]
export function sizeWords(
  size: SizeOption,
  currency: string,
  disk?: { readonly usedGb: number | null },
): string {
  const figures = {
    size: size.id,
    vcpu: size.vcpu,
    memory: memory(size.ram_mb),
    price: amount(size.price_per_month, currency),
  };
  if (disk === undefined) return fill(messages.box.sizeOption, figures);
  const withDisk = { ...figures, disk: fill(messages.box.gigabytes, { n: size.disk_gb }) };
  if (size.too_small === true && disk.usedGb !== null) {
    return fill(messages.box.sizeOptionTooSmall, {
      ...withDisk,
      used: fill(messages.box.gigabytes, { n: disk.usedGb }),
    });
  }
  return fill(messages.box.sizeOptionDisk, withDisk);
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
  context: RefusalContext = { op: "box-action", box: boxLabel },
): Promise<Sent> {
  return post(game, entry, params, context);
}

/** A parameter's value as set_policy sends it: text, a number, a flag or a list of ids. */
export type PolicyValue = string | number | boolean | readonly string[];

/**
 * Sends set_policy, the listing's entry listed once for any policy, on the
 * policy named by `name`, once, with the settings (or `{delete: true}`).
 * A refusal comes back as its words, those naming a setting by path
 * (screens/backup-policy, Field refusal).
 */
// @spec-link [[rule_ui_shows_refusals_in_words]]
export async function sendPolicy(
  game: string,
  entry: ActionEntry,
  name: string,
  params: Record<string, PolicyValue>,
  context: RefusalContext = {},
): Promise<Sent & { readonly path?: string; readonly tick?: number }> {
  try {
    const accepted = await api.postAction(game, { kind: entry.kind, target: name, params });
    return { accepted: true, tick: accepted.tick };
  } catch (err) {
    const error = requestError(err);
    if (!(error instanceof ApiError)) {
      return { accepted: false, words: { text: messages.home.unreachable } };
    }
    const words = fieldWords(error, { ...context, op: "policy-action", policy: name });
    return error.path === undefined
      ? { accepted: false, words }
      : { accepted: false, words, path: error.path };
  }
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

// @spec-link [[rule_ui_shows_refusals_in_words]]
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
