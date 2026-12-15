// The durability words and readings (screens/box-details, Backups;
// screens/backup-policy): the selectors the backups part and the policy
// editor read, the editor's words for a policy's settings, the draft the
// editor sends and the live estimate's request. Every figure is the
// server's, as the state and the estimate sent it: a policy's settings,
// its runs, its copies, a tier's targets, an estimate's lines. Nothing
// here computes a game figure; a copy's usability is never held, only
// the outcome of its last test, and a missing value reads as not known.
// The estimate is read from the read-only request, the latest draft's
// answer winning.
// @spec-link [[specification_ui_v05_durability_slices]]
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[rule_policy_estimate]]
// @spec-link [[rule_estimate_reveals_nothing_hidden]]
// @spec-link [[rule_ui_holds_no_rule]]
import { computed, onBeforeUnmount, ref, watch, type Ref } from "vue";
import * as api from "./api/client";
import { ApiError, Unreachable, requestError } from "./api/client";
import type { Actions, FrameMessage, PolicyEstimate, State } from "./api/types.gen";
import { amount, fieldNumber, isZeroAmount, shortTime } from "./format";
import { fill, messages } from "./messages";
import { fieldWords, type FieldWords, type RefusalContext } from "./refusals";
import { tokenMs } from "./tokens";

export type View = Pick<State, "boxes"> &
  Partial<Pick<State, "durability" | "inventory" | "sites">>;

export type Durability = NonNullable<State["durability"]>;
export type Policy = Durability["policies"][number];

type Report = Policy["reports"][number];
export type Copy = Durability["copies"][number];
export type Restore = Durability["restores"][number];

export type Estimate = PolicyEstimate;
type TargetLines = Estimate["targets"][number];
type StateBox = State["boxes"][number];
export type Tier = NonNullable<NonNullable<StateBox["data"]>[number]["targets"]>;
export type PolicyEntry = Actions["actions"][number];

const m = messages.backups;
const p = messages.policy;

export { siteOfBox as siteOfBoxId };

/** The site a box stands on, from the inventory; undefined for a cloud box. */
function siteOfBox(view: View, box: string): string | undefined {
  return view.inventory?.find(
    (i) => i.arrays.some((a) => a.box === box) || i.parts.some((x) => x.box === box),
  )?.site;
}

// --- The slice -----------------------------------------------------------------

/** The state's durability block as sent; null in a game without one. */
export function durability(state: Pick<State, "durability"> | null): Durability | null {
  return state?.durability ?? null;
}

/**
 * A frame's durability block (each run's progress, each continuous
 * policy's window) laid over the state's policies as sent: only what a
 * frame says moves; a run that began or ended since the last read of the
 * state shows when the state is read again.
 */
export function applyDurability(
  held: Durability | undefined,
  frame: NonNullable<FrameMessage["durability"]> | undefined,
): boolean {
  if (held === undefined || frame === undefined) return false;
  const moved = setsDiffer(held, frame);
  for (const policy of held.policies) {
    const run = frame.runs.find((r) => r.policy === policy.id);
    if (policy.running !== undefined && run !== undefined) {
      policy.running.progress = run.progress;
      policy.running.target = run.target;
    }
    if (policy.settings.kind === "continuous") {
      const w = frame.windows.find((x) => x.policy === policy.id);
      if (w === undefined) delete policy.window;
      else policy.window = { from: w.from, to: w.to };
    }
  }
  // A restore's phase, progress, pause, test and expected end are the
  // frame's: the server works the end out again on each read.
  for (const r of held.restores) {
    const f = frame.restores.find((x) => x.box === r.box && x.what === r.what);
    if (f === undefined) continue;
    r.phase = f.phase as Restore["phase"];
    r.progress = f.progress;
    r.paused = f.paused;
    r.test = f.test;
    if (f.expected_end === undefined) delete r.expected_end;
    else r.expected_end = f.expected_end;
  }
  return moved;
}

/**
 * Whether the runs or the restores a frame lists are not those the store
 * holds (ux D518): a run or a restore began or ended since the last read,
 * so the state and the listing are read again.
 */
function setsDiffer(held: Durability, frame: NonNullable<FrameMessage["durability"]>): boolean {
  const runs = (list: readonly string[]) => [...list].sort().join("\n");
  if (
    runs(held.policies.filter((x) => x.running !== undefined).map((x) => x.id)) !==
    runs(frame.runs.map((r) => r.policy))
  ) {
    return true;
  }
  return (
    runs(held.restores.map((r) => `${r.box} ${r.what}`)) !==
    runs(frame.restores.map((r) => `${r.box} ${r.what}`))
  );
}

/**
 * Whether a removable disk's courier arrives between two clocks: the
 * disk's place and the restore offer's copy on it change on arrival, with
 * no notice (ux D518).
 */
export function courierArrived(held: Durability | undefined, before: string, now: string): boolean {
  const from = Date.parse(before);
  const to = Date.parse(now);
  return (
    held?.disks.some((d) => {
      if (d.arrives === undefined) return false;
      const at = Date.parse(d.arrives);
      return at > from && at <= to;
    }) ?? false
  );
}

/** The policies, in the order the state lists them. */
export function policies(state: Pick<State, "durability"> | null): readonly Policy[] {
  return state?.durability?.policies ?? [];
}

export function policyOf(state: Pick<State, "durability"> | null, id: string): Policy | undefined {
  return policies(state).find((x) => x.id === id);
}

/** The copies the state lists, in the order they were made. */
export function copies(state: Pick<State, "durability"> | null): readonly Copy[] {
  return state?.durability?.copies ?? [];
}

/** The listing's set_policy entry, listed once for any policy; undefined when not offered. */
export function setPolicyEntry(listing: Actions | null): PolicyEntry | undefined {
  return listing?.actions.find((a) => a.kind === "set_policy");
}

/** The box a destination id names: "removable.app" is app's disks; any other id is the box. */
function destinationBox(target: string): string {
  return target.startsWith("removable.") ? target.slice("removable.".length) : target;
}

/**
 * The box a policy's source is: the box holding the data, the image's
 * box, or the box a policy's copies are held on (its first destination).
 */
export function sourceBox(view: View, what: string): string | null {
  if (what.startsWith("data.")) {
    return view.boxes.find((b) => b.data?.some((d) => d.name === what))?.id ?? null;
  }
  if (what.startsWith("image.")) return what.slice("image.".length);
  if (what.startsWith("copies.")) {
    const first = view.durability?.policies.find((x) => `copies.${x.id}` === what)?.settings
      .where[0];
    return first === undefined ? null : destinationBox(first);
  }
  return null;
}

