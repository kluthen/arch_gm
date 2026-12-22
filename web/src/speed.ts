// The speed as the game screen shows it (flows/control-speed): the target
// the server last reported, the alerts holding the speed at x1, and the
// reason line. Each comes from the server's messages and reads, in the
// order the store applies them: the holding alerts are the rule ids the
// state and the speed messages list, less any whose alert message has
// since ended its hold; the UI never decides on its own that an alert
// holds the speed.
import { reactive, readonly } from "vue";
import type { StreamMessage } from "./api/types.gen";
import { gameInstant, shortTime } from "./format";
import { fill, messages } from "./messages";
import type { GameModel, GameStore } from "./stores/game";

/** The ladder's targets, as the server writes them, slowest first. */
// @spec-link [[rule_speed_ladder]]
export const LADDER = ["1", "10", "100", "1000", "10000"] as const;
export type LadderTarget = (typeof LADDER)[number];

/** Each ladder target as a number of game seconds per real second. */
const LADDER_RATE: Readonly<Record<LadderTarget, number>> = {
  "1": 1,
  "10": 10,
  "100": 100,
  "1000": 1000,
  "10000": 10000,
};

// @spec-link [[rule_speed_ladder]]
export function isLadder(target: string | null): target is LadderTarget {
  return target !== null && (LADDER as readonly string[]).includes(target);
}

/** A ladder target's rate, for the behind display rule; null for run until. */
export function ladderRate(target: string | null): number | null {
  return isLadder(target) ? LADDER_RATE[target] : null;
}

/** The share of the target under which the achieved speed counts as behind. */
export const BEHIND_SHARE = 0.9;
/** How long, in real milliseconds, the achieved speed stays under it before it shows behind. */
export const BEHIND_AFTER_MS = 2000;

/** The reason line, before it is worded. */
export type ReasonLine =
  | { kind: "resumed" }
  | { kind: "running"; until: string | null }
  | { kind: "dropped"; rules: readonly string[] }
  | { kind: "held"; rules: readonly string[] }
  | { kind: "released-ack"; rule: string }
  | { kind: "released-deleted"; rule: string }
  | { kind: "resolved"; rule: string; fired: string | null; resolved: string }
  | { kind: "bound"; until: string | null }
  | { kind: "offer" };

interface Tracked {
  /** The target speed the server last reported: "1" … "10000" or "max"; null while unknown. */
  target: string | null;
  /** The rule ids holding the speed at x1, in the order the server listed them. */
  held: string[];
  /** The reason line, or none. */
  line: ReasonLine | null;
  /** The run-until bound last known in force. */
  until: string | null;
}

const ENDED = new Set(["acknowledged", "resolved", "deleted"]);

/** The end of the game's month for an instant, as an instant ("2027-02-01T00:00:00Z"). */
function monthEndOf(instant: string): string {
  const at = new Date(instant);
  return new Date(Date.UTC(at.getUTCFullYear(), at.getUTCMonth() + 1, 1)).toISOString();
}

/**
 * Whether a bound reads "the end of the month": month-end itself, or an
 * instant at the end of the game's current month.
 */
export function isMonthEnd(until: string | null, now: string | null): boolean {
  if (until === null || until === "month-end") return true;
  if (now === null) return false;
  return Date.parse(until) === Date.parse(monthEndOf(now));
}

/**
 * SpeedTracker follows one game's speed from its store: the target, the
 * holding alerts and the reason line. It listens from its creation, so
 * it is made with the screen, before the store's first connection.
 */
export class SpeedTracker {
  private readonly model = reactive<Tracked>({ target: null, held: [], line: null, until: null });
  readonly state: Readonly<Tracked> = readonly(this.model) as Readonly<Tracked>;
  /** The rules the last alert_released speed message released, until an alert message names how. */
  private released: string[] = [];
  /** When each holding alert fired, as game instants. */
  private fired = new Map<string, string>();
  private readonly stop: () => void;

  constructor(private readonly store: Pick<GameStore, "model" | "listen">) {
    this.stop = store.listen({
      message: (m, time) => this.message(m, time),
      read: (part) => {
        if (part === "state") this.stateRead();
        if (part === "alerts") this.rulesRead();
      },
    });
  }

  /** dispose stops listening. */
  dispose(): void {
    this.stop();
  }

  /** joined: this tab has just joined the game with a lease; it runs at x1. */
  joined(): void {
    this.model.target = "1";
    this.model.line = { kind: "resumed" };
  }

  /** accepted takes the target a speed change's answer reported. */
  accepted(target: string): void {
    this.model.target = target;
  }

  private get game(): GameModel {
    return this.store.model;
  }

  // @spec-link [[rule_held_speeds_shown_held]]
  // @spec-link [[rule_ui_holds_no_rule]]
  private stateRead(): void {
    const state = this.game.state;
    if (state === null) return;
    this.model.until = state.until;
    this.model.held = [...state.held_by];
    if (this.model.held.length > 0) {
      if (this.model.line?.kind !== "dropped") {
        this.model.line = { kind: "held", rules: [...this.model.held] };
      }
    } else if (this.model.line?.kind === "dropped" || this.model.line?.kind === "held") {
      this.model.line = null;
    } else if (state.until !== null && this.model.line === null) {
      // Opened on a game running until a bound: the line a watcher reads too.
      this.model.line = { kind: "running", until: state.until };
    }
  }

