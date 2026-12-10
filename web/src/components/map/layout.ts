// The map's layout (screens/game, Map: Columns; v0.2 MS §9.1): the
// segments in the first column, then the boxes in the order requests
// reach them, one column per step of the journey, each column centred in
// the drawing. It reads the architecture alone (the segments, the boxes
// and the lines, in scenario order) and the nodes' sizes, so the same
// architecture always draws the same map. It also holds the decorative
// dots' arithmetic (motion.md, Decorative Dots): their phase follows real
// time at a fixed tempo, never the game's speed. With two or more
// segments, their lines fan in (screens/game, Map: Fan-in; ui_common.css
// 5.3): each runs right to one shared trunk, the trunk's last stretch to
// the server, with one arrow and one tag; a segment absent from the
// player view is simply not laid out (Map: Segment appearing).
// @spec-link [[rule_map_laid_out_from_architecture]]
// @spec-link [[rule_inactive_segment]]
// @spec-link [[rule_dots_decorative_until_monitored]]

/** The architecture the map draws: what the player view gives of it. */
export interface Architecture {
  readonly segments: readonly { readonly id: string }[];
  readonly boxes: readonly { readonly id: string }[];
  readonly lines: readonly { readonly from: string; readonly to: string }[];
}

/** The drawing's geometry, in its own units, from the --map-* tokens. */
export interface MapMetrics {
  /** --map-box-w: every node's width. */
  readonly nodeW: number;
  /** --map-col-gap. */
  readonly colGap: number;
  /** --map-row-gap. */
  readonly rowGap: number;
  /** --map-pad. */
  readonly pad: number;
  /** --map-col-gap-fan: the segment column's gap to the next with two or more segments. */
  readonly colGapFan: number;
  /** --map-fan-x: how far right of the segment column a fanned line turns into the trunk. */
  readonly fanX: number;
}

/** A node's height, as drawn at rest (a box without its progress row). */
export interface NodeHeights {
  readonly segment: number;
  readonly box: number;
}

export type NodeKind = "segment" | "box";

/** A node placed on the drawing: its top-left corner, width and height. */
export interface PlacedNode {
  readonly id: string;
  readonly kind: NodeKind;
  readonly column: number;
  readonly row: number;
  readonly x: number;
  readonly y: number;
  readonly w: number;
  readonly h: number;
}

export interface Point {
  readonly x: number;
  readonly y: number;
}

/**
 * A line placed: from the right edge's middle of the node a request leaves
 * to the left edge's middle of the node it reaches. A straight line's
 * points are its two ends; a fanned line's (`fan`) turn into the trunk and
 * out along its last stretch. Only a `marked` line draws the arrow and the
 * "not monitored" tag: every straight line, and one line per fan.
 */
export interface PlacedLine {
  readonly from: string;
  readonly to: string;
  readonly x0: number;
  readonly y0: number;
  readonly x1: number;
  readonly y1: number;
  readonly fan: boolean;
  readonly marked: boolean;
  readonly points: readonly Point[];
}

export interface MapLayout {
  readonly width: number;
  readonly height: number;
  /** The nodes column by column, top to bottom: the map's reading and keyboard order. */
  readonly nodes: readonly PlacedNode[];
  readonly columns: readonly (readonly PlacedNode[])[];
  /** The lines whose two ends are on the map: the segments' in their order, then the others in scenario order. */
  readonly lines: readonly PlacedLine[];
}

/**
 * The map's columns, as ids: the segments first, in scenario order, then
 * the boxes by the step at which requests reach them (the longest path to
 * them from a segment along the lines), each column in scenario order. A
 * box no line reaches takes the first box column.
 */
export function columnsOf(arch: Architecture): { kind: NodeKind; ids: string[] }[] {
  const segments = new Set(arch.segments.map((s) => s.id));
  const boxes = new Set(arch.boxes.map((b) => b.id));
  const step = new Map<string, number>();
  for (const b of arch.boxes) step.set(b.id, 1);
  // Longest path from the segments: at most one pass per box settles it;
  // a cycle cannot push a box past the number of boxes.
  for (let pass = 0; pass < arch.boxes.length; pass++) {
    let changed = false;
    for (const l of arch.lines) {
      if (!boxes.has(l.to)) continue;
      const from = segments.has(l.from) ? 0 : step.get(l.from);
      if (from === undefined) continue;
      const next = Math.min(from + 1, arch.boxes.length);
      if (next > (step.get(l.to) ?? 1)) {
        step.set(l.to, next);
        changed = true;
      }
    }
    if (!changed) break;
  }
  const columns: { kind: NodeKind; ids: string[] }[] = [];
  if (arch.segments.length > 0) {
    columns.push({ kind: "segment", ids: arch.segments.map((s) => s.id) });
  }
  const steps = [...new Set(step.values())].sort((a, b) => a - b);
  for (const s of steps) {
    columns.push({
      kind: "box",
      ids: arch.boxes.filter((b) => step.get(b.id) === s).map((b) => b.id),
    });
  }
  return columns;
}

