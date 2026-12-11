// Objectives and outcomes in words (screens/briefing, Objective Wording;
// screens/result, Outcome Wording): each objective from its kind and
// parameters, as the scenarios listing and the game's state give them, and
// a game's outcome from its reason code, in the short form home's status
// line shows. The same words wherever an objective is named.
// @spec-link [[module_ui_words]]
// @spec-link [[rule_ui_reads_player_view_only]]
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[req_objective_wording]]
// @spec-link [[rule_ui_customer_count_words]]
// @spec-link [[rule_ui_account_renews_words]]
// @spec-link [[rule_customer_count_objective_is_a_floor]]
// @spec-link [[rule_objective_push_prospects_lost_at_most]]
import { amount, count, failedObjective, objectiveInstant, wholeNumber } from "./format";
import { fill, messages } from "./messages";

/** Words with, for a kind or a code this version does not know, a part in .data. */
export interface Words {
  readonly text: string;
  readonly data?: string;
  readonly tail?: string;
}

/**
 * An objective as the scenarios listing and the game's state give it: its
 * kind, its parameters and its mode, the kind's default filled in by the
 * server (an instant, a period, or how a kind taking neither is judged).
 */
export interface ObjectiveSpec {
  readonly index: number;
  readonly kind: string;
  readonly params: object;
  readonly on?: string;
  readonly during?: { readonly from: string; readonly to: string };
  readonly judged?: string;
  /** A push's period, once the push is announced, from the server. */
  readonly over?: { readonly from: string; readonly to: string };
  /** A customer count's customers at the start it counts against, from the server. */
  readonly of?: number;
  /** A customer count's: a floor to keep (true or absent) or growth to reach (false). */
  readonly floor?: boolean;
}

/** A segment an objective may name: its label, its kind and its accounts' labels. */
export interface ObjectiveSegment {
  readonly id: string;
  readonly label: string;
  readonly kind?: string;
  readonly accounts?: readonly { readonly id: string; readonly label: string }[];
}

/**
 * The scenario an objective belongs to: its start and end (a period over
 * both is the whole game), its currency for amounts, and the segments
 * and accounts its objectives may name, from the screen's source.
 */
export interface ObjectiveScenario {
  readonly start: string;
  readonly end: string;
  readonly currency: string;
  readonly segments?: readonly ObjectiveSegment[];
}

/**
 * The segments of the scenarios listing, each with the accounts present at
 * the start (the listing gives them apart, each naming its segment).
 */
export function listingSegments(
  segments: readonly { readonly id: string; readonly label: string; readonly kind: string }[],
  accounts: readonly { readonly segment: string; readonly id: string; readonly label: string }[],
): ObjectiveSegment[] {
  return segments.map((s) => ({
    id: s.id,
    label: s.label,
    kind: s.kind,
    accounts: accounts.filter((a) => a.segment === s.id),
  }));
}

const o = messages.objectives;

/** A count of losses' cause in words; unhappy when the objective names none. */
const CAUSES: Readonly<Record<string, string>> = {
  unhappy: o.causeUnhappy,
  other: o.causeOther,
  any: "",
};

/** Marks where the one part in .data goes in words being filled. */
const DATA = "\u0000";

function param<T>(params: object, name: string, type: "string" | "number"): T | undefined {
  const value = (params as Record<string, unknown>)[name];
  return typeof value === type ? (value as T) : undefined;
}

function same(a: string, b: string): boolean {
  return Date.parse(a) === Date.parse(b);
}

/**
 * When an objective is judged, from its mode as the source gives it: null
 * when it carries neither an instant nor a period (the UI fills in no
 * default). With an instant, "by" in place of "on" for a count of losses.
 */
function when(objective: ObjectiveSpec, scenario: ObjectiveScenario, by = false): string | null {
  if (objective.on !== undefined) {
    return fill(by ? o.by : o.on, { instant: objectiveInstant(objective.on) });
  }
  const period = objective.during;
  if (period !== undefined) {
    if (same(period.from, scenario.start) && same(period.to, scenario.end)) return o.wholeGame;
    return fill(o.during, { from: objectiveInstant(period.from), to: objectiveInstant(period.to) });
  }
  return null;
}

/** A segment named by its label, or by its id in .data when the source does not hold it. */
function segmentOf(
  id: string,
  scenario: ObjectiveScenario,
): { name: string; data?: string; contract: boolean; segment?: ObjectiveSegment } {
  const segment = scenario.segments?.find((s) => s.id === id);
  if (segment === undefined) return { name: DATA, data: id, contract: false };
  return { name: segment.label, contract: segment.kind === "contract", segment };
}

/** Words whose text may hold the .data mark, split around it. */
function split(text: string, data: string | undefined): Words {
  if (data === undefined) return { text };
  const at = text.indexOf(DATA);
  return { text: text.slice(0, at), data, tail: text.slice(at + DATA.length) };
}

