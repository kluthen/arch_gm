// A game's end (screens/result; flows/game-end): its outcome in words, in
// the long form the result screen shows (Outcome Wording), and the result
// a live end hands from the game screen to the result screen, so that the
// result replaces the game screen with no read.
// @spec-link [[rule_ui_shows_result_at_end]]
// @spec-link [[module_ui_words]]
import type { GameResult } from "./api/client";
import type { EndMessage, State } from "./api/types.gen";
import { failedObjective, minuteInstant } from "./format";
import { fill, messages } from "./messages";
import {
  objectiveWords,
  type ObjectiveScenario,
  type ObjectiveSpec,
  type Words,
} from "./objectives";

const r = messages.result;

/**
 * A result as the result screen shows it: read from the server, or as the
 * end message brought it (the stream's schema gives an objective's status
 * as a string).
 */
export type ShownResult = GameResult | EndMessage["result"];

/** An objective's status at the end, as the result gives it. */
export type ObjectiveStatus = GameResult["objectives"][number]["status"];

const STATUSES: readonly string[] = ["pending", "met", "failed", "unresolved"];

/** Whether a status is one this version knows. */
export function isObjectiveStatus(status: string): status is ObjectiveStatus {
  return STATUSES.includes(status);
}

/** The objectives the reason may name, with their scenario: the game's own, once read. */
export interface OutcomeObjectives {
  readonly list: readonly ObjectiveSpec[];
  readonly scenario: ObjectiveScenario;
}

/** The first sentence: why the game ended, from its reason code. */
function reasonWords(result: ShownResult, objectives: OutcomeObjectives | undefined): Words {
  const { outcome, reason } = result;
  const instant = minuteInstant(result.end);
  if (reason === "end") {
    return { text: outcome === "won" ? r.wonAtEnd : r.lostAtEnd };
  }
  if (reason === "bankrupt") {
    return { text: fill(r.bankrupt, { instant }) };
  }
  const failed = failedObjective(reason);
  if (failed !== null) {
    const objective = objectives?.list.find((x) => x.index === failed.index);
    if (objective === undefined || objectives === undefined) {
      return { text: fill(r.objectiveFailedBare, { n: failed.number, instant }) };
    }
    const words = objectiveWords(objective, objectives.scenario);
    if (words.data !== undefined) {
      const [before, after] = r.objectiveFailed.split("{objective}");
      return {
        text: fill(before ?? "", { n: failed.number, instant }) + words.text,
        data: words.data,
        tail: after ?? "",
      };
    }
    return {
      text: fill(r.objectiveFailed, { n: failed.number, instant, objective: words.text }),
    };
  }
  return {
    text: `${outcome === "won" ? messages.outcomes.won : messages.outcomes.lost} `,
    data: reason,
  };
}

/**
 * An ended game's outcome in words, long form: the reason's sentence and,
 * when the result lists more than one failure of the final tick, a second
 * sentence naming each further failure by its number ("On the same tick:
 * objective 1 failed."). Each part is shown in turn, with no separator.
 */
export function outcomeLong(result: ShownResult, objectives?: OutcomeObjectives): Words[] {
  const words: Words[] = [reasonWords(result, objectives)];
  const further = result.failures.filter((code) => code !== result.reason);
  if (result.failures.length > 1 && further.length > 0) {
    words.push({ text: " " + r.sameTick });
    further.forEach((code, i) => {
      const failed = failedObjective(code);
      const join = i === further.length - 1 ? r.sameTickEnd : r.sameTickJoin;
      if (failed !== null) {
        words.push({ text: fill(r.sameTickObjective, { n: failed.number }) + join });
      } else {
        // A failure this version does not know: its code, in .data.
        words.push({ text: "", data: code, tail: join });
      }
    });
  }
  return words;
}

/**
 * What the result screen reads of the game's state: its scenario, objectives,
 * segments and, with a hardware block, its sites.
 */
export type ResultGame = Pick<
  State,
  "start" | "end" | "scenario" | "objectives" | "segments" | "sites"
>;

/** What a live end hands to the result screen: the result and the game's state. */
export interface HandedResult {
  readonly result: ShownResult;
  readonly state: ResultGame;
}

const handed = new Map<string, HandedResult>();

/** handResult keeps the result an end message brought, until the result screen opens. */
export function handResult(id: string, value: HandedResult): void {
  handed.set(id, value);
}

/** takeResult gives the result handed for the game, if any, and forgets it. */
export function takeResult(id: string): HandedResult | undefined {
  const value = handed.get(id);
  handed.delete(id);
  return value;
}
