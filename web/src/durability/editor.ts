// The policy editor's choices and draft (screens/box-details, Backups; screens/backup-policy), split from the
// durability slice. Every figure is the server's; nothing here computes one.
// @spec-link [[specification_ui_v05_durability_slices]]
// @spec-link [[rule_ui_holds_no_rule]]
import type { State } from "../api/types.gen";
import { fieldNumber } from "../format";
import { boxLabel, boxOf } from "../boxes";
import { siteLabel } from "../hardware";
import { fill, messages } from "../messages";
import { DAY_SECONDS } from "../time";
import {
  siteOfBoxId as siteOfBox,
  sourceBox,
  policyOf,
  type View,
  type Policy,
  type PolicyEntry,
} from "../durability";
import { settingSeconds, destinationWords } from "./words";

const p = messages.policy;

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
    const kind = boxOf(view, w)?.kind;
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
  return boxOf(view, target)?.kind === "object_storage";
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
    if (seconds !== null) return seconds / DAY_SECONDS;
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
  return seconds !== null && seconds % DAY_SECONDS === 0 ? String(seconds / DAY_SECONDS) : fallback;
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
  const b = boxOf(view, box);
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