/** The policies whose source is this box, in the state's order. */
export function policiesOfBox(view: View, box: string): Policy[] {
  return policies(view).filter((x) => sourceBox(view, x.settings.what) === box);
}

/** The ids of deleted policies whose copies the state still lists and whose source is this box. */
export function deletedPoliciesOfBox(view: View, box: string): string[] {
  const live = new Set(policies(view).map((x) => x.id));
  const ids: string[] = [];
  for (const c of copies(view)) {
    if (live.has(c.policy) || ids.includes(c.policy)) continue;
    if (sourceBox(view, c.what) === box) ids.push(c.policy);
  }
  return ids;
}

/** One data of a box that has a tier, with its targets as sent. */
export interface TierLine {
  readonly id: string;
  readonly label: string;
  readonly targets: Tier;
}

/** The tier lines of a box: its data that have targets, in the player view's order. */
export function tierLines(box: StateBox | undefined): TierLine[] {
  const out: TierLine[] = [];
  for (const d of box?.data ?? []) {
    if (
      d.targets !== undefined &&
      (d.targets.rpo_seconds !== undefined || d.targets.rto_seconds !== undefined)
    ) {
      out.push({ id: d.id, label: d.label, targets: d.targets });
    }
  }
  return out;
}

/** The tier of the data a policy protects, when it protects a data that has one. */
export function tierOfWhat(view: Pick<State, "boxes">, what: string): Tier | undefined {
  if (!what.startsWith("data.")) return undefined;
  for (const b of view.boxes) {
    const d = b.data?.find((x) => x.name === what);
    if (d !== undefined) return d.targets;
  }
  return undefined;
}

// --- Words ---------------------------------------------------------------------

/** A box's label in the view; its id when the view does not hold it. */
export function boxLabel(view: Pick<State, "boxes">, id: string): string {
  return view.boxes.find((b) => b.id === id)?.label ?? id;
}

/** A destination worded by its box: "Backups", "the removable disks of Office server". */
export function destinationWords(view: Pick<State, "boxes">, target: string): string {
  return target.startsWith("removable.")
    ? fill(m.removableOf, { box: boxLabel(view, destinationBox(target)) })
    : boxLabel(view, target);
}

/** A site's label in the view; its id when the view does not hold it. */
export function siteLabel(view: Pick<State, "sites">, id: string): string {
  return view.sites?.find((s) => s.id === id)?.label ?? id;
}

const UNIT_SECONDS: Readonly<Record<string, number>> = { d: 86_400, h: 3600, m: 60, s: 1 };

/** A setting's duration ("14d", "6h", "1h30m") in whole seconds; null when it is not one. */
function settingSeconds(text: string): number | null {
  if (!/^(\d+[dhms])+$/.test(text)) return null;
  let total = 0;
  for (const [, n, unit] of text.matchAll(/(\d+)([dhms])/g)) {
    total += (fieldNumber(n ?? "") ?? 0) * (UNIT_SECONDS[unit ?? ""] ?? 0);
  }
  return total;
}

/** A setting's duration in the editor's words: "7 days", "1 day", "6 h", "90 min". */
export function settingWords(text: string): string {
  const seconds = settingSeconds(text);
  if (seconds === null) return text;
  if (seconds % 86_400 === 0)
    return fill(seconds === 86_400 ? m.oneDay : m.nDays, { n: seconds / 86_400 });
  if (seconds % 3600 === 0) return fill(m.nHours, { n: seconds / 3600 });
  if (seconds % 60 === 0) return fill(m.nMinutes, { n: seconds / 60 });
  return text;
}

/** A schedule's words: "every day", "every hour", "every 6 h", "every 7 days". */
export function everyWords(text: string): string {
  const seconds = settingSeconds(text);
  if (seconds === 86_400) return m.everyDay;
  if (seconds === 3600) return m.everyHour;
  return fill(m.everyN, { n: settingWords(text) });
}

/** A server duration in seconds, in the Duration form: "6 h 40 min", "3 d 2 h", "under 1 min". */
export function duration(seconds: number): string {
  const total = Math.floor(seconds);
  const d = Math.floor(total / 86_400);
  const h = Math.floor((total % 86_400) / 3600);
  const min = Math.floor((total % 3600) / 60);
  if (d > 0) return h > 0 ? fill(m.durDaysHours, { d, h }) : fill(m.durDays, { d });
  if (h > 0) return min > 0 ? fill(m.durHoursMin, { h, m: min }) : fill(m.durHours, { h });
  if (min > 0) return fill(m.durMin, { m: min });
  return m.durUnder;
}

/** An amount of data in GB as the server sent it, with thousands separators: "1.2 GB", "1,450 GB". */
export function dataSize(gb: number): string {
  return fill(messages.box.gigabytes, {
    n: gb.toLocaleString("en-US", { maximumFractionDigits: 3 }),
  });
}

/** The summary sentence of a policy, in the editor's words (screens/box-details, Policy Rows). */
export function summary(view: View, policy: Policy): string {
  const s = policy.settings;
  const parts: string[] = [m.kinds[s.kind]];
  if (s.method === "dump") parts.push(m.logicalSuffix);
  if (s.kind === "continuous") parts.push(m.shipped);
  else if (s.every !== undefined) {
    parts.push(", ", everyWords(s.every), s.at === undefined ? "" : fill(m.at, { time: s.at }));
  }
  if (s.kind === "incremental" && s.full_every !== undefined) {
    parts.push(fill(m.fullEvery, { n: settingWords(s.full_every) }));
  }
  const source = sourceBox(view, s.what);
  parts.push(
    m.arrow,
    s.where
      .map((w) =>
        w === source ? fill(m.itself, { box: boxLabel(view, w) }) : destinationWords(view, w),
      )
      .join(m.then),
  );
  parts.push(fill(m.kept, { n: settingWords(s.retention) }));
  if (s.object_lock !== undefined) parts.push(fill(m.locked, { n: settingWords(s.object_lock) }));
  if (s.carry_to !== undefined) parts.push(fill(m.carried, { site: siteLabel(view, s.carry_to) }));
  if (s.test_every !== undefined) {
    parts.push(
      fill(m.tested, {
        n: settingWords(s.test_every),
        box: s.test_into === undefined ? "" : boxLabel(view, s.test_into),
      }),
    );
  }
  return parts.join("");
}

