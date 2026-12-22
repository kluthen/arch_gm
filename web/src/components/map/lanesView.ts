// The Lanes view's own reckoning (screens/lanes: Strands; Lanes Panel; Route
// on the Map; Lanes Through a Box): which colour group each lane belongs
// to and which slot the group holds for the game's life, the strands each
// line carries, a strand's path beside its line's, a shown route's calls
// and their places, and the rows the panel lists. It looks the server's
// lanes up and compares ids and labels: no number of any lane's traffic
// exists in the player's view, so none reaches this file, and every
// strand is drawn at the same width.
// @spec-link [[rule_dots_decorative_until_monitored]]
// @spec-link [[specification_ui_v05_store_slices]]
import type { Lane, RouteStep } from "../../lanes";
import type { Point } from "./layout";

/** How customer lanes are grouped: by their segment, or by their journey's label. */
export type GroupMode = "segment" | "journey";

/** A strand's group, as `data-group` says it (ui_common.css 5.8). */
export type GroupId = "1" | "2" | "3" | "other" | "internal" | "third";

/** The strands' order on a line, and the legend's. */
const GROUP_ORDER: readonly GroupId[] = ["1", "2", "3", "other", "internal", "third"];

const HUED: readonly GroupId[] = ["1", "2", "3"];

/**
 * The slots the customer groups hold, kept for the game's life: a group
 * keeps its colour, and a group appearing later takes the next free slot
 * or "other", never repainting another one.
 */
export type SlotMemory = Map<string, GroupId>;

/** A group's key: a segment's id, a journey's label, or one of the two neutral groups. */
function groupKey(lane: Lane, mode: GroupMode): string {
  if (lane.source.kind === "internal") return "internal";
  if (lane.source.kind === "third_party") return "third";
  return mode === "segment" ? `segment:${lane.source.id}` : `journey:${laneLabel(lane)}`;
}

/** A lane's own label: its journey's or workload's, else its source's. */
function laneLabel(lane: Lane): string {
  return lane.label ?? lane.source.label;
}

/** The name of a customer group: its segment's label, or its journey's. */
function customerName(lane: Lane, mode: GroupMode): string {
  return mode === "segment" ? lane.source.label : laneLabel(lane);
}

/**
 * Gives every lane's group its slot, in first-reach order (the lanes come
 * in the player view's order: segments, then their journeys), adding to
 * the memory without ever changing a slot it holds. Returns each lane's
 * group.
 */
export function assignGroups(
  memory: SlotMemory,
  lanes: readonly Lane[],
  mode: GroupMode,
): GroupId[] {
  const prefix = `${mode}|`;
  const taken = (): number =>
    [...memory.entries()].filter(([k, v]) => k.startsWith(prefix) && v !== "other").length;
  return lanes.map((lane) => {
    const key = groupKey(lane, mode);
    if (key === "internal" || key === "third") return key;
    const at = `${prefix}${key}`;
    let slot = memory.get(at);
    if (slot === undefined) {
      slot = HUED[taken()] ?? "other";
      memory.set(at, slot);
    }
    return slot;
  });
}

/** What the legend lists for a group present on the map. */
export interface Legend {
  readonly id: GroupId;
  /** Present only for the hued groups: the name their swatch carries. */
  readonly name: string | null;
}

/** The groups present, in the legend's order; a hued group names its segment or journey. */
export function legendOf(
  lanes: readonly Lane[],
  groups: readonly GroupId[],
  mode: GroupMode,
): Legend[] {
  const out: Legend[] = [];
  for (const id of GROUP_ORDER) {
    const at = groups.indexOf(id);
    if (at < 0) continue;
    out.push({ id, name: HUED.includes(id) ? customerName(lanes[at] as Lane, mode) : null });
  }
  return out;
}

/** Whether a call crosses a line (from, to), in either direction. */
function crosses(step: RouteStep, line: { from: string; to: string }): boolean {
  return (
    step.from !== undefined &&
    ((step.from === line.from && step.box === line.to) ||
      (step.from === line.to && step.box === line.from))
  );
}

/** One strand: a group's, on one line. */
export interface Strand {
  readonly group: GroupId;
  /** Some lane of the group calls along the line's own direction. */
  readonly forward: boolean;
  /** Some lane of the group calls against it (a call back; both, a line used both ways). */
  readonly backward: boolean;
  /** The group's lanes using the line, by their index in the view's lanes. */
  readonly lanes: readonly number[];
}

/**
 * The strands a line carries: one per group with a lane whose call tree
 * uses the line, in either direction, in the legend's order (at most six).
 */
export function strandsOf(
  lanes: readonly Lane[],
  groups: readonly GroupId[],
  line: { from: string; to: string },
): Strand[] {
  const out: Strand[] = [];
  for (const id of GROUP_ORDER) {
    const used: number[] = [];
    let forward = false;
    let backward = false;
    lanes.forEach((lane, i) => {
      if (groups[i] !== id) return;
      let hit = false;
      for (const step of lane.route) {
        if (!crosses(step, line)) continue;
        hit = true;
        if (step.from === line.from) forward = true;
        else backward = true;
      }
      if (hit) used.push(i);
    });
    if (used.length > 0) out.push({ group: id, forward, backward, lanes: used });
  }
  return out;
}

