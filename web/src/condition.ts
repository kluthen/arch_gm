// An alert rule's condition, composed and worded (screens/alert-rules,
// Composing the Condition): the player's choices turned into v0.1's
// condition syntax (v0.1 §14.3) and into words, the rule id proposed from
// them, and an observable's value written in its unit. It decides nothing
// about the condition: the server judges it, and refuses what it cannot
// read. It parses no condition either: a listed rule is worded from the
// parts the rules endpoint gives (observable, op, value).
// @spec-link [[req_ui_alert_rules]]
// @spec-link [[rule_alert_condition_forms]]
// @spec-link [[specification_alert_conditions]]
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_alert_conditions_on_signals]]
// @spec-link [[rule_hardware_health_sensor]]
// @spec-link [[specification_ui_v04_store_slices]]
import { columnsOf } from "./components/map/layout";
import { amount, percent, typedThreshold, wholeNumber } from "./format";
import { fill, messages } from "./messages";

const w = messages.condition;

/** An operator of the condition syntax. */
export type Op = ">" | ">=" | "<" | "<=" | "=nodata";

/** The operators, in the Condition field's order. */
export const OPS: readonly Op[] = [">", ">=", "<", "<=", "=nodata"];

/**
 * An observable's kind, which gives its unit, words and default operator.
 * "unheld": a segment's observable (customers, tickets, MRR) whose segment
 * the game's state does not hold yet (not yet active): never offered, and
 * a rule on it is not worded.
 */
export type ObservableKind =
  "box-metric" | "customers" | "signal" | "hardware" | "money" | "other" | "unheld";

/** What a hardware observable reports: a part's status, a box's array or a site's power. */
export type HardwareFigure = "status" | "array" | "power";

/**
 * The game's names the words are built from: boxes in the map's order,
 * segments in hello order; in a game with hardware, the asset inventory's
 * parts, each with the label of the box it sits in or of its site, and the
 * sites.
 */
export interface GameNames {
  readonly boxes: readonly { readonly id: string; readonly label: string }[];
  readonly segments: readonly { readonly id: string; readonly label: string }[];
  readonly parts?: readonly {
    readonly id: string;
    readonly label: string;
    readonly place: string;
  }[];
  readonly sites?: readonly { readonly id: string; readonly label: string }[];
  readonly currency: string;
}

/** What gameNames reads from the player view. */
export interface NamedGame {
  readonly boxes: readonly { readonly id: string; readonly label: string }[];
  readonly segments: readonly { readonly id: string; readonly label: string }[];
  readonly lines: readonly { readonly from: string; readonly to: string }[];
  readonly scenario: { readonly currency: string };
  readonly sites?: readonly { readonly id: string; readonly label: string }[];
  readonly inventory?: readonly {
    readonly site: string;
    readonly parts: readonly {
      readonly id: string;
      readonly label: string;
      readonly box: string | null;
    }[];
  }[];
}

/**
 * The game's names: its boxes in the map's order (its box columns, each
 * top to bottom), its segments, and its sites and the inventory's parts,
 * a part placed by its box's label, or its site's when it sits in none.
 */
export function gameNames(game: NamedGame | null): GameNames {
  if (game === null) return { boxes: [], segments: [], currency: "USD" };
  const order = columnsOf(game)
    .filter((col) => col.kind === "box")
    .flatMap((col) => col.ids);
  const boxes = order.flatMap((id) => game.boxes.filter((b) => b.id === id));
  const sites = (game.sites ?? []).map((s) => ({ id: s.id, label: s.label }));
  const labelOf = (list: readonly { id: string; label: string }[], id: string) =>
    list.find((x) => x.id === id)?.label ?? id;
  const parts = (game.inventory ?? []).flatMap((i) =>
    i.parts.map((p) => ({
      id: p.id,
      label: p.label,
      place: p.box === null ? labelOf(sites, i.site) : labelOf(game.boxes, p.box),
    })),
  );
  return {
    boxes: boxes.map((b) => ({ id: b.id, label: b.label })),
    segments: game.segments.map((s) => ({ id: s.id, label: s.label })),
    parts,
    sites,
    currency: game.scenario.currency,
  };
}