/** A failed run's reason in words, as the notices word it; an unknown reason as sent. */
function reasonWords(view: Pick<State, "boxes">, report: Report, source: string | null): string {
  const target = report.target === undefined ? "" : destinationWords(view, report.target);
  switch (report.reason) {
    case "target_full":
      return fill(m.reasonFull, { destination: target });
    case "unreachable":
      return fill(m.reasonUnreachable, { destination: target });
    case "line_down":
      return fill(m.reasonLine, { destination: target });
    case "source_down":
      return fill(m.reasonSource, { box: source === null ? "" : boxLabel(view, source) });
    default:
      return report.reason ?? "";
  }
}

/** The last run's line: its words, whether it failed and whether it carries the failure glyph. */
export interface RunLine {
  readonly text: string;
  readonly result: Report["outcome"] | "none";
  readonly glyph: boolean;
}

export function lastRun(view: View, policy: Policy, clock: string): RunLine | null {
  if (policy.settings.kind === "continuous") return null;
  const r = policy.reports.at(-1);
  if (r === undefined) return { text: m.noRun, result: "none", glyph: false };
  const time = shortTime(r.start, clock);
  switch (r.outcome) {
    case "succeeded":
      return {
        text: fill(m.runSucceeded, { time, size: dataSize(r.gb) }),
        result: r.outcome,
        glyph: false,
      };
    case "failed":
      return {
        text: fill(m.runFailed, {
          time,
          reason: reasonWords(view, r, sourceBox(view, policy.settings.what)),
        }),
        result: r.outcome,
        glyph: true,
      };
    case "skipped":
      return { text: fill(m.runSkipped, { time }), result: r.outcome, glyph: false };
    case "stopped":
      return { text: fill(m.runStopped, { time }), result: r.outcome, glyph: false };
  }
}

/** A run's "Reported" cell: the tool's result as it reported it, never more. */
export function reportedWords(view: View, policy: Policy, r: Report): string {
  const words = m.reported[r.outcome] ?? r.outcome;
  if (r.outcome !== "failed") return words;
  return fill(words, { reason: reasonWords(view, r, sourceBox(view, policy.settings.what)) });
}

// --- The choices of the editor ---------------------------------------------------

/** One choice of a select: its value and its words. */
export interface Choice {
  readonly value: string;
  readonly words: string;
}

/** The whats the editor offers, grouped as the editor's select shows them. */
export interface WhatChoices {
  readonly data: Choice[];
  readonly images: Choice[];
  readonly copies: Choice[];
}

/** set_policy's offer in the listing: what it would accept in the game's state now. */
type PolicyOffer = NonNullable<PolicyEntry["policy"]>;
type OfferedPolicyWhat = PolicyOffer["whats"][number];

/** The listing's offer of set_policy, none without the entry. */
function offerOf(entry: PolicyEntry | undefined): PolicyOffer | undefined {
  return entry?.policy;
}

/** The offer's line for one `what`; none when the offer does not give it. */
function offeredWhat(entry: PolicyEntry | undefined, what: string): OfferedPolicyWhat | undefined {
  return offerOf(entry)?.whats.find((w) => w.what === what);
}

/** Every `what` the offer gives, in its order, grouped: data, a box's image, the copies another policy made. */
export function whatChoices(view: View, entry: PolicyEntry | undefined): WhatChoices {
  const out: WhatChoices = { data: [], images: [], copies: [] };
  for (const w of offerOf(entry)?.whats ?? []) {
    if (w.what.startsWith("image.")) {
      out.images.push({
        value: w.what,
        words: fill(p.whatImage, { box: boxLabel(view, w.what.slice(6)) }),
      });
    } else if (w.what.startsWith("copies.")) {
      const id = w.what.slice("copies.".length);
      const first = policyOf(view, id)?.settings.where[0];
      out.copies.push({
        value: w.what,
        words: fill(p.whatCopies, {
          policy: id,
          box: first === undefined ? "" : destinationWords(view, first),
        }),
      });
    } else {
      let words = w.what;
      for (const b of view.boxes) {
        const d = b.data?.find((x) => x.name === w.what);
        if (d !== undefined)
          words = fill(p.whatData, { label: d.label, name: d.name, box: b.label });
      }
      out.data.push({ value: w.what, words });
    }
  }
  return out;
}

/** The destinations the offer gives a `what`, in its order, worded by the kind of box. */
export function destinationChoices(
  view: View,
  entry: PolicyEntry | undefined,
  what: string,
): Choice[] {
  const source = sourceBox(view, what);
  return (offeredWhat(entry, what)?.where ?? []).map((w) => {
    if (w.startsWith("removable.")) {
      return { value: w, words: fill(p.destRemovable, { box: boxLabel(view, w.slice(10)) }) };
    }
    const kind = view.boxes.find((b) => b.id === w)?.kind;
    if (w === source) return { value: w, words: fill(p.destThisBox, { box: boxLabel(view, w) }) };
    if (kind === "object_storage") {
      return { value: w, words: fill(p.destStorage, { box: boxLabel(view, w) }) };
    }
    if (kind === "database") {
      return { value: w, words: fill(p.destDatabase, { box: boxLabel(view, w) }) };
    }
    return { value: w, words: boxLabel(view, w) };
  });
}

/** The fact word beside a destination row, from the boxes' sites: compared, nothing computed. */
export function destinationFact(
  view: View,
  source: string | null,
  target: string,
  carried: boolean,
): string {
  if (target.startsWith("removable.")) return carried ? p.factOffline : p.factOnline;
  if (target === source) return p.factLost;
  const from = source === null ? undefined : siteOfBox(view, source);
  const to = siteOfBox(view, target);
  if (from === undefined && to === undefined) return p.factSameCloud;
  if (from !== undefined && from === to) return p.factSameSite;
  return p.factOffSite;
}

/** The boxes a test may restore into, as the offer gives them for a `what`. */
export function testBoxes(
  view: Pick<State, "boxes">,
  entry: PolicyEntry | undefined,
  what: string,
): Choice[] {
  return (offeredWhat(entry, what)?.test_into ?? []).map((b) => ({
    value: b,
    words: boxLabel(view, b),
  }));
}

/** The sites a removable target may be carried to, as the offer gives them. */
export function carrySites(view: Pick<State, "sites">, entry: PolicyEntry | undefined): Choice[] {
  return (offerOf(entry)?.sites ?? []).map((s) => ({ value: s, words: siteLabel(view, s) }));
}

/** Whether a destination is object storage (a lock applies to it). */
export function isObjectStorage(view: Pick<State, "boxes">, target: string): boolean {
  return view.boxes.find((b) => b.id === target)?.kind === "object_storage";
}

