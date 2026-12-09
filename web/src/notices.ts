// Each notice in words (screens/game, Notice Wording; v0.2 MS §7.3, spec
// D133): the UI words a notice itself from its kind and its fields, in the
// screen's Formats (amounts with the scenario's currency, boxes and
// segments by their labels, instants as the clock shows them, objectives
// as the briefing words them, the end's reason in words). The server's
// `text` is shown only for a kind, or a field set, the wording does not
// know (spec D177): v0.2 renames nothing v0.1 ships.
// @spec-link [[rule_alerts_and_notices_never_look_alike]]
// @spec-link [[rule_ui_reads_player_view_only]]
// @spec-link [[module_ui_words]]
import { amount, count, shortTime, wholeField } from "./format";
import { fill, messages } from "./messages";
import { objectiveWords, outcomeShort, type ObjectiveSpec } from "./objectives";

/** A notice as the journal or the stream gives it. */
export interface NoticeLike {
  readonly kind: string;
  readonly text: string;
  readonly fields?: readonly { readonly name: string; readonly value: string }[];
}

/** What the wording reads of the game: the player view's names, currency, clock and objectives. */
export interface NoticeContext {
  readonly boxes: readonly { readonly id: string; readonly label: string }[];
  readonly segments: readonly { readonly id: string; readonly label: string }[];
  readonly currency: string;
  /** The clock's instant: an "up at" on another day says its day. */
  readonly clock: string;
  readonly end: string;
  readonly objectives: readonly ObjectiveSpec[];
}

export interface NoticeWords {
  readonly text: string;
  /** The game-started row's "Read the briefing" link follows the words. */
  readonly briefing: boolean;
  /** The words are the server's text: the kind or its fields are not known here. */
  readonly fallback: boolean;
}

const n = messages.notices;

/** Each v0.1 kind's fields, in order: the required ones, then the optional ones. */
const KINDS: Readonly<Record<string, { fields: readonly string[]; optional?: readonly string[] }>> =
  {
    game_started: { fields: ["briefing"] },
    customers_lost: { fields: ["segment", "unhappy", "other"] },
    customers_won: { fields: ["segment", "count"] },
    billing: { fields: ["revenue", "charges", "expenses", "balance"] },
    action_started: { fields: ["kind", "target"], optional: ["size", "up_at"] },
    action_completed: { fields: ["kind", "target"] },
    objective_met: { fields: ["index", "kind"] },
    objective_failed: { fields: ["index", "kind"] },
    game_ended: { fields: ["outcome", "reason"] },
  };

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

function label(
  list: readonly { readonly id: string; readonly label: string }[],
  id: string,
): string {
  const found = list.find((x) => x.id === id);
  if (found === undefined) throw new Unworded();
  return found.label;
}

function actionWord(kind: string): string {
  if (kind === "restart" || kind === "resize") return n.actions[kind];
  throw new Unworded();
}

const customers = (k: number) => count(k, n.customer, n.customers);

function objective(fields: Map<string, string>, ctx: NoticeContext, met: boolean): string {
  const index = whole(fields, "index");
  const number = index + 1;
  const spec = ctx.objectives.find((o) => o.index === index);
  const words =
    spec === undefined ? null : objectiveWords(spec, { end: ctx.end, currency: ctx.currency });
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
    case "customers_won":
      return fill(n.customersWon, {
        customers: customers(whole(fields, "count")),
        segment: label(ctx.segments, field(fields, "segment")),
      });
    case "billing":
      return fill(n.billing, {
        revenue: money("revenue"),
        charges: money("charges"),
        expenses: money("expenses"),
        balance: money("balance"),
      });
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
        scenario: { end: ctx.end, currency: ctx.currency },
      });
      if (reason.data !== undefined) throw new Unworded();
      return fill(n.gameEnded, { outcome: n.outcomes[outcome], reason: reason.text });
    }
  }
  throw new Unworded();
}

/** A notice in words: the UI's own wording, or the server's text for what it does not know. */
export function noticeWords(notice: NoticeLike, ctx: NoticeContext): NoticeWords {
  try {
    return {
      text: word(notice, ctx),
      briefing: notice.kind === "game_started",
      fallback: false,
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