/** An observable read against the game: its kind and what it names. */
export interface Observable {
  readonly name: string;
  readonly kind: ObservableKind;
  /** The box, for a box metric. */
  readonly box?: { readonly id: string; readonly label: string };
  readonly metric?: "cpu" | "mem";
  /** The segment, for a segment's customers, tickets or MRR. */
  readonly segment?: { readonly id: string; readonly label: string };
  /** What a signal counts: a segment's tickets, or social mentions. */
  readonly signal?: "tickets" | "mentions";
  /** What a hardware observable reports, and its option text, from the state's labels. */
  readonly hardware?: HardwareFigure;
  readonly subject?: string;
}

/** The figures a segment has as observables, `<segment>.<figure>`. */
const SEGMENT_FIGURES: readonly string[] = ["customers", "tickets", "mrr"];

const MONEY = ["mrr", "cash", "unbilled"] as const;
type Money = (typeof MONEY)[number];

/** observable reads a name of the hello's list against the game's boxes and segments. */
export function observable(name: string, names: GameNames): Observable {
  if (name === "customers") return { name, kind: "customers" };
  if (name === "social") return { name, kind: "signal", signal: "mentions" };
  if ((MONEY as readonly string[]).includes(name)) return { name, kind: "money" };
  const dot = name.lastIndexOf(".");
  if (dot > 0) {
    const head = name.slice(0, dot);
    const tail = name.slice(dot + 1);
    if (tail === "cpu" || tail === "mem") {
      const box = names.boxes.find((b) => b.id === head);
      if (box !== undefined) return { name, kind: "box-metric", box, metric: tail };
    }
    const hardware = hardwareObservable(name, head, tail, names);
    if (hardware !== null) return hardware;
    if (SEGMENT_FIGURES.includes(tail)) {
      const segment = names.segments.find((s) => s.id === head);
      if (segment !== undefined) {
        if (tail === "customers") return { name, kind: "customers", segment };
        if (tail === "tickets") return { name, kind: "signal", segment, signal: "tickets" };
        return { name, kind: "money", segment };
      }
      if (!names.boxes.some((b) => b.id === head)) return { name, kind: "unheld" };
    }
  }
  return { name, kind: "other" };
}

/**
 * A hardware observable: `<part>.status` for a part of the inventory,
 * `<box>.array` for a box of the architecture, `<site>.power` for a site
 * of the state; null for any other name.
 */
function hardwareObservable(
  name: string,
  head: string,
  tail: string,
  names: GameNames,
): Observable | null {
  if (tail === "status") {
    const part = names.parts?.find((p) => p.id === head);
    if (part === undefined) return null;
    const subject = fill(w.option.status, { part: part.label, place: part.place });
    return { name, kind: "hardware", hardware: "status", subject };
  }
  if (tail === "array") {
    const box = names.boxes.find((b) => b.id === head);
    if (box === undefined) return null;
    return {
      name,
      kind: "hardware",
      hardware: "array",
      subject: fill(w.option.array, { box: box.label }),
    };
  }
  if (tail === "power") {
    const site = names.sites?.find((s) => s.id === head);
    if (site === undefined) return null;
    return {
      name,
      kind: "hardware",
      hardware: "power",
      subject: fill(w.option.power, { site: site.label }),
    };
  }
  return null;
}

/** The operators the Condition field offers: "has no data" for a box metric or hardware only. */
export function opsFor(o: Observable): readonly Op[] {
  return o.kind === "box-metric" || o.kind === "hardware"
    ? OPS
    : OPS.filter((op) => op !== "=nodata");
}