/** The kinds a policy of this `what` takes, as the offer gives them. */
export function kindsFor(entry: PolicyEntry | undefined, what: string): string[] {
  return offeredWhat(entry, what)?.kinds ?? [];
}

/** The methods the offer gives a `what`. */
export function methodsFor(entry: PolicyEntry | undefined, what: string): string[] {
  return offeredWhat(entry, what)?.methods ?? [];
}

/** Whether a method is a choice: the offer gives the `what` more than one. */
export function methodApplies(entry: PolicyEntry | undefined, what: string): boolean {
  return methodsFor(entry, what).length > 1;
}

/** The throttle's default and placeholder: the `what`'s source disk's rate; none without one. */
export function sourceRate(entry: PolicyEntry | undefined, what: string): string {
  const rate = offeredWhat(entry, what)?.source_mb_s;
  return rate === null || rate === undefined ? "" : String(rate);
}

/** Whether the game holds as many policies as it can, and the cap. */
export function policyLimit(entry: PolicyEntry | undefined): { reached: boolean; max: number } {
  const o = offerOf(entry);
  return { reached: o?.limit_reached === true, max: o?.max_policies ?? 0 };
}

/** The mark a policy carries while a revealed broken backup is on its data or image. */
export const isBroken = (policy: Policy): boolean => policy.broken === true;

/** A continuous policy's shipping state as the state sends it: stopped, or shipping. */
export const isStopped = (policy: Policy): boolean => policy.shipping === "stopped";

/** A parameter of set_policy's listing entry: its bounds, unit and presets are the registry's. */
export type PolicyParam = PolicyEntry["params"][string];

/**
 * A number field's bounds from its parameter: whole days for a duration
 * ("1d", "365d"), the number itself otherwise; none for an end the
 * registry leaves out.
 */
export function boundsOf(param: PolicyParam | undefined): { min?: number; max?: number } {
  const read = (text: string | undefined): number | undefined => {
    if (text === undefined) return undefined;
    const seconds = settingSeconds(text);
    if (seconds !== null) return seconds / 86_400;
    return fieldNumber(text) ?? undefined;
  };
  const out: { min?: number; max?: number } = {};
  const min = read(param?.min);
  const max = read(param?.max);
  if (min !== undefined) out.min = min;
  if (max !== undefined) out.max = max;
  return out;
}

/** The values a select offers for a parameter: its presets, from the listing. */
export function presetsOf(entry: PolicyEntry | undefined, name: string): string[] {
  return entry?.params[name]?.presets ?? [];
}

// --- The draft -------------------------------------------------------------------

/** The editor's settings as the player has them now. */
export interface Draft {
  name: string;
  what: string;
  kind: "full" | "incremental" | "continuous";
  fullEvery: string;
  method: "image" | "dump";
  every: string;
  at: string;
  where: string[];
  retention: string;
  lock: boolean;
  lockDays: string;
  throttle: string;
  test: boolean;
  testEvery: string;
  testInto: string;
  carryTo: string;
}

/** The ids of the days a number field of days holds. */
const days = (text: string | number): string => `${String(text).trim()}d`;

/** A select's presets with a value the policy holds kept in it, at its place in the order. */
export function withValue(values: readonly string[], held: string): string[] {
  if (values.includes(held) || held === "") return [...values];
  const at = settingSeconds(held);
  const out = [...values];
  const i = at === null ? -1 : out.findIndex((v) => (settingSeconds(v) ?? 0) > at);
  out.splice(i < 0 ? out.length : i, 0, held);
  return out;
}

// The design's own figures (ux D529), not the offer's: the UI holds and sends
// them, the server assumes none. A prefill takes the first preset above it,
// else the last; a number the nearer bound.

/** A duration prefill among a select's presets. */
function prefillPreset(presets: readonly string[], value: string): string {
  if (presets.length === 0 || presets.includes(value)) return value;
  const at = settingSeconds(value) ?? 0;
  return presets.find((v) => (settingSeconds(v) ?? 0) > at) ?? presets[presets.length - 1] ?? value;
}

/** A days or rate prefill within its field's bounds. */
function prefillNumber(value: number, bounds: { min?: number; max?: number }): string {
  const low = bounds.min === undefined ? value : Math.max(value, bounds.min);
  return String(bounds.max === undefined ? low : Math.min(low, bounds.max));
}

function daysOf(text: string | undefined, fallback: string): string {
  const seconds = text === undefined ? null : settingSeconds(text);
  return seconds !== null && seconds % 86_400 === 0 ? String(seconds / 86_400) : fallback;
}

/** The draft of a policy being edited; a setting it lacks takes the design's prefill. */
export function draftOf(policy: Policy, entry: PolicyEntry | undefined): Draft {
  const s = policy.settings;
  const fresh = prefills(entry);
  return {
    name: policy.id,
    what: s.what,
    kind: s.kind,
    fullEvery: s.full_every ?? fresh.fullEvery,
    method: s.method,
    every: s.every ?? fresh.every,
    at: s.at ?? fresh.at,
    where: [...s.where],
    retention: daysOf(s.retention, fresh.retention),
    lock: s.object_lock !== undefined,
    lockDays: daysOf(s.object_lock, daysOf(s.retention, fresh.lockDays)),
    throttle: s.throttle_mb_s === undefined ? "" : String(s.throttle_mb_s),
    test: s.test_every !== undefined,
    testEvery: s.test_every ?? fresh.testEvery,
    testInto: s.test_into ?? "",
    carryTo: s.carry_to ?? "",
  };
}

/** The design's prefills (ux D529), placed within the offer's presets and bounds. */
function prefills(entry: PolicyEntry | undefined) {
  const retention = prefillNumber(14, boundsOf(entry?.params.retention));
  return {
    fullEvery: prefillPreset(presetsOf(entry, "full_every"), "7d"),
    every: prefillPreset(presetsOf(entry, "every"), "1d"),
    at: "02:00",
    retention,
    lockDays: prefillNumber(fieldNumber(retention) ?? 14, boundsOf(entry?.params.object_lock)),
    testEvery: prefillPreset(presetsOf(entry, "test_every"), "7d"),
  };
}

