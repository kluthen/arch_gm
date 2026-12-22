// Restores, copies and carried media (screens/box-details, Backups; screens/backup-policy), split from the
// durability slice. Every figure is the server's; nothing here computes one.
import type { Actions, State } from "../api/types.gen";
import { shortTime } from "../format";
import { boxLabel, boxOf } from "../boxes";
import { siteLabel } from "../hardware";
import { fill, messages } from "../messages";
import {
  siteOfBoxId as siteOfBox,
  sourceBox,
  policyOf,
  policies,
  copies,
  type View,
  type Copy,
  type Restore,
  type PolicyEntry,
} from "../durability";
import { destinationWords, duration, dataSize } from "./words";

const m = messages.backups;

// --- Restores, copies and carried media (chunk 23) ------------------------------------

export type RestoreOffer = NonNullable<PolicyEntry["restore"]>;
export type OfferedWhat = RestoreOffer["whats"][number];
export type OfferedCopy = OfferedWhat["copies"][number];

/** The listing's restore entry on a box; undefined when not offered. */
// @spec-link [[specification_ui_v05_durability_slices]]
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
// @spec-link [[rule_ui_holds_no_rule]]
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

/** The copy a restore or an outcome names: its point, its policy and target; empty for a reinstall. */
interface RestoreOrigin {
  readonly at: string;
  readonly from: string;
  readonly policy: string;
}

/** The copy a restore in progress, or an outcome, names, from the server's own fields. */
function originOf(r: {
  readonly policy?: string | undefined;
  readonly from?: string | undefined;
  readonly at?: string | undefined;
}): RestoreOrigin {
  return { at: r.at ?? "", from: r.from ?? "", policy: r.policy ?? "" };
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
  origin: RestoreOrigin,
  figures: { phase: string; percent: number },
): string {
  const b = messages.box;
  const destination = origin.from === "" ? b.waitingGeneric : destinationWords(view, origin.from);
  const line =
    kind === "test" ? b.testPausedLine : kind === "partial" ? b.partialPausedLine : b.pausedLine;
  return fill(line, { destination, ...figures });
}

/** A running restore's line, by its kind and mode. */
function runningLine(
  view: View,
  r: Restore,
  kind: RestoreProgress["kind"],
  copy: { time: string; origin: RestoreOrigin },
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

// @spec-link [[specification_ui_v05_durability_slices]]
export function restoreProgress(view: View, r: Restore, clock: string): RestoreProgress {
  const figures = {
    phase: messages.box.phases[r.phase] ?? r.phase,
    percent: Math.round(r.progress * 100),
  };
  const kind = restoreKind(r);
  const origin = originOf(r);
  const time = origin.at === "" ? "" : shortTime(origin.at, clock);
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

export function lastRestore(view: View, box: string, clock: string): LastRestore | null {
  const held = boxOf(view, box);
  if (held === undefined) return null;
  const names = outcomeNames(box, held);
  const outcomes = view.durability?.restore_outcomes ?? [];
  for (let i = outcomes.length - 1; i >= 0; i--) {
    const o = outcomes[i];
    if (o === undefined || o.test || !names.has(o.data)) continue;
    const what = outcomeWhat(held, o.data);
    const origin = originOf(o);
    const label = whatWords(view, what);
    const time = origin.at === "" ? "" : shortTime(origin.at, clock);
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