  private rulesRead(): void {
    for (const rule of this.game.alerts?.alerts ?? []) {
      if (rule.state === "firing" && !this.fired.has(rule.rule))
        this.fired.set(rule.rule, rule.since);
    }
  }

  private message(m: StreamMessage, time: string): void {
    switch (m.type) {
      case "frame":
        if (m.speed !== undefined) this.model.target = m.speed.target;
        return;
      case "speed":
        return this.speed(m);
      case "alert":
        if (m.state === "firing") {
          this.fired.set(m.rule, time);
          return;
        }
        if (ENDED.has(m.state)) this.holdEnded(m.rule, m.state, time);
        return;
    }
  }

  // @spec-link [[rule_offer_drops_speed_to_x1]]
  private speed(m: StreamMessage & { type: "speed" }): void {
    const before = this.model.target;
    const heldBefore = this.model.held;
    const boundBefore = this.model.until;
    this.model.target = m.target;
    this.model.held = [...m.held_by];
    this.model.until = m.until;
    switch (m.reason) {
      case "join":
        this.model.line = { kind: "resumed" };
        break;
      case "player":
        this.released = [];
        this.model.line = m.target === "max" ? { kind: "running", until: m.until } : null;
        break;
      case "alert": {
        const fired = m.held_by.filter((r) => !heldBefore.includes(r));
        const named = fired.length > 0 ? fired : [...m.held_by];
        if (before !== null && before !== "1") {
          this.model.line = { kind: "dropped", rules: named };
        } else if (this.model.line?.kind !== "dropped") {
          this.model.line = { kind: "held", rules: [...m.held_by] };
        }
        break;
      }
      case "alert_released":
        // Its wording comes from the alert message that ended the hold,
        // whichever of the two arrives first.
        if (this.model.line?.kind === "dropped" || this.model.line?.kind === "held") {
          this.released = heldBefore.filter((r) => !m.held_by.includes(r));
        }
        break;
      case "until_reached":
        this.model.line = { kind: "bound", until: boundBefore };
        break;
      case "offer":
        // An offer's arrival drops the speed once and holds nothing; at
        // x1 it changes no speed and writes no line.
        if (before !== null && before !== "1") this.model.line = { kind: "offer" };
        break;
      default:
        // leave, lease_expired, shutdown, ended, or a reason the UI does not know
        this.model.line = null;
    }
  }

  /** When a rule's alert last fired: as recorded, else from the alert log. */
  private firedAt(rule: string): string | null {
    const recorded = this.fired.get(rule);
    if (recorded !== undefined) return recorded;
    const rows = this.game.alertLog.filter((r) => r.rule === rule && r.state === "firing");
    return rows.at(-1)?.time ?? null;
  }

  // @spec-link [[rule_held_speeds_shown_held]]
  private holdEnded(rule: string, how: string, time: string): void {
    const at = this.model.held.indexOf(rule);
    const releasedNow = at >= 0;
    if (releasedNow) this.model.held.splice(at, 1);
    const wasReleased = this.released.includes(rule);
    if (!releasedNow && !wasReleased) return;
    if (this.model.held.length > 0) {
      // Others still hold it: the Held line naming the ones left, or the drop line.
      if (this.model.line?.kind !== "dropped") {
        this.model.line = { kind: "held", rules: [...this.model.held] };
      }
      return;
    }
    this.released = [];
    switch (how) {
      case "acknowledged":
        this.model.line = { kind: "released-ack", rule };
        break;
      case "deleted":
        this.model.line = { kind: "released-deleted", rule };
        break;
      default:
        this.model.line = { kind: "resolved", rule, fired: this.firedAt(rule), resolved: time };
    }
    this.fired.delete(rule);
  }
}

/** A list of rule ids in words: "a", "a and b", "a, b and 1 more". */
function ruleList(rules: readonly string[]): string {
  const s = messages.speed;
  if (rules.length <= 1) return rules[0] ?? "";
  if (rules.length === 2) return `${rules[0]}${s.and}${rules[1]}`;
  return `${rules[0]}, ${rules[1]}${s.and}${fill(s.more, { n: rules.length - 2 })}`;
}

/**
 * The reason line in words, at the clock's instant now (for "the end of
 * the month" and short times).
 */
export function reasonWords(line: ReasonLine, now: string | null): string {
  const s = messages.speed;
  const short = (instant: string) =>
    now === null ? gameInstant(instant) : shortTime(instant, now);
  switch (line.kind) {
    case "resumed":
      return s.resumed;
    case "running":
      return isMonthEnd(line.until, now)
        ? s.runningMonth
        : fill(s.runningInstant, { instant: gameInstant(line.until ?? "") });
    case "dropped":
      return fill(line.rules.length > 1 ? s.droppedMany : s.dropped, {
        rules: ruleList(line.rules),
      });
    case "held":
      return fill(line.rules.length > 1 ? s.heldMany : s.held, { rules: ruleList(line.rules) });
    case "released-ack":
      return fill(s.releasedAck, { rule: line.rule });
    case "released-deleted":
      return fill(s.releasedDeleted, { rule: line.rule });
    case "resolved":
      return fill(s.resolved, {
        rule: line.rule,
        fired: short(line.fired ?? line.resolved),
        resolved: short(line.resolved),
      });
    case "offer":
      return s.offer;
    case "bound":
      if (line.until === null) return s.boundUnknown;
      return isMonthEnd(line.until, now)
        ? s.boundMonth
        : fill(s.boundInstant, { instant: gameInstant(line.until) });
  }
}