/** The draft of a new policy, from the box it is opened from: its first data, or its image. */
export function newDraft(view: View, box: string, entry: PolicyEntry | undefined): Draft {
  const offered = offerOf(entry)?.whats.map((w) => w.what) ?? [];
  const b = view.boxes.find((x) => x.id === box);
  const wanted = b?.data?.[0]?.name ?? `image.${box}`;
  const what = offered.includes(wanted) ? wanted : (offered[0] ?? wanted);
  const kinds = kindsFor(entry, what);
  const wantKind = what.startsWith("data.") ? "incremental" : "full";
  const kind = (kinds.includes(wantKind) ? wantKind : (kinds[0] ?? wantKind)) as Draft["kind"];
  // The first object storage box is the usual home of copies; else any other destination.
  const source = sourceBox(view, what);
  const choices = destinationChoices(view, entry, what);
  const storage = choices.find((c) => isObjectStorage(view, c.value) && c.value !== source);
  const destination = storage ?? choices.find((c) => c.value !== source) ?? choices[0];
  const fresh = prefills(entry);
  return {
    name: "",
    what,
    kind,
    fullEvery: fresh.fullEvery,
    method: "image",
    every: fresh.every,
    at: fresh.at,
    where: destination === undefined ? [] : [destination.value],
    retention: fresh.retention,
    lock: false,
    lockDays: fresh.lockDays,
    throttle: "",
    test: false,
    testEvery: fresh.testEvery,
    testInto: "",
    carryTo: "",
  };
}

/** The name a new policy is offered: its data's id and its kind, "orders-incremental". */
export function suggestedName(what: string, kind: string): string {
  const id = what.includes(".") ? what.slice(what.indexOf(".") + 1) : what;
  return what.startsWith("image.") ? `${id}-image` : `${id}-${kind}`;
}

/** What a draft sends, for the settings that apply to it, as set_policy's parameters. */
export type PolicyParams = Record<string, string | number | boolean | string[]>;

export interface Applies {
  readonly method: boolean;
  readonly lockOn: boolean;
  readonly test: boolean;
  readonly carry: boolean;
}

export function params(draft: Draft, applies: Applies, create: boolean): PolicyParams {
  const continuous = draft.kind === "continuous";
  const out: PolicyParams = { what: draft.what, kind: draft.kind };
  if (draft.kind === "incremental") out.full_every = draft.fullEvery;
  if (applies.method) out.method = draft.method;
  if (!continuous) {
    out.every = draft.every;
    out.at = draft.at;
  }
  out.where = continuous ? draft.where.slice(0, 1) : draft.where;
  out.retention = days(draft.retention);
  if (applies.lockOn && draft.lock) out.object_lock = days(draft.lockDays);
  const throttle = fieldNumber(draft.throttle);
  if (throttle !== null) out.throttle_mb_s = throttle;
  if (applies.test && draft.test && draft.testInto !== "") {
    out.test_every = draft.testEvery;
    out.test_into = draft.testInto;
  }
  if (applies.carry && draft.carryTo !== "") out.carry_to = draft.carryTo;
  if (create) out.create = true;
  return out;
}

// --- The estimate ------------------------------------------------------------------

/** What the estimate shows now. */
export type EstimateState =
  | { readonly kind: "none" } // no request: a field is invalid or refused
  | { readonly kind: "loading"; readonly lines: Estimate | null }
  | { readonly kind: "ready"; readonly lines: Estimate; readonly seq: number }
  | { readonly kind: "error" }
  | { readonly kind: "refused"; readonly path: string | undefined; readonly words: FieldWords };

export interface Request {
  readonly target?: string;
  readonly params: PolicyParams;
}

/**
 * The live estimate of a draft: after the settings have rested for
 * --estimate-delay the draft is sent to the read-only estimate request, the
 * first at once; a newer draft supersedes an answer still awaited, so only
 * the latest draft's answer is shown. A null request sends nothing. While
 * `hold` is true (reconnecting) nothing is sent, the lines kept, and the
 * request goes when it clears.
 */
export function useEstimate(game: string, request: Ref<Request | null>, hold: Ref<boolean>) {
  const state = ref<EstimateState>({ kind: "loading", lines: null });
  const last = ref<Estimate | null>(null);
  let latest = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let first = true;
  let seq = 0;

  async function ask(req: Request, mine: number): Promise<void> {
    try {
      const answer = await api.estimatePolicy(game, req);
      if (mine !== latest) return;
      last.value = answer;
      state.value = { kind: "ready", lines: answer, seq: ++seq };
    } catch (err) {
      if (mine !== latest) return;
      const error = requestError(err);
      if (error instanceof ApiError && error.code === "invalid_params") {
        const words = fieldWords(error, {});
        state.value = {
          kind: "refused",
          path: error.path,
          words: words === "wrong-address" ? { text: error.message } : words,
        };
      } else if (error instanceof Unreachable) {
        state.value = { kind: "loading", lines: last.value };
      } else {
        state.value = { kind: "error" };
      }
    }
  }

  function send(): void {
    const req = request.value;
    if (req === null) {
      latest++;
      state.value = { kind: "none" };
      return;
    }
    const mine = ++latest;
    state.value = { kind: "loading", lines: last.value };
    if (hold.value) return;
    void ask(req, mine);
  }

  watch(
    [request, hold],
    () => {
      clearTimeout(timer);
      if (request.value === null || first) {
        first = false;
        send();
        return;
      }
      state.value = { kind: "loading", lines: last.value };
      timer = setTimeout(send, tokenMs("--estimate-delay") || 600);
    },
    { immediate: true, deep: true },
  );

  /** Try again: sends the current draft now. */
  function retry(): void {
    clearTimeout(timer);
    send();
  }

  onBeforeUnmount(() => {
    clearTimeout(timer);
    latest++;
  });

  return { state: computed(() => state.value), retry };
}

// --- The lines of an estimate ------------------------------------------------------

/** One line of the estimate: its label, its figure and, for a target, whether it exceeds its free space. */
export interface EstimateLine {
  readonly key: string;
  readonly label: string;
  readonly term?: string;
  readonly figure: string;
  readonly over?: boolean;
}

/** An estimate's lines, in the editor's order, each the server's figure in words. */
export function estimateLines(
  view: View,
  estimate: Estimate,
  continuous: boolean,
  currency: string,
): EstimateLine[] {
  const many = estimate.targets.length > 1;
  const at = estimate.targets;
  return [
    ...at.map((t) => spaceLine(view, t)),
    ...at.map((t) => storageLine(view, t, many, currency)),
    ...at.map((t) => egressLine(view, t, many, currency)),
    diskLine(estimate),
    ...at.filter((t) => t.line_mb_s !== null).map((t) => lineLine(view, t)),
    restoreLine(estimate),
    {
      key: "rpo",
      label: p.lineRpo,
      term: "RPO",
      figure: continuous
        ? fill(p.about, { time: duration(estimate.worst_rpo_seconds) })
        : duration(estimate.worst_rpo_seconds),
    },
  ];
}

