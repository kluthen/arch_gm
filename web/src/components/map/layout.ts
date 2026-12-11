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
// player view is simply not laid out (Map: Segment appearing). In a game
// with sites (Map: Site frames; ui_common.css 5.4), each run of columns on
// one site, or in the cloud, is enclosed in a frame with its head band
// across its top; frames share one top edge, a frame's pad is added outside
// its columns on top of the column gap, and a site with no box is a
// head-only frame stacked under the last column. A frame head is a node
// of its frame's first column, above its boxes; the cloud frame is none.
// @spec-link [[rule_map_laid_out_from_architecture]]
// @spec-link [[rule_inactive_segment]]
// @spec-link [[rule_dots_decorative_until_monitored]]

/** The architecture the map draws: what the player view gives of it. */
export interface Architecture {
  readonly segments: readonly { readonly id: string }[];
  /** The boxes, each with its site in a game with sites (null or absent: the cloud). */
  readonly boxes: readonly { readonly id: string; readonly site?: string | null }[];
  readonly lines: readonly { readonly from: string; readonly to: string }[];
  /** The player view's sites, in its order: none in a game without sites. */
  readonly sites?: readonly { readonly id: string }[];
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
  /** --map-site-pad: a site frame's inner padding, added outside its columns. */
  readonly sitePad: number;
  /** --map-site-head-h: a site frame's head band. */
  readonly siteHeadH: number;
  /** --map-site-gap: between two stacked frames (a site with no box). */
  readonly siteGap: number;
}

/** A node's height, as drawn at rest (a box without its progress row). */
export interface NodeHeights {
  readonly segment: number;
  readonly box: number;
}

/** A map node: a segment, a box, or a site's frame head. */
export type NodeKind = "segment" | "box" | "site";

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
  /**
   * In a game with sites, where the tag centres along x when the line
   * leaves a frame: the middle of its stretch outside every frame (Map:
   * Lines across frames). Absent: over the last stretch's midpoint.
   */
  readonly tagX?: number;
}

/**
 * A frame placed: a site's, or the cloud's (site null), around its
 * columns, or a site with no box's head-only frame (no columns).
 */
export interface PlacedFrame {
  readonly site: string | null;
  readonly x: number;
  readonly y: number;
  readonly w: number;
  readonly h: number;
  /** Whether it encloses no box: a site with no box, its head band and its pad. */
  readonly headOnly: boolean;
}

