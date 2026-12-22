// The durability slice (screens/box-details, Backups; screens/backup-policy):
// the state's durability block as the server sent it, its types and the
// selectors the store and the modules of `durability/` read (words,
// editor, estimate, restores, requests). Every figure is the server's;
// nothing here computes a game figure.
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[rule_policy_estimate]]
// @spec-link [[rule_estimate_reveals_nothing_hidden]]
import type { Actions, FrameMessage, PolicyEstimate, State } from "./api/types.gen";

export type View = Pick<State, "boxes"> &
  Partial<Pick<State, "durability" | "inventory" | "sites">>;

export type Durability = NonNullable<State["durability"]>;
export type Policy = Durability["policies"][number];

export type Report = Policy["reports"][number];
export type Copy = Durability["copies"][number];
export type Restore = Durability["restores"][number];

export type Estimate = PolicyEstimate;
export type TargetLines = Estimate["targets"][number];
export type StateBox = State["boxes"][number];
export type Tier = NonNullable<NonNullable<StateBox["data"]>[number]["targets"]>;
export type PolicyEntry = Actions["actions"][number];

export { siteOfBox as siteOfBoxId };

/** The site a box stands on, from the inventory; undefined for a cloud box. */
function siteOfBox(view: View, box: string): string | undefined {
  return view.inventory?.find(
    (i) => i.arrays.some((a) => a.box === box) || i.parts.some((x) => x.box === box),
  )?.site;
}

// --- The slice -----------------------------------------------------------------

/** The state's durability block as sent; null in a game without one. */
// @spec-link [[specification_ui_v05_durability_slices]]
export function durability(state: Pick<State, "durability"> | null): Durability | null {
  return state?.durability ?? null;
}

/**
 * A frame's durability block (each run's progress, each continuous
 * policy's window) laid over the state's policies as sent: only what a
 * frame says moves; a run that began or ended since the last read of the
 * state shows when the state is read again.
 */
// @spec-link [[specification_ui_v05_durability_slices]]
// @spec-link [[rule_ui_holds_no_rule]]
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
// @spec-link [[specification_ui_v05_durability_slices]]
// @spec-link [[rule_ui_holds_no_rule]]
export function setPolicyEntry(listing: Actions | null): PolicyEntry | undefined {
  return listing?.actions.find((a) => a.kind === "set_policy");
}

/** The box a destination id names: "removable.app" is app's disks; any other id is the box. */
export function destinationBox(target: string): string {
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