/** A figure that may never end, in words: a duration, or "never finishes". */
const orNever = (seconds: number | null, words: (time: string) => string): string =>
  seconds === null ? p.cannotEnd : words(duration(seconds));

function spaceLine(view: View, t: TargetLines): EstimateLine {
  return {
    key: `space-${t.target}`,
    label: fill(p.lineSpace, { box: destinationWords(view, t.target) }),
    figure:
      t.free_gb === null
        ? fill(p.spaceNoLimit, { size: dataSize(t.gb) })
        : fill(p.spaceOf, { size: dataSize(t.gb), free: dataSize(t.free_gb) }),
    over: t.free_gb !== null && t.gb > t.free_gb,
  };
}

function storageLine(view: View, t: TargetLines, many: boolean, currency: string): EstimateLine {
  const owned = siteOfBox(view, destinationBox(t.target)) !== undefined;
  return {
    key: `storage-${t.target}`,
    label: many ? fill(p.lineStorageOn, { box: destinationWords(view, t.target) }) : p.lineStorage,
    figure: owned ? p.noneOwned : fill(p.perMonth, { amount: amount(t.storage_monthly, currency) }),
  };
}

function egressLine(view: View, t: TargetLines, many: boolean, currency: string): EstimateLine {
  return {
    key: `egress-${t.target}`,
    label: many ? fill(p.lineEgressTo, { box: destinationWords(view, t.target) }) : p.lineEgress,
    term: "egress",
    figure:
      t.egress_gb > 0 ? fill(p.perRun, { amount: amount(t.egress_per_run, currency) }) : p.none,
  };
}

function diskLine(estimate: Estimate): EstimateLine {
  return {
    key: "disk",
    label: p.lineDisk,
    figure: fill(p.diskOf, {
      asked: estimate.asked_mb_s,
      source: estimate.source_mb_s,
      run: orNever(estimate.disk_seconds, (time) => fill(p.runTakes, { time })),
    }),
  };
}

function lineLine(view: View, t: TargetLines): EstimateLine {
  return {
    key: `line-${t.target}`,
    label: fill(p.lineTo, { box: destinationWords(view, t.target) }),
    figure: fill(p.lineOf, {
      rate: t.line_mb_s ?? "",
      time: orNever(t.line_seconds, (time) => fill(p.about, { time })),
    }),
  };
}

function restoreLine(estimate: Estimate): EstimateLine {
  return {
    key: "restore",
    label: p.lineRestore,
    figure: orNever(estimate.restore_seconds, (time) => fill(p.restoreFrom, { time })),
  };
}

/** A figure against its target: the two server durations compared, no arithmetic. */
export interface Check {
  readonly figure: string;
  readonly target: string | null;
  readonly meets: boolean | null;
}

/** The RPO and RTO checks of an estimate against a data's tier; a target absent gives no verdict. */
export function checks(estimate: Estimate, tier: Tier | undefined): { rpo: Check; rto: Check } {
  const rpo = estimate.worst_rpo_seconds;
  const rto = estimate.restore_seconds;
  const t = tier?.rpo_seconds;
  const u = tier?.rto_seconds;
  return {
    rpo: {
      figure: duration(rpo),
      target: t === undefined ? null : duration(t),
      meets: t === undefined ? null : rpo <= t,
    },
    rto: {
      figure: rto === null ? p.cannotEnd : duration(rto),
      target: u === undefined ? null : duration(u),
      meets: u === undefined || rto === null ? null : rto <= u,
    },
  };
}

/** The estimate as the foot's strip and the status line read it. */
export interface Reading {
  readonly rpo: Check;
  readonly rto: Check;
  /** The monthly storage of the destinations that cost, in the server's amounts. */
  readonly money: string;
  /** The verdicts in one sentence, or "Estimate updated." with no tier. */
  readonly announce: string;
}

export function reading(estimate: Estimate, tier: Tier | undefined, currency: string): Reading {
  const { rpo, rto } = checks(estimate, tier);
  const costs = estimate.targets
    .filter((t) => !isZeroAmount(t.storage_monthly))
    .map((t) => amount(t.storage_monthly, currency));
  const verdict = (c: Check, key: "announceRpo" | "announceRto"): string =>
    c.meets === null || c.target === null
      ? ""
      : fill(p[key], {
          figure: c.figure,
          verdict: c.meets ? p.within : p.over,
          target: c.target,
        });
  const sentences = [verdict(rpo, "announceRpo"), verdict(rto, "announceRto")].filter(
    (s) => s !== "",
  );
  return {
    rpo,
    rto,
    money: costs.length === 0 ? p.noStorageCost : fill(p.perMonth, { amount: costs.join(p.plus) }),
    announce: sentences.length === 0 ? p.announceUpdated : sentences.join(" "),
  };
}

/** Whether a number field holds a whole number inside the listing's bounds. */
export function inBounds(text: string, bounds: { min?: number; max?: number }): boolean {
  const n = fieldNumber(text);
  return (
    n !== null &&
    (bounds.min === undefined || n >= bounds.min) &&
    (bounds.max === undefined || n <= bounds.max)
  );
}

// --- Restores, copies and carried media (chunk 23) ------------------------------------

export type RestoreOffer = NonNullable<PolicyEntry["restore"]>;
export type OfferedWhat = RestoreOffer["whats"][number];
export type OfferedCopy = OfferedWhat["copies"][number];

/** The listing's restore entry on a box; undefined when not offered. */
export function restoreEntry(listing: Actions | null, box: string): PolicyEntry | undefined {
  return listing?.actions.find(
    (a) =>
      a.kind === "restore" &&
      a.target_kind === "box" &&
      a.target === box &&
      a.restore !== undefined,
  );
}

/** The restores and tests the state lists, as one box's progress line shows them. */
export function restoresOfBox(state: Pick<State, "durability"> | null, box: string): Restore[] {
  return (state?.durability?.restores ?? []).filter((r) => r.box === box);
}

/** What a restore restores, in words: a data's label, a box's image. */
export function whatWords(view: Pick<State, "boxes">, what: string): string {
  if (what.startsWith("image.")) {
    return fill(m.imageOf, { box: boxLabel(view, what.slice("image.".length)) });
  }
  for (const b of view.boxes) {
    const d = b.data?.find((x) => x.name === what);
    if (d !== undefined) return d.label;
  }
  return what;
}

/** A copy's identity in the restore's parameters and the state's copies: policy, target and point. */
export function copyKey(policy: string, target: string, at: string): string {
  return `${policy}\n${target}\n${at}`;
}

