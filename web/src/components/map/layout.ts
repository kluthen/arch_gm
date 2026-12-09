// The map's layout (screens/game, Map: Columns; v0.2 MS §9.1): the
// segments in the first column, then the boxes in the order requests
// reach them, one column per step of the journey, each column centred in
// the drawing. It reads the architecture alone (the segments, the boxes
// and the lines, in scenario order) and the nodes' sizes, so the same
// architecture always draws the same map. It also holds the decorative
// dots' arithmetic (motion.md, Decorative Dots): their phase follows real
// time at a fixed tempo, never the game's speed.
// @spec-link [[rule_map_laid_out_from_architecture]]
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

/** A line placed: from the right edge's middle of the node a request leaves to the left edge's middle of the node it reaches. */
export interface PlacedLine {
  readonly from: string;
  readonly to: string;
  readonly x0: number;
  readonly y0: number;
  readonly x1: number;
  readonly y1: number;
}

export interface MapLayout {
  readonly width: number;
  readonly height: number;
  /** The nodes column by column, top to bottom: the map's reading and keyboard order. */
  readonly nodes: readonly PlacedNode[];
  readonly columns: readonly (readonly PlacedNode[])[];
  /** The lines whose two ends are on the map, in scenario order. */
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
  const width = 2 * m.pad + cols.length * m.nodeW + Math.max(0, cols.length - 1) * m.colGap;
  const height = 2 * m.pad + tallest;

  const columns: PlacedNode[][] = cols.map((c, column) => {
    const h = c.kind === "segment" ? heights.segment : heights.box;
    const x = m.pad + column * (m.nodeW + m.colGap);
    let y = m.pad + (tallest - (colHeights[column] ?? 0)) / 2;
    return c.ids.map((id, row) => {
      const node: PlacedNode = { id, kind: c.kind, column, row, x, y, w: m.nodeW, h };
      y += h + m.rowGap;
      return node;
    });
  });
  const nodes = columns.flat();
  const byId = new Map(nodes.map((n) => [n.id, n]));
  const lines: PlacedLine[] = [];
  for (const l of arch.lines) {
    const a = byId.get(l.from);
    const b = byId.get(l.to);
    if (a === undefined || b === undefined) continue;
    lines.push({
      from: l.from,
      to: l.to,
      x0: a.x + a.w,
      y0: a.y + a.h / 2,
      x1: b.x,
      y1: b.y + b.h / 2,
    });
  }
  return { width, height, nodes, columns, lines };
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