/** An objective in words. */
export function objectiveWords(objective: ObjectiveSpec, scenario: ObjectiveScenario): Words {
  const { kind, params } = objective;
  const segmentId = param<string>(params, "segment", "string");
  const named = segmentId === undefined ? undefined : segmentOf(segmentId, scenario);
  const inSegment = named === undefined ? "" : fill(o.inSegment, { segment: named.name });
  const contract = named?.contract ?? false;
  const noun = (n: number) =>
    contract ? count(n, o.account, o.accounts) : count(n, o.customer, o.customers);
  switch (kind) {
    case "survive":
      if (objective.judged !== "whole_game") break;
      return { text: o.survive };
    case "customer_count": {
      const atLeast = param<number>(params, "at_least", "number");
      const at = when(objective, scenario);
      if (atLeast === undefined || at === null) break;
      const parts = { segment: inSegment, when: at };
      let text: string;
      if (objective.floor === false) {
        text = fill(o.customerCountReach, { customers: noun(atLeast), ...parts });
      } else if (objective.of !== undefined) {
        text = fill(o.customerCountOf, {
          n: wholeNumber(atLeast),
          customers: noun(objective.of),
          ...parts,
        });
      } else {
        text = fill(o.customerCount, { customers: noun(atLeast), ...parts });
      }
      return split(text, named?.data);
    }
    case "keep_cash_above": {
      const floor = param<string>(params, "amount", "string");
      const at = when(objective, scenario);
      if (floor === undefined || at === null) break;
      return {
        text: fill(o.keepCashAbove, { amount: amount(floor, scenario.currency), when: at }),
      };
    }
    case "mrr_at_least": {
      const floor = param<string>(params, "amount", "string");
      const at = when(objective, scenario);
      if (floor === undefined || at === null) break;
      return split(
        fill(o.mrrAtLeast, {
          amount: amount(floor, scenario.currency),
          segment: inSegment,
          when: at,
        }),
        named?.data,
      );
    }
    case "customers_lost_at_most": {
      const most = param<number>(params, "count", "number");
      const at = when(objective, scenario, true);
      const cause = param<string>(params, "cause", "string") ?? "unhappy";
      const causeWords = CAUSES[cause];
      if (most === undefined || at === null || causeWords === undefined) break;
      const parts = { segment: inSegment, cause: causeWords, when: at };
      const text =
        most === 0
          ? fill(o.lostNone, { noun: contract ? o.account : o.customer, ...parts })
          : fill(o.lostAtMost, { customers: noun(most), ...parts });
      return split(text, named?.data);
    }
    case "account_renews": {
      const accountId = param<string>(params, "account", "string");
      if (objective.judged !== "renewal" || accountId === undefined || named === undefined) break;
      const account = named.segment?.accounts?.find((a) => a.id === accountId);
      if (account === undefined && named.data !== undefined) break;
      return split(
        fill(o.accountRenews, { account: account?.label ?? DATA, segment: named.name }),
        named.data ?? (account === undefined ? accountId : undefined),
      );
    }
    case "push_prospects_lost_at_most": {
      const push = param<string>(params, "push", "string");
      const atMost = param<number>(params, "at_most", "number");
      if (objective.judged !== "push" || push === undefined || atMost === undefined) break;
      const over = objective.over;
      const at =
        over === undefined
          ? o.overLaunch
          : fill(o.during, { from: objectiveInstant(over.from), to: objectiveInstant(over.to) });
      const text =
        atMost === 0
          ? fill(o.pushLostNone, { push: DATA, when: at })
          : fill(o.pushLost, { n: wholeNumber(atMost), push: DATA, when: at });
      return split(text, push);
    }
  }
  return { text: o.unknown, data: kind };
}

const r = messages.outcomes;

/**
 * An ended game's outcome in words, short form. The objectives are the
 * game's own, once read: without them, a failed objective is named by its
 * number alone.
 */
export function outcomeShort(
  outcome: "won" | "lost",
  reason: string,
  objectives?: { readonly list: readonly ObjectiveSpec[]; readonly scenario: ObjectiveScenario },
): Words {
  if (reason === "end") {
    return { text: outcome === "won" ? r.wonAtEnd : r.lostAtEnd };
  }
  if (reason === "bankrupt") {
    return { text: r.bankrupt };
  }
  const failed = failedObjective(reason);
  if (failed !== null) {
    const objective = objectives?.list.find((x) => x.index === failed.index);
    if (objective === undefined || objectives === undefined) {
      return { text: fill(r.objectiveFailedBare, { n: failed.number }) };
    }
    const words = objectiveWords(objective, objectives.scenario);
    if (words.data !== undefined) {
      const [before, after] = r.objectiveFailed.split("{objective}");
      return {
        text: fill(before ?? "", { n: failed.number }) + words.text,
        data: words.data,
        tail: after ?? "",
      };
    }
    return { text: fill(r.objectiveFailed, { n: failed.number, objective: words.text }) };
  }
  return { text: `${outcome === "won" ? r.won : r.lost} `, data: reason };
}