/** layOut places the architecture's nodes and lines on the drawing. */
export function layOut(arch: Architecture, heights: NodeHeights, m: MapMetrics): MapLayout {
  const cols = columnsOf(arch);
  const colHeights = cols.map((c) => {
    const h = c.kind === "segment" ? heights.segment : heights.box;
    return c.ids.length * h + Math.max(0, c.ids.length - 1) * m.rowGap;
  });
  const tallest = Math.max(0, ...colHeights);
  // Two or more segments fan in: the segment column's gap widens to hold
  // the one tag on the last stretch clear of the trunk.
  const fan = arch.segments.length >= 2;
  const gaps = cols.slice(1).map((_, i) => (fan && i === 0 ? m.colGapFan : m.colGap));
  const lefts: number[] = [];
  let left = m.pad;
  for (let i = 0; i < cols.length; i++) {
    lefts.push(left);
    left += m.nodeW + (gaps[i] ?? 0);
  }
  const width = 2 * m.pad + cols.length * m.nodeW + gaps.reduce((sum, g) => sum + g, 0);
  const height = 2 * m.pad + tallest;

  const columns: PlacedNode[][] = cols.map((c, column) => {
    const h = c.kind === "segment" ? heights.segment : heights.box;
    const x = lefts[column] ?? m.pad;
    let y = m.pad + (tallest - (colHeights[column] ?? 0)) / 2;
    return c.ids.map((id, row) => {
      const node: PlacedNode = { id, kind: c.kind, column, row, x, y, w: m.nodeW, h };
      y += h + m.rowGap;
      return node;
    });
  });
  const nodes = columns.flat();
  const byId = new Map(nodes.map((n) => [n.id, n]));
  const segmentOrder = new Map(arch.segments.map((s, i) => [s.id, i]));
  const ordered = arch.lines
    .map((l, i) => ({ l, i, s: segmentOrder.get(l.from) }))
    .sort((p, q) => {
      if (p.s !== undefined && q.s !== undefined) return p.s - q.s || p.i - q.i;
      if (p.s !== undefined) return -1;
      if (q.s !== undefined) return 1;
      return p.i - q.i;
    })
    .map((p) => p.l);
  const trunkX = m.pad + m.nodeW + m.fanX;
  /** The nodes a fan already reached: its first line carries the arrow and the tag. */
  const fanned = new Set<string>();
  const lines: PlacedLine[] = [];
  for (const l of ordered) {
    const a = byId.get(l.from);
    const b = byId.get(l.to);
    if (a === undefined || b === undefined) continue;
    const x0 = a.x + a.w;
    const y0 = a.y + a.h / 2;
    const x1 = b.x;
    const y1 = b.y + b.h / 2;
    const isFan = fan && a.kind === "segment";
    const marked = !isFan || !fanned.has(l.to);
    if (isFan) fanned.add(l.to);
    lines.push({
      from: l.from,
      to: l.to,
      x0,
      y0,
      x1,
      y1,
      fan: isFan,
      marked,
      points: isFan
        ? [
            { x: x0, y: y0 },
            { x: trunkX, y: y0 },
            { x: trunkX, y: y1 },
            { x: x1, y: y1 },
          ]
        : [
            { x: x0, y: y0 },
            { x: x1, y: y1 },
          ],
    });
  }
  return { width, height, nodes, columns, lines };
}

/** A polyline's length. */
export function pathLength(points: readonly Point[]): number {
  let total = 0;
  for (let i = 1; i < points.length; i++) {
    const a = points[i - 1] as Point;
    const b = points[i] as Point;
    total += Math.hypot(b.x - a.x, b.y - a.y);
  }
  return total;
}

