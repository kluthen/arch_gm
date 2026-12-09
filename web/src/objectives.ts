// Objectives and outcomes in words (screens/briefing, Objective Wording;
// screens/result, Outcome Wording): each objective from its kind and
// parameters, as the scenarios listing and the game's state give them, and
// a game's outcome from its reason code, in the short form home's status
// line shows. The same words wherever an objective is named.
// @spec-link [[module_ui_words]]
// @spec-link [[rule_ui_reads_player_view_only]]
import { amount, count, failedObjective, objectiveInstant } from "./format";
import { fill, messages } from "./messages";

/** Words with, for a kind or a code this version does not know, a part in .data. */
export interface Words {
  readonly text: string;
  readonly data?: string;
  readonly tail?: string;
}

/** An objective as the scenarios listing and the game's state give it. */
export interface ObjectiveSpec {
  readonly index: number;
  readonly kind: string;
  readonly params: object;
}

/** The scenario an objective belongs to: its end, and its currency for amounts. */
export interface ObjectiveScenario {
  readonly end: string;
  readonly currency: string;
}

const o = messages.objectives;

function param<T>(params: object, name: string, type: "string" | "number"): T | undefined {
  const value = (params as Record<string, unknown>)[name];
  return typeof value === type ? (value as T) : undefined;
}

/** An objective in words. */
export function objectiveWords(objective: ObjectiveSpec, scenario: ObjectiveScenario): Words {
  const { kind, params } = objective;
  switch (kind) {
    case "survive":
      return { text: o.survive };
    case "customer_count": {
      const atLeast = param<number>(params, "at_least", "number");
      if (atLeast === undefined) break;
      return {
        text: fill(o.customerCount, {
          customers: count(atLeast, o.customer, o.customers),
          on: objectiveInstant(param<string>(params, "on", "string"), scenario.end),
        }),
      };
    }
    case "keep_cash_above": {
      const floor = param<string>(params, "amount", "string");
      if (floor === undefined) break;
      return { text: fill(o.keepCashAbove, { amount: amount(floor, scenario.currency) }) };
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