/**
 * A polyline moved sideways by `d` (positive: to the left of its
 * direction): each corner moves along its mitre, so parallel strands keep
 * their gap through a turn. A repeated point is dropped.
 */
export function offsetPath(points: readonly Point[], d: number): Point[] {
  const pts = points.filter(
    (p, i) => i === 0 || p.x !== points[i - 1]?.x || p.y !== points[i - 1]?.y,
  );
  if (d === 0 || pts.length < 2) return pts;
  const normal = (a: Point, b: Point): Point => {
    const len = Math.hypot(b.x - a.x, b.y - a.y);
    return { x: (a.y - b.y) / len, y: (b.x - a.x) / len };
  };
  const normals = pts.slice(1).map((b, i) => normal(pts[i] as Point, b));
  return pts.map((p, i) => {
    const before = normals[i - 1];
    const after = normals[i];
    const n1 = before ?? (after as Point);
    const n2 = after ?? n1;
    const dot = n1.x * n2.x + n1.y * n2.y;
    if (dot < -0.5) return { x: p.x + n1.x * d, y: p.y + n1.y * d };
    const k = d / (1 + dot);
    return { x: p.x + (n1.x + n2.x) * k, y: p.y + (n1.y + n2.y) * k };
  });
}

/** The sideways offsets of `n` strands centred on a line: step apart. */
export function offsetsOf(n: number, step: number): number[] {
  return Array.from({ length: n }, (_, i) => (i - (n - 1) / 2) * step);
}

/** The lanes whose route reaches a box, by index. */
export function throughBox(lanes: readonly Lane[], box: string): number[] {
  const out: number[] = [];
  lanes.forEach((lane, i) => {
    if (lane.route.some((s) => s.box === box)) out.push(i);
  });
  return out;
}

/** A row of the panel: a segment's head row, a journey, a workload or a third party's lane. */
export interface Row {
  /** Stable key: `segment:<id>`, or `lane:<index>`. */
  readonly key: string;
  readonly kind: "segment" | "journey" | "internal" | "third";
  /** The row's label. */
  readonly label: string;
  /** The lanes the row stands for, by index: a segment's head row, all its journeys. */
  readonly lanes: readonly number[];
  /** The name its route is announced and its button named by: "Bakeries, Log in". */
  readonly name: string;
}

/** The panel's rows by caption, in the view's order. */
export interface Rows {
  /** A segment with its journeys, in order; a segment of one journey has none under it. */
  readonly customers: readonly { readonly head: Row; readonly journeys: readonly Row[] }[];
  readonly internal: readonly Row[];
  readonly third: readonly Row[];
}

/** The panel's rows: segments with their journeys, workloads, third parties' lanes. */
export function rowsOf(lanes: readonly Lane[], thirdRow: (party: string) => string): Rows {
  const customers: { head: Row; journeys: Row[] }[] = [];
  const internal: Row[] = [];
  const third: Row[] = [];
  lanes.forEach((lane, i) => {
    if (lane.source.kind === "internal") {
      internal.push({
        key: `lane:${i}`,
        kind: "internal",
        label: laneLabel(lane),
        lanes: [i],
        name: laneLabel(lane),
      });
    } else if (lane.source.kind === "third_party") {
      const label = thirdRow(lane.source.label);
      third.push({ key: `lane:${i}`, kind: "third", label, lanes: [i], name: label });
    } else {
      let entry = customers.find((c) => c.head.key === `segment:${lane.source.id}`);
      if (entry === undefined) {
        entry = {
          head: {
            key: `segment:${lane.source.id}`,
            kind: "segment",
            label: lane.source.label,
            lanes: [],
            name: lane.source.label,
          },
          journeys: [],
        };
        customers.push(entry);
      }
      (entry.head.lanes as number[]).push(i);
      if (lane.label !== undefined || lane.journey !== undefined) {
        entry.journeys.push({
          key: `lane:${i}`,
          kind: "journey",
          label: laneLabel(lane),
          lanes: [i],
          name: `${lane.source.label}, ${laneLabel(lane)}`,
        });
      }
    }
  });
  return { customers, internal, third };
}

/** One call of a shown route, with the place it holds in its lane's tree. */
export interface Call {
  readonly lane: number;
  readonly place: number;
  readonly step: RouteStep;
}

/** The calls of the shown lanes, each lane's in call order. */
// @spec-link [[rule_lanes_exist_without_monitoring]]
export function callsOf(lanes: readonly Lane[], shown: readonly number[]): Call[] {
  return shown.flatMap((i) =>
    (lanes[i] as Lane).route.map((step, at) => ({ lane: i, place: at + 1, step })),
  );
}

/**
 * Each box a route reaches with its call places, "1", "2 · 4": the places
 * of every shown lane's calls to it, sorted and not repeated.
 */
export function placesOf(calls: readonly Call[]): Map<string, string> {
  const by = new Map<string, number[]>();
  for (const c of calls) {
    const list = by.get(c.step.box) ?? [];
    if (!list.includes(c.place)) list.push(c.place);
    by.set(c.step.box, list);
  }
  return new Map(
    [...by.entries()].map(([box, list]) => [box, list.sort((a, b) => a - b).join(" · ")]),
  );
}