/** The point at a distance along a polyline, clamped to its ends. */
export function pointAt(points: readonly Point[], distance: number): Point {
  let left = Math.max(0, distance);
  for (let i = 1; i < points.length; i++) {
    const a = points[i - 1] as Point;
    const b = points[i] as Point;
    const seg = Math.hypot(b.x - a.x, b.y - a.y);
    if (left <= seg || i === points.length - 1) {
      const t = seg === 0 ? 0 : Math.min(1, left / seg);
      return { x: a.x + (b.x - a.x) * t, y: a.y + (b.y - a.y) * t };
    }
    left -= seg;
  }
  return points[0] ?? { x: 0, y: 0 };
}

/**
 * A polyline shortened by `by` at its end (where the arrow stands), its
 * last stretch shortened in its own direction.
 */
export function shortened(points: readonly Point[], by: number): Point[] {
  const out = points.map((p) => ({ ...p }));
  const n = out.length;
  if (n < 2) return out;
  const a = out[n - 2] as Point;
  const b = out[n - 1] as Point;
  const seg = Math.hypot(b.x - a.x, b.y - a.y);
  if (seg === 0) return out;
  const k = Math.max(0, seg - by) / seg;
  out[n - 1] = { x: a.x + (b.x - a.x) * k, y: a.y + (b.y - a.y) * k };
  return out;
}

/**
 * The scale that fits the drawing in the region (screens/game, Map: Fit):
 * uniform, never above 1, never below the minimum (the region scrolls
 * then).
 */
export function fitScale(
  drawing: { width: number; height: number },
  region: { width: number; height: number },
  min: number,
): number {
  if (drawing.width <= 0 || drawing.height <= 0) return 1;
  const fit = Math.min(region.width / drawing.width, region.height / drawing.height, 1);
  return Math.max(min, fit);
}

/**
 * The next node for a map key (screens/game, Focus and Keyboard: Map
 * keys): Left and Right to the neighbouring column's node nearest in
 * height, Up and Down within the column, Home and End to the first and
 * last node. Null for any other key, or where there is no move.
 */
export function nextNode(layout: MapLayout, from: string, key: string): string | null {
  const nodes = layout.nodes;
  if (nodes.length === 0) return null;
  if (key === "Home") return nodes[0]?.id ?? null;
  if (key === "End") return nodes[nodes.length - 1]?.id ?? null;
  const at = nodes.find((n) => n.id === from);
  if (at === undefined) return null;
  const column = layout.columns[at.column] ?? [];
  switch (key) {
    case "ArrowUp":
      return column[at.row - 1]?.id ?? null;
    case "ArrowDown":
      return column[at.row + 1]?.id ?? null;
    case "ArrowLeft":
    case "ArrowRight": {
      const next = layout.columns[at.column + (key === "ArrowLeft" ? -1 : 1)];
      if (next === undefined || next.length === 0) return null;
      const middle = at.y + at.h / 2;
      let best = next[0] as PlacedNode;
      for (const n of next) {
        if (Math.abs(n.y + n.h / 2 - middle) < Math.abs(best.y + best.h / 2 - middle)) best = n;
      }
      return best.id;
    }
  }
  return null;
}

/**
 * The dots' phase: how far the first dot has travelled from a line's
 * start, in the drawing's units, after a time in real milliseconds at the
 * fixed tempo (--flow-dot-speed, units per real second) and spacing
 * (--flow-dot-gap). It takes no game speed: at x10,000 the dots move as
 * at x1.
 */
export function dotPhase(realMs: number, tempo: number, gap: number): number {
  if (gap <= 0) return 0;
  const travelled = (realMs / 1000) * tempo;
  return ((travelled % gap) + gap) % gap;
}

/** The distances along a line of length `length` at which its dots stand, for a phase. */
export function dotDistances(length: number, gap: number, phase: number): number[] {
  if (gap <= 0 || length <= 0) return [];
  const out: number[] = [];
  for (let d = phase; d <= length; d += gap) out.push(d);
  return out;
}

/**
 * A fanned line's dots: as dotDistances, but counted back from the line's
 * end, so the fan's lines, which share their last stretch and part of the
 * trunk, put their dots at the same places there and draw as one.
 */
export function dotDistancesToEnd(length: number, gap: number, phase: number): number[] {
  if (gap <= 0 || length <= 0) return [];
  // Every line's dots stand at the same distances from its end, and move
  // forward with the phase.
  const lead = (((length + phase) % gap) + gap) % gap;
  return dotDistances(length, gap, lead);
}