/** The copy's kind in words, "full", "incremental" or "image", by its policy's settings. */
export function copyKind(view: View, policy: string, what: string): string {
  if (what.startsWith("image.")) return m.kindImage;
  const kind = policyOf(view, policy)?.settings.kind;
  if (kind === "full") return m.kindFull;
  if (kind === "incremental") return m.kindIncremental;
  return policy === "" ? "" : (kind ?? "");
}

/** A copy's state chip: its class, its glyph and words, the measured restore time when proved. */
export function copyChip(
  test: Copy["test"],
  proved: string | null,
): { readonly cls: string; readonly text: string; readonly sub: string | null } {
  if (test === "proved") {
    return {
      cls: "chip-ok",
      text: m.chipProved,
      sub: proved === null ? null : fill(m.restoresIn, { time: proved }),
    };
  }
  if (test === "failed") return { cls: "chip-crit", text: m.chipFailed, sub: null };
  return { cls: "chip-neutral", text: m.chipUntested, sub: null };
}

/**
 * The measured restore time of a proved copy, from the last successful
 * test of its policy that the outcomes keep: the server's figure, never
 * worked out here; null when the outcomes no longer hold it.
 */
export function provedTime(view: View, c: { policy: string; what: string }): string | null {
  const outcomes = view.durability?.restore_outcomes ?? [];
  for (let i = outcomes.length - 1; i >= 0; i--) {
    const o = outcomes[i];
    if (o === undefined || !o.test || !o.succeeded || o.policy !== c.policy) continue;
    if (o.data === c.what || `data.${o.data}` === c.what || `image.${o.data}` === c.what) {
      return duration(o.rto_seconds);
    }
  }
  return null;
}

/** Where a copy is, in words: its destination, or its removable disk's place. */
export function whereWords(
  view: View,
  c: {
    target: string;
    disk?: string | undefined;
    site?: string | undefined;
    carried_to?: string | undefined;
  },
): string {
  if (c.disk === undefined) return destinationWords(view, c.target);
  if (c.site !== undefined) {
    return fill(m.removableAt, { disk: c.disk, site: siteLabel(view, c.site) });
  }
  if (c.carried_to !== undefined) {
    return fill(m.removableWith, { disk: c.disk, site: siteLabel(view, c.carried_to) });
  }
  return fill(m.removableIn, { disk: c.disk });
}

/** A copy's lock in words: "locked until Mon 03-08 02:00:00 UTC" or "not locked". */
export function lockWords(lockedUntil: string | undefined, clock: string): string {
  return lockedUntil === undefined
    ? m.notLocked
    : fill(m.lockedUntil, { time: shortTime(lockedUntil, clock) });
}

/** The policies of other boxes that keep copies on this box, with how many each holds. */
export interface HeldLine {
  readonly policy: string;
  /** What the policy copies and how many copies this box holds: "Orders from Main database: 5 copies". */
  readonly text: string;
  readonly source: string | null;
}

export function heldHere(view: View, box: string): HeldLine[] {
  const out: HeldLine[] = [];
  for (const x of policies(view)) {
    if (!x.settings.where.includes(box)) continue;
    const source = sourceBox(view, x.settings.what);
    if (source === box) continue;
    const n = copies(view).filter((c) => c.policy === x.id && c.target === box).length;
    const copiesWords = fill(n === 1 ? m.oneCopy : m.nCopies, { n });
    const what = x.settings.what;
    let text: string;
    if (what.startsWith("copies.")) {
      text = fill(m.heldCopies, { source: what.slice("copies.".length), copies: copiesWords });
    } else if (what.startsWith("image.")) {
      text = fill(m.heldImage, { what: whatWords(view, what), copies: copiesWords });
    } else {
      text = fill(m.heldData, {
        what: whatWords(view, what),
        box: source === null ? "" : boxLabel(view, source),
        copies: copiesWords,
      });
    }
    out.push({ policy: x.id, text, source });
  }
  return out;
}

/** A removable disk of a box, as the Removable disks list says it. */
export interface DiskLine {
  readonly part: string;
  readonly name: string;
  readonly copy: string;
  readonly place: string;
  /** The courier's arrival, a Wait, when a disk travels. */
  readonly arrives: string | null;
}

export function disksOfBox(view: View, box: string, clock: string): DiskLine[] {
  return (view.durability?.disks ?? [])
    .filter((d) => d.box === box)
    .map((d) => {
      const copy =
        d.policy === undefined || d.point === undefined
          ? m.diskEmpty
          : fill(m.diskCopy, { policy: d.policy, time: shortTime(d.point, clock) });
      let place: string = m.diskIn;
      if (d.offline && d.at !== undefined) place = fill(m.diskAt, { site: siteLabel(view, d.at) });
      let arrives: string | null = null;
      if (d.carried_to !== undefined && d.arrives !== undefined) {
        const back = d.carried_to === siteOfBox(view, d.box);
        place = fill(back ? m.diskBack : m.diskTo, { site: siteLabel(view, d.carried_to) });
        arrives = d.arrives;
      }
      return { part: d.part, name: fill(m.diskName, { disk: d.part }), copy, place, arrives };
    });
}

/** The notices' fields of a restore's start: the copy's point, its policy and target. */
export interface RestoreOrigin {
  readonly at: string;
  readonly from: string;
  readonly policy: string;
  readonly tick: number;
}

interface NoticeRowLike {
  readonly kind?: string | undefined;
  readonly tick: number;
  readonly fields?: readonly { name?: string | undefined; value?: unknown }[] | undefined;
}

/** The latest start of a restore (or a test) on a box named by its what, from the notices. */
export function originOf(
  notices: readonly NoticeRowLike[],
  box: string,
  what: string,
  test: boolean,
  before: number = Number.POSITIVE_INFINITY,
): RestoreOrigin | undefined {
  for (let i = notices.length - 1; i >= 0; i--) {
    const n = notices[i];
    if (n === undefined || n.kind !== "restore_started" || n.tick > before) continue;
    const f = new Map((n.fields ?? []).map((x) => [x.name, String(x.value)]));
    if (f.get("box") !== box || f.get("what") !== what || (f.get("test") === "true") !== test) {
      continue;
    }
    return {
      at: f.get("at") ?? "",
      from: f.get("from") ?? "",
      policy: f.get("policy") ?? "",
      tick: n.tick,
    };
  }
  return undefined;
}

