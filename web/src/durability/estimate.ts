// The estimate (screens/box-details, Backups; screens/backup-policy), split from the
// durability slice. Every figure is the server's; nothing here computes one.
import { computed, onBeforeUnmount, ref, watch, type Ref } from "vue";
import * as api from "../api/client";
import { ApiError, Unreachable, requestError } from "../api/client";
import { amount, fieldNumber, isZeroAmount } from "../format";
import { fill, messages } from "../messages";
import { fieldWords, type FieldWords } from "../refusals";
import { tokenMs } from "../tokens";
import {
  siteOfBoxId as siteOfBox,
  destinationBox,
  type View,
  type Estimate,
  type TargetLines,
  type Tier,
} from "../durability";
import { destinationWords, duration, dataSize } from "./words";
import type { PolicyParams } from "./editor";

const p = messages.policy;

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
// @spec-link [[specification_ui_v05_durability_slices]]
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
// @spec-link [[rule_ui_holds_no_rule]]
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