/**
 * The Condition a newly chosen observable takes: "is above" for a box
 * metric, unbilled hosting, a signal and any other; "is below" for
 * customers, MRR (a segment's included) and cash; "is at or above" for
 * hardware.
 */
export function defaultOp(o: Observable): Op {
  if (o.kind === "hardware") return ">=";
  if (o.kind === "customers") return "<";
  if (o.kind === "money") return o.name === "unbilled" ? ">" : "<";
  return ">";
}

/**
 * The Condition after another observable is chosen: the player's, unless
 * it was "has no data" and the new observable is neither a box metric nor
 * hardware, or none was chosen yet; then the new observable's default.
 */
export function opAfterChoice(o: Observable, current: Op | ""): Op {
  if (current === "" || !opsFor(o).includes(current)) return defaultOp(o);
  return current;
}

/** The raw condition: {observable}{operator}{value}, the value trimmed and nothing else changed. */
export function compose(observableName: string, op: Op, value: string): string {
  return op === "=nodata" ? `${observableName}=nodata` : `${observableName}${op}${value.trim()}`;
}

const ID_WORDS: Readonly<Record<Op, string>> = {
  ">": "above",
  ">=": "at-or-above",
  "<": "below",
  "<=": "at-or-below",
  "=nodata": "nodata",
};

/** The longest proposed rule id. */
const ID_MAX = 40;

/**
 * The proposed rule id: the observable with "." as "-", the operator's
 * word, the value with a trailing .00 or .0 dropped and any other "." as
 * "-", joined by "-", lower case, cut to 40 characters, with no trailing
 * "-". Parts not chosen yet are left out.
 */
export function proposedRuleId(observableName: string, op: Op | "", value: string): string {
  const parts: string[] = [];
  if (observableName !== "") parts.push(observableName.replaceAll(".", "-"));
  if (op !== "") parts.push(ID_WORDS[op]);
  const v = value.trim();
  if (op !== "=nodata" && v !== "") parts.push(v.replace(/\.0{1,2}$/, "").replaceAll(".", "-"));
  return parts.join("-").toLowerCase().slice(0, ID_MAX).replace(/-+$/, "");
}

/** The words of a money observable, as they read mid-sentence. */
const moneyWords = (name: Money) => w.money[name];

/** An amount as typed, written as the game screen writes money; as typed when it is not one. */
function moneyValue(value: string, currency: string): string {
  try {
    return amount(value, currency);
  } catch {
    return value;
  }
}

/**
 * The condition in words, as a sentence's middle reads it ("App server
 * CPU is above 80%", "there are fewer than 9 customers", "cash is below
 * $100.00"); null when the parts do not word (an operator this version
 * does not know, "has no data" on an observable that cannot have it).
 */
export function conditionWords(
  o: Observable,
  op: string,
  value: string | null,
  currency: string,
): string | null {
  if (!(OPS as readonly string[]).includes(op)) return null;
  const known = op as Op;
  if (known === "=nodata") {
    if (o.kind === "hardware" && o.subject !== undefined) {
      return fill(w.noData, { subject: o.subject });
    }
    if (o.kind !== "box-metric" || o.box === undefined || o.metric === undefined) return null;
    return fill(w.noData, { subject: fill(w.metric[o.metric], { box: o.box.label }) });
  }
  const v = (value ?? "").trim();
  switch (o.kind) {
    case "hardware": {
      if (o.subject === undefined || o.hardware === undefined) return null;
      const taken = takenIn(o.hardware, known, v);
      return fill(w.compare[known], {
        subject: o.subject,
        value: fill(w.hardwareValue, { value: v, words: taken }),
      });
    }
    case "box-metric": {
      if (o.box === undefined || o.metric === undefined) return null;
      const subject = fill(w.metric[o.metric], { box: o.box.label });
      return fill(w.compare[known], { subject, value: fill(w.percentValue, { value: v }) });
    }
    case "customers": {
      const words = fill(w.customers[known], { value: v });
      return o.segment === undefined
        ? words
        : fill(w.inSegment, { words, segment: o.segment.label });
    }
    case "signal":
      if (o.signal === "mentions") return fill(w.social[known], { value: v });
      return fill(w.tickets[known], { value: v, segment: o.segment?.label ?? o.name });
    case "money":
      return fill(w.compare[known], {
        subject:
          o.segment === undefined
            ? moneyWords(o.name as Money)
            : fill(w.segmentMoney, { segment: o.segment.label }),
        value: moneyValue(v, currency),
      });
    case "other":
      return fill(w.compare[known], { subject: o.name, value: v });
    case "unheld":
      return null;
  }
}