/** What a restore is, by the server's own fields: a test, an image restore, a partial or a full one. */
export function restoreKind(r: Pick<Restore, "test" | "what" | "mode">): RestoreProgress["kind"] {
  if (r.test) return "test";
  if (r.what.startsWith("image.")) return "image";
  return r.mode === "partial" ? "partial" : "restore";
}

/** A restore's progress line, as the Box tab and the map read it. */
export interface RestoreProgress {
  readonly kind: "restore" | "partial" | "test" | "image";
  readonly text: string;
  readonly percent: number;
  readonly paused: boolean;
  /** The expected end, a Short time; null when none is given or the restore is paused. */
  readonly end: string | null;
}

/** A paused restore's line: what it waits for, never why. */
function pausedLine(
  view: View,
  kind: RestoreProgress["kind"],
  origin: RestoreOrigin | undefined,
  figures: { phase: string; percent: number },
): string {
  const b = messages.box;
  const destination =
    origin === undefined || origin.from === ""
      ? b.waitingGeneric
      : destinationWords(view, origin.from);
  const line =
    kind === "test" ? b.testPausedLine : kind === "partial" ? b.partialPausedLine : b.pausedLine;
  return fill(line, { destination, ...figures });
}

/** A running restore's line, by its kind and mode. */
function runningLine(
  view: View,
  r: Restore,
  kind: RestoreProgress["kind"],
  copy: { time: string; origin: RestoreOrigin | undefined },
  figures: { phase: string; percent: number },
): string {
  const b = messages.box;
  const what = whatWords(view, r.what);
  const named = copy.time === "" ? "" : fill(b.copyOf, { time: copy.time });
  if (kind === "test") {
    const source = sourceBox(view, r.what);
    return fill(b.testLine, {
      what,
      source: source === null ? "" : boxLabel(view, source),
      ...figures,
    });
  }
  if (kind === "image")
    return fill(b.imageLine, { box: boxLabel(view, r.box), copy: named, ...figures });
  if (kind === "partial") return fill(b.partialLine, { what, copy: named, ...figures });
  if (r.mode === "point_in_time" && copy.time !== "") {
    return fill(b.restoreLinePit, { what, time: copy.time, ...figures });
  }
  return fill(b.restoreLine, { what, copy: named, ...figures });
}

export function restoreProgress(
  view: View,
  r: Restore,
  clock: string,
  origin: RestoreOrigin | undefined,
): RestoreProgress {
  const figures = {
    phase: messages.box.phases[r.phase] ?? r.phase,
    percent: Math.round(r.progress * 100),
  };
  const kind = restoreKind(r);
  const time = origin === undefined || origin.at === "" ? "" : shortTime(origin.at, clock);
  const end = r.paused || r.expected_end === undefined ? null : shortTime(r.expected_end, clock);
  let text = r.paused
    ? pausedLine(view, kind, origin, figures)
    : runningLine(view, r, kind, { time, origin }, figures);
  if (end !== null) text += fill(messages.box.expectedEnd, { time: end });
  return { kind, text, percent: figures.percent, paused: r.paused, end };
}

/** A box's last restore into it: the outcome as the backup tool reports it. */
export interface LastRestore {
  readonly restored: string;
  readonly ended: string;
  readonly rpo: string | null;
  readonly rto: string | null;
  readonly unusable: boolean;
}

/** The what an outcome's data names: a data's name, or the box's image. */
function outcomeWhat(held: View["boxes"][number], data: string): string {
  if (data.startsWith("data.") || data.startsWith("image.")) return data;
  return held.data?.some((d) => d.id === data) === true ? `data.${data}` : `image.${data}`;
}

/** The names an outcome's data may carry for a box: the box, its image, its data. */
function outcomeNames(box: string, held: View["boxes"][number]): Set<string> {
  const names = new Set<string>([box, `image.${box}`]);
  for (const d of held.data ?? []) {
    names.add(d.name);
    names.add(d.id);
  }
  return names;
}

export function lastRestore(
  view: View,
  box: string,
  clock: string,
  notices: readonly NoticeRowLike[],
): LastRestore | null {
  const held = view.boxes.find((b) => b.id === box);
  if (held === undefined) return null;
  const names = outcomeNames(box, held);
  const outcomes = view.durability?.restore_outcomes ?? [];
  for (let i = outcomes.length - 1; i >= 0; i--) {
    const o = outcomes[i];
    if (o === undefined || o.test || !names.has(o.data)) continue;
    const what = outcomeWhat(held, o.data);
    const origin = originOf(notices, box, what, false, o.tick);
    const label = whatWords(view, what);
    const time = origin === undefined || origin.at === "" ? "" : shortTime(origin.at, clock);
    const words =
      time === ""
        ? m.lastRestoredPlain
        : o.mode === "point_in_time"
          ? m.lastRestoredPoint
          : m.lastRestoredValue;
    return {
      restored: fill(words, { what: label, time }),
      ended: shortTime(o.time, clock),
      rpo: o.succeeded
        ? fill(m.lastRpoValue, { time: duration(o.rpo_seconds), lost: dataSize(o.rpo_gb) })
        : null,
      rto: o.succeeded ? duration(o.rto_seconds) : null,
      unusable: !o.succeeded,
    };
  }
  return null;
}

// --- Sending a backup and a restore -----------------------------------------------------

/** What a sent backup or restore came to: accepted, or refused with its words and path. */
export type SentRequest =
  | { readonly accepted: true; readonly tick: number }
  | {
      readonly accepted: false;
      readonly words: FieldWords | "wrong-address";
      readonly path?: string | undefined;
    };

async function sendKind(
  game: string,
  kind: string,
  target: string,
  params: Record<string, string>,
  context: RefusalContext,
): Promise<SentRequest> {
  try {
    const accepted = await api.postAction(game, { kind, target, params });
    return { accepted: true, tick: accepted.tick };
  } catch (err) {
    const error = requestError(err);
    if (!(error instanceof ApiError)) {
      return { accepted: false, words: { text: messages.home.unreachable } };
    }
    return { accepted: false, words: fieldWords(error, context), path: error.path };
  }
}

/** Back up now: `backup` on the policy, at once, with no parameter (screens/box-details, Back up now). */
export function sendBackup(game: string, policy: string): Promise<SentRequest> {
  return sendKind(game, "backup", policy, {}, { op: "box-action", box: policy });
}

/** The restore button's request, on its box: the parameters as the offer names them. */
export function sendRestore(
  game: string,
  box: string,
  params: Record<string, string>,
  context: RefusalContext,
): Promise<SentRequest> {
  return sendKind(game, "restore", box, params, { op: "box-action", ...context });
}