export interface MapLayout {
  readonly width: number;
  readonly height: number;
  /** The nodes column by column, top to bottom: the map's reading and keyboard order. */
  readonly nodes: readonly PlacedNode[];
  readonly columns: readonly (readonly PlacedNode[])[];
  /** The lines whose two ends are on the map: the segments' in their order, then the others in scenario order. */
  readonly lines: readonly PlacedLine[];
  /** The frames, drawn first: none in a game without sites. */
  readonly frames: readonly PlacedFrame[];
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

/**
 * The columns' places across and down the drawing, what the nodes, the
 * frames and the drawing's size are laid out from.
 */
interface Grid {
  readonly cols: readonly { readonly kind: NodeKind; readonly ids: readonly string[] }[];
  readonly colHeights: readonly number[];
  readonly withSites: boolean;
  /** A box column's frame: its first box's site, or the cloud (null); undefined for none. */
  readonly frameKey: (c: number) => string | null | undefined;
  readonly lefts: readonly number[];
  /** The last column's right edge, its frame's pad included. */
  readonly right: number;
  readonly boxCols: readonly number[];
  readonly segH: number;
  readonly tallest: number;
  readonly tallestBox: number;
  readonly boxTop: number;
  readonly segTop: number;
}

/** A frame head, before it joins its column's nodes. */
interface Head {
  readonly site: string;
  readonly column: number;
  readonly frame: PlacedFrame;
}

/** layOut places the architecture's nodes, lines and, in a game with sites, frames on the drawing. */
export function layOut(arch: Architecture, heights: NodeHeights, m: MapMetrics): MapLayout {
  const g = gridOf(arch, heights, m);
  const columns = placeColumns(g, heights, m);
  const { frames, bottom } = g.withSites
    ? placeFrames(arch, g, columns, m)
    : { frames: [] as PlacedFrame[], bottom: 0 };
  const lastFrame = frames.at(-1);
  const width = Math.max(
    g.cols.length === 0 ? 2 * m.pad : g.right + m.pad,
    lastFrame === undefined ? 0 : lastFrame.x + lastFrame.w + m.pad,
  );
  const height = g.withSites ? bottom + m.pad : 2 * m.pad + g.tallest;
  const nodes = columns.flat();
  const lines = placeLines(arch, nodes, g.withSites ? frames : null, m);
  return { width, height, nodes, columns, lines, frames };
}

function gridOf(arch: Architecture, heights: NodeHeights, m: MapMetrics): Grid {
  const cols = columnsOf(arch);
  const colHeights = cols.map((c) => {
    const h = c.kind === "segment" ? heights.segment : heights.box;
    return c.ids.length * h + Math.max(0, c.ids.length - 1) * m.rowGap;
  });
  const withSites = (arch.sites?.length ?? 0) > 0;
  const siteOf = new Map(arch.boxes.map((b) => [b.id, b.site ?? null]));
  // A box column's frame: its first box's site, or the cloud (null). The
  // topology keeps a site's boxes in adjacent columns.
  const frameKey = (c: number): string | null | undefined => {
    const col = cols[c];
    if (!withSites || col === undefined || col.kind !== "box") return undefined;
    return siteOf.get(col.ids[0] ?? "") ?? null;
  };
  const lefts = columnLefts(cols.length, arch.segments.length >= 2, frameKey, m);
  const lastLeft = lefts.at(-1);
  const lastFramed = frameKey(cols.length - 1) !== undefined;
  const right = lastLeft === undefined ? m.pad : lastLeft + m.nodeW + (lastFramed ? m.sitePad : 0);
  const segH = cols[0]?.kind === "segment" ? (colHeights[0] ?? 0) : 0;
  const boxCols = cols.map((_, i) => i).filter((i) => cols[i]?.kind === "box");
  const tallestBox = Math.max(0, ...boxCols.map((i) => colHeights[i] ?? 0));
  const tallest = Math.max(0, ...colHeights);
  const { boxTop, segTop } = tops(withSites, segH, tallest, tallestBox, m);
  return {
    cols,
    colHeights,
    withSites,
    frameKey,
    lefts,
    right,
    boxCols,
    segH,
    tallest,
    tallestBox,
    boxTop,
    segTop,
  };
}

/** Each column's left edge. */
function columnLefts(
  count: number,
  fan: boolean,
  frameKey: (c: number) => string | null | undefined,
  m: MapMetrics,
): number[] {
  const lefts: number[] = [];
  let left = m.pad + (frameKey(0) !== undefined ? m.sitePad : 0);
  for (let i = 0; i < count; i++) {
    if (i > 0) left += m.nodeW + columnGap(i, fan, frameKey, m);
    lefts.push(left);
  }
  return lefts;
}

/**
 * The gap before column i. Two or more segments fan in: the segment
 * column's gap widens to hold the one tag on the last stretch clear of the
 * trunk. A frame's edge between two columns adds its pad outside the
 * column, on top of the gap.
 */
function columnGap(
  i: number,
  fan: boolean,
  frameKey: (c: number) => string | null | undefined,
  m: MapMetrics,
): number {
  let gap = fan && i === 1 ? m.colGapFan : m.colGap;
  const before = frameKey(i - 1);
  const here = frameKey(i);
  if (here !== before) {
    if (here !== undefined) gap += m.sitePad;
    if (before !== undefined) gap += m.sitePad;
  }
  return gap;
}

/**
 * The boxes' top: below the frames' shared head band and pad in a game
 * with sites, the segments centred on the boxes and never above the pad.
 */
function tops(
  withSites: boolean,
  segH: number,
  tallest: number,
  tallestBox: number,
  m: MapMetrics,
): { boxTop: number; segTop: number } {
  if (!withSites) return { boxTop: m.pad, segTop: m.pad + (tallest - segH) / 2 };
  let boxTop = m.pad + m.siteHeadH + m.sitePad;
  let segTop = boxTop + tallestBox / 2 - segH / 2;
  if (segTop < m.pad) {
    boxTop += m.pad - segTop;
    segTop = m.pad;
  }
  return { boxTop, segTop };
}

/** The segments and the boxes placed, column by column. */
function placeColumns(g: Grid, heights: NodeHeights, m: MapMetrics): PlacedNode[][] {
  return g.cols.map((c, column) => {
    const h = c.kind === "segment" ? heights.segment : heights.box;
    const x = g.lefts[column] ?? m.pad;
    let y = columnTop(g, column, m);
    return c.ids.map((id, row) => {
      const node: PlacedNode = { id, kind: c.kind, column, row, x, y, w: m.nodeW, h };
      y += h + m.rowGap;
      return node;
    });
  });
}

/** A column's first node's top. */
function columnTop(g: Grid, column: number, m: MapMetrics): number {
  const colH = g.colHeights[column] ?? 0;
  if (!g.withSites) return m.pad + (g.tallest - colH) / 2;
  return g.cols[column]?.kind === "segment" ? g.segTop : g.boxTop + (g.tallestBox - colH) / 2;
}

/**
 * The frames: one per run of columns on one site or in the cloud, then
 * the sites with no box, head-only, stacked under the last column. Each
 * head joins its column's nodes, in place; bottom is the drawing's lowest
 * edge.
 */
function placeFrames(
  arch: Architecture,
  g: Grid,
  columns: PlacedNode[][],
  m: MapMetrics,
): { frames: PlacedFrame[]; bottom: number } {
  const frameTop = g.boxTop - m.sitePad - m.siteHeadH;
  const frameBottom = g.boxTop + g.tallestBox + m.sitePad;
  const runs = runFrames(g, frameTop, frameBottom, m);
  const headOnly = headOnlyFrames(arch, g, columns, runs.framed, frameBottom, m);
  joinHeads([...runs.heads, ...headOnly.heads], columns, m);
  return {
    frames: [...runs.frames, ...headOnly.frames],
    bottom: headOnly.bottom ?? Math.max(frameBottom, g.segTop + g.segH),
  };
}

/** One frame per run of columns on one site or in the cloud. */
function runFrames(
  g: Grid,
  frameTop: number,
  frameBottom: number,
  m: MapMetrics,
): { frames: PlacedFrame[]; heads: Head[]; framed: Set<string> } {
  const frames: PlacedFrame[] = [];
  const heads: Head[] = [];
  const framed = new Set<string>();
  for (let i = 0; i < g.cols.length; i++) {
    const key = g.frameKey(i);
    if (key === undefined || (i > 0 && g.frameKey(i - 1) === key)) continue;
    let last = i;
    while (g.frameKey(last + 1) === key) last++;
    const x = (g.lefts[i] ?? 0) - m.sitePad;
    const frame: PlacedFrame = {
      site: key,
      x,
      y: frameTop,
      w: (g.lefts[last] ?? 0) + m.nodeW + m.sitePad - x,
      h: frameBottom - frameTop,
      headOnly: false,
    };
    frames.push(frame);
    if (key !== null && !framed.has(key)) heads.push({ site: key, column: i, frame });
    if (key !== null) framed.add(key);
  }
  return { frames, heads, framed };
}

/**
 * The sites with no box, head-only: under the last box column, or in a
 * column of their own when no box is drawn (pushed onto columns). bottom:
 * the last one's lower edge, undefined for none.
 */
function headOnlyFrames(
  arch: Architecture,
  g: Grid,
  columns: PlacedNode[][],
  framed: ReadonlySet<string>,
  frameBottom: number,
  m: MapMetrics,
): { frames: PlacedFrame[]; heads: Head[]; bottom: number | undefined } {
  let headColumn = g.boxCols.at(-1);
  let headX = headColumn === undefined ? 0 : (g.lefts[headColumn] ?? 0) - m.sitePad;
  let y = frameBottom + m.siteGap;
  if (headColumn === undefined) {
    headColumn = g.cols.length;
    headX = g.cols.length === 0 ? m.pad : g.right + m.colGap;
    y = m.pad;
    columns.push([]);
  }
  const frames: PlacedFrame[] = [];
  const heads: Head[] = [];
  let bottom: number | undefined;
  for (const site of arch.sites ?? []) {
    if (framed.has(site.id)) continue;
    const frame: PlacedFrame = {
      site: site.id,
      x: headX,
      y,
      w: m.nodeW + 2 * m.sitePad,
      h: m.siteHeadH + m.sitePad,
      headOnly: true,
    };
    frames.push(frame);
    heads.push({ site: site.id, column: headColumn, frame });
    bottom = y + frame.h;
    y = bottom + m.siteGap;
  }
  return { frames, heads, bottom };
}

/**
 * Each head joins its column's nodes: a frame's above its boxes, a
 * head-only frame's under what stands there, in the sites' order; then
 * every column's rows are numbered again.
 */
function joinHeads(heads: readonly Head[], columns: PlacedNode[][], m: MapMetrics): void {
  for (const head of heads) {
    const column = columns[head.column];
    if (column === undefined) continue;
    const node: PlacedNode = {
      id: head.site,
      kind: "site",
      column: head.column,
      row: 0,
      x: head.frame.x,
      y: head.frame.y,
      w: head.frame.w,
      h: m.siteHeadH,
    };
    if (head.frame.headOnly) column.push(node);
    else column.unshift(node);
  }
  columns.forEach((column, c) => (columns[c] = column.map((n, row) => ({ ...n, row }))));
}

/** The lines in drawing order: the segments' in their order, then the others in scenario order. */
function linesInOrder(arch: Architecture): Architecture["lines"] {
  const segmentOrder = new Map(arch.segments.map((s, i) => [s.id, i]));
  return arch.lines
    .map((l, i) => ({ l, i, s: segmentOrder.get(l.from) }))
    .sort((p, q) => {
      if (p.s !== undefined && q.s !== undefined) return p.s - q.s || p.i - q.i;
      if (p.s !== undefined) return -1;
      if (q.s !== undefined) return 1;
      return p.i - q.i;
    })
    .map((p) => p.l);
}

/**
 * The lines whose two ends are on the map. frames: the frames in a game
 * with sites, null without.
 */
function placeLines(
  arch: Architecture,
  nodes: readonly PlacedNode[],
  frames: readonly PlacedFrame[] | null,
  m: MapMetrics,
): PlacedLine[] {
  const byId = new Map(nodes.filter((n) => n.kind !== "site").map((n) => [n.id, n]));
  const fan = arch.segments.length >= 2;
  const trunkX = m.pad + m.nodeW + m.fanX;
  /** The nodes a fan already reached: its first line carries the arrow and the tag. */
  const fanned = new Set<string>();
  const lines: PlacedLine[] = [];
  for (const l of linesInOrder(arch)) {
    const a = byId.get(l.from);
    const b = byId.get(l.to);
    if (a === undefined || b === undefined) continue;
    const isFan = fan && a.kind === "segment";
    const marked = !isFan || !fanned.has(l.to);
    if (isFan) fanned.add(l.to);
    lines.push(placeLine(a, b, isFan, marked, frames, trunkX));
  }
  return lines;
}

/** One line from a to b, straight or fanned through the trunk at trunkX. */
function placeLine(
  a: PlacedNode,
  b: PlacedNode,
  isFan: boolean,
  marked: boolean,
  frames: readonly PlacedFrame[] | null,
  trunkX: number,
): PlacedLine {
  const x0 = a.x + a.w;
  const y0 = a.y + a.h / 2;
  const x1 = b.x;
  const y1 = b.y + b.h / 2;
  const tagX = frames === null ? undefined : tagXOf(a, b, isFan, frames, trunkX);
  return {
    from: a.id,
    to: b.id,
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
    ...(tagX === undefined ? {} : { tagX }),
  };
}

/**
 * With sites, the tag centres on the stretch outside every frame: from
 * the line's start (the trunk, with a fan) or its frame's right edge, to
 * the frame it enters. Undefined when the line enters no other frame.
 */
function tagXOf(
  a: PlacedNode,
  b: PlacedNode,
  isFan: boolean,
  frames: readonly PlacedFrame[],
  trunkX: number,
): number | undefined {
  /** The frame a box stands in. */
  const frameOfBox = (n: PlacedNode): PlacedFrame | undefined =>
    frames.find((f) => !f.headOnly && n.x >= f.x && n.x + n.w <= f.x + f.w);
  const into = frameOfBox(b);
  const from = a.kind === "segment" ? undefined : frameOfBox(a);
  if (into === undefined || from === into) return undefined;
  const start = from !== undefined ? from.x + from.w : isFan ? trunkX : a.x + a.w;
  return (start + into.x) / 2;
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