/** The hardware sensor's values in words, by value, for each figure. */
function hardwareWords(figure: HardwareFigure): readonly string[] {
  return w.hardwareWords[figure];
}

const COMPARE: Readonly<Record<Exclude<Op, "=nodata">, (a: number, b: number) => boolean>> = {
  ">": (a, b) => a > b,
  ">=": (a, b) => a >= b,
  "<": (a, b) => a < b,
  "<=": (a, b) => a <= b,
};

/**
 * The words of the listed values a comparison takes in, joined by ", "
 * and a last " or "; "no value" when it takes in none. Which value is
 * worse is never judged.
 */
function takenIn(figure: HardwareFigure, op: Exclude<Op, "=nodata">, value: string): string {
  const threshold = typedThreshold(value);
  const words =
    threshold === null ? [] : hardwareWords(figure).filter((_, v) => COMPARE[op](v, threshold));
  if (words.length === 0) return w.noValue;
  if (words.length === 1) return words[0] ?? "";
  return fill(w.orList, { list: words.slice(0, -1).join(", "), last: words.at(-1) ?? "" });
}

/** The Value field's hint for a hardware observable: its values in words; null for any other. */
export function valueHint(o: Observable): string | null {
  if (o.kind !== "hardware" || o.hardware === undefined) return null;
  const list = hardwareWords(o.hardware)
    .map((word, v) => `${String(v)} ${word}`)
    .join(", ");
  return fill(w.hardwareHint, { list });
}

/** Words at a sentence's start: the first letter raised ("There are…", "Cash is…"). */
export function capitalised(words: string): string {
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/** A rule as the rules endpoint lists it: its condition and the condition's parts. */
export interface ListedRule {
  readonly condition: string;
  readonly observable: string;
  readonly op: string;
  readonly value: string | null;
}

/**
 * A listed rule's condition in words, starting with a capital ("There are
 * fewer than 9 customers"), from its parts; null when they do not word,
 * and the rule shows its raw condition only.
 */
export function ruleWords(rule: ListedRule, names: GameNames): string | null {
  const words = conditionWords(
    observable(rule.observable, names),
    rule.op,
    rule.value,
    names.currency,
  );
  return words === null ? null : capitalised(words);
}

/** A listed rule's observed value, written in its observable's unit. */
export function observedWords(
  rule: { readonly observable: string; readonly observed: number | string | null },
  names: GameNames,
): string {
  return valueWords(unitOf(observable(rule.observable, names)), rule.observed, names.currency);
}

/** The unit an observable's value is written in: a hardware one's values have words. */
export type Unit = "percent" | "count" | "money" | "number" | HardwareFigure;

/** An observable's unit, from its kind. */
export function unitOf(o: Observable): Unit {
  switch (o.kind) {
    case "hardware":
      return o.hardware ?? "number";
    case "box-metric":
      return "percent";
    case "customers":
    case "signal":
      return "count";
    case "money":
      return "money";
    case "other":
    case "unheld":
      return "number";
  }
}

/** A value in its unit: "92%", "7", "$84.20", "⊘ no data"; never a zero for no data. */
export function valueWords(unit: Unit, value: number | string | null, currency: string): string {
  if (value === null) return messages.data.noData;
  if (typeof value === "string") return unit === "money" ? moneyValue(value, currency) : value;
  switch (unit) {
    case "percent":
      return percent(value);
    case "count":
      return wholeNumber(value);
    case "money":
      return moneyValue(String(value), currency);
    case "number":
      return String(value);
    case "status":
    case "array":
    case "power": {
      // A value with no word (outside the list, or not whole) is written alone.
      const word = Number.isInteger(value) ? hardwareWords(unit)[value] : undefined;
      return word === undefined
        ? String(value)
        : fill(w.hardwareValueWord, { value: String(value), word });
    }
  }
}

/** A Watch option: the observable's name and its words. */
export interface WatchOption {
  readonly value: string;
  readonly text: string;
}

/** A Watch group: its label and its options. */
export interface WatchGroup {
  readonly label: string;
  readonly options: readonly WatchOption[];
}

/**
 * The Watch field's options, from the hello's observables: one group per
 * box in the map's order (CPU, then memory), then Customers (all segments
 * first, then each segment in hello order), Signals (each segment's
 * tickets in hello order, then social mentions), Money (MRR, each
 * segment's MRR in hello order, cash, unbilled hosting), and Other, last,
 * by raw name. A segment's observable whose segment the state does not
 * hold yet is offered nowhere.
 */
export function watchGroups(observables: readonly string[], names: GameNames): WatchGroup[] {
  const read = observables.map((n) => observable(n, names));
  const groups: WatchGroup[] = [];
  for (const box of names.boxes) {
    const options: WatchOption[] = [];
    for (const metric of ["cpu", "mem"] as const) {
      const o = read.find((x) => x.box?.id === box.id && x.metric === metric);
      if (o !== undefined) {
        options.push({ value: o.name, text: fill(w.option[metric], { box: box.label }) });
      }
    }
    if (options.length > 0) groups.push({ label: box.label, options });
  }
  const hardware = read
    .filter((o) => o.kind === "hardware")
    .map((o) => ({ value: o.name, text: o.subject ?? o.name }));
  if (hardware.length > 0) groups.push({ label: w.group.hardware, options: hardware });
  const customers = read.filter((o) => o.kind === "customers");
  const all = customers.filter((o) => o.segment === undefined);
  const segments = customers.filter((o) => o.segment !== undefined);
  const customerOptions = [
    ...all.map((o) => ({ value: o.name, text: w.option.customers })),
    ...segments.map((o) => ({
      value: o.name,
      text: fill(w.option.segment, { segment: o.segment?.label ?? o.name }),
    })),
  ];
  if (customerOptions.length > 0)
    groups.push({ label: w.group.customers, options: customerOptions });
  const signals = read.filter((o) => o.kind === "signal");
  const signalOptions = [
    ...signals
      .filter((o) => o.signal === "tickets")
      .map((o) => ({
        value: o.name,
        text: fill(w.option.tickets, { segment: o.segment?.label ?? o.name }),
      })),
    ...signals
      .filter((o) => o.signal === "mentions")
      .map((o) => ({ value: o.name, text: w.option.social })),
  ];
  if (signalOptions.length > 0) groups.push({ label: w.group.signals, options: signalOptions });
  const option = (m: Money) => ({ value: m, text: w.option[m] });
  const segmentMoney = read
    .filter((o) => o.kind === "money" && o.segment !== undefined)
    .map((o) => ({
      value: o.name,
      text: fill(w.option.segmentMrr, { segment: o.segment?.label ?? o.name }),
    }));
  const money = [
    ...(observables.includes("mrr") ? [option("mrr")] : []),
    ...segmentMoney,
    ...(["cash", "unbilled"] as const).filter((m) => observables.includes(m)).map(option),
  ];
  if (money.length > 0) groups.push({ label: w.group.money, options: money });
  const other = read
    .filter((o) => o.kind === "other")
    .map((o) => ({ value: o.name, text: o.name }));
  if (other.length > 0) groups.push({ label: w.group.other, options: other });
  return groups;
}
