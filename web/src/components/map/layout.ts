// The map's layout (screens/game, Map: Columns; v0.2 MS §9.1; v0.5 MS §25):
// the segments and the third parties in the first column, then the boxes,
// one column per call depth (forward calls only, so a cycle never moves a
// box), each column's stack centred on the drawing, or on its band row's.
// It reads the architecture alone (the segments, the third parties, the
// boxes, their sites, the lines and the calls the lanes' routes give) and
// the nodes' sizes, so the same architecture always draws the same map. It
// also holds the decorative dots' arithmetic (motion.md, Decorative Dots):
// their phase follows real time at a fixed tempo, never the game's speed.
// A line between columns not side by side passes a waypoint, an invisible
// slot, in each column it crosses (Map: Waypoints); a line whose calls only
// run back is an arc over the boxes (Map: Back line); one line is drawn per
// pair of nodes, with an arrow at each end when calls run both ways. With
// several segments calling a box, their lines fan in (Map: Fan-in;
// ui_common.css 5.3): each runs right to one shared trunk, the trunk's last
// stretch to the box, with one arrow and one tag; a segment absent from the
// player view is simply not laid out (Map: Segment appearing). In a game
// with sites (Map: Site frames; ui_common.css 5.4), each site, or the
// cloud, is a frame around its boxes' columns with its head band across its
// top; frames are packed into band rows, those of one row sharing one top
// edge; a frame's pad is added outside its columns on top of the column gap,
// and a site with no box is a head-only frame stacked under the last band
// row. A frame head is a node of its frame's first column, above its boxes;
// the cloud frame is none.
// @spec-link [[rule_inactive_segment]]

/** The architecture the map draws: what the player view gives of it. */
// @spec-link [[specification_ui_map_layout_inputs]]
export interface Architecture {
  readonly segments: readonly { readonly id: string }[];
  /** The third parties, in the view's order: nodes of the first column, under the segments. */
  readonly thirds?: readonly { readonly id: string }[];
  /** The boxes, in the engine's order, each with its site in a game with sites (null or absent: the cloud). */
  readonly boxes: readonly { readonly id: string; readonly site?: string | null }[];
  readonly lines: readonly { readonly from: string; readonly to: string }[];
  /**
   * The calls the lanes' routes make, a route step's `from` to its box: the
   * direction of a line, which the lines alone do not give.
   */
  readonly calls?: readonly { readonly from: string; readonly to: string }[];
  /** The player view's sites, in its order: none in a game without sites. */
  readonly sites?: readonly { readonly id: string }[];
}

/** The drawing's geometry, in its own units, from the --map-* tokens (those of the form drawn). */
export interface MapMetrics {
  /** --map-box-w: a segment's and a third party's width. */
  readonly nodeW: number;
  /** A box's width: --map-box-w, or --map-box-w-compact in the compact form. */
  readonly boxW: number;
  /** --map-col-gap, or --map-col-gap-compact. */
  readonly colGap: number;
  /** --map-row-gap: between the first column's nodes. */
  readonly rowGap: number;
  /** A box column's row gap: --map-row-gap, or --map-row-gap-compact. */
  readonly boxRowGap: number;
  /** --map-pad. */
  readonly pad: number;
  /** --map-col-gap-fan: the first box column's gap with a fan-in (the full form). */
  readonly colGapFan: number;
  /** --map-fan-x: how far right of the segment column a fanned line turns into the trunk. */
  readonly fanX: number;
  /** --map-site-pad: a site frame's inner padding, added outside its columns. */
  readonly sitePad: number;
  /** --map-site-head-h: a site frame's head band. */
  readonly siteHeadH: number;
  /** --map-site-gap: between two stacked frames. */
  readonly siteGap: number;
  /** --map-group-gap: between the last segment and the first third party. */
  readonly groupGap: number;
  /** --map-waypoint-h: the slot a line skipping columns takes in a column's stack. */
  readonly waypointH: number;
  /** --map-back-lift: how far a back line rises above the highest node it spans. */
  readonly backLift: number;
  /** --space-3: how far below a trunk's point a third party's line enters a box. */
  readonly entryDrop: number;
  /** The "not monitored" tag's width, as the layout reserves it on a run. */
  readonly tagW: number;
  /** The compact form: its fan-in gap is the column gap plus one fan step per entry line. */
  readonly compact: boolean;
}

/** A node's height, as drawn at rest (a box without its progress row). */
export interface NodeHeights {
  readonly segment: number;
  /** A third party's: a segment's without its local time. */
  readonly third: number;
  readonly box: number;
}

/** A map node: a segment, a third party, a box, or a site's frame head. */
export type NodeKind = "segment" | "third" | "box" | "site";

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
 * to the left edge's middle of the node it reaches (a back line: from the
 * caller's top edge to the callee's left edge). Its points are its corners,
 * through its waypoints; a fanned line's turn into the trunk and out along
 * its last stretch. Only a `marked` line draws the arrow and the "not
 * monitored" tag: every line, and one line per fan.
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
  /** Where the tag stands on the line, for a routed or a back line; absent: as tagX gives. */
  readonly tag?: Point;
  /** A back line, an arc: every call runs back to an earlier column (or the same). */
  readonly back?: true;
  /** Calls run both ways over it: an arrow at each end. */
  readonly both?: true;
  /** A call back, a circular dependency, runs over it: its tag carries "↺". */
  readonly cycle?: true;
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
  /** The third parties, under the segments in the first column: no node of the map's keys. */
  readonly thirds: readonly PlacedNode[];
  /**
   * The lines whose two ends are on the map: the segments' in their order,
   * the third parties', then the boxes' by their earlier end.
   */
  readonly lines: readonly PlacedLine[];
  /** The frames, drawn first: none in a game without sites. */
  readonly frames: readonly PlacedFrame[];
}

// --- Calls and depth ---------------------------------------------------------

type Kind = "segment" | "third" | "box";

/** What the architecture says of its calls: depths, and which calls run back. */
interface Calls {
  readonly kinds: ReadonlyMap<string, Kind>;
  /** Each distinct call, in the lines' order then the routes'. */
  readonly list: readonly { readonly from: string; readonly to: string; readonly back: boolean }[];
  /** The call depth: 0 outside, 1 and more for a box. */
  readonly depth: ReadonlyMap<string, number>;
}

/**
 * The calls between nodes on the map, the back calls among them (a call
 * that closes a circular dependency, found depth first from the outside
 * nodes, then the boxes, in the engine's order), and each node's depth:
 * one more than the deepest node calling it by a call that is not a back
 * call; a box nothing reaches is at depth 1.
 */
function callsOf(arch: Architecture): Calls {
  const kinds = new Map<string, Kind>();
  for (const s of arch.segments) kinds.set(s.id, "segment");
  for (const t of arch.thirds ?? []) kinds.set(t.id, "third");
  for (const b of arch.boxes) kinds.set(b.id, "box");
  const raw = distinctCalls([...arch.lines, ...(arch.calls ?? [])], kinds);
  const back = backCalls(raw, [...kinds.keys()]);
  const list = raw.map((c) => ({ ...c, back: back.has(`${c.from}>${c.to}`) }));
  return { kinds, list, depth: depths(list, kinds, arch.boxes.length) };
}

/** The calls whose callee is a box and whose caller is on the map, each once. */
function distinctCalls(
  all: readonly { readonly from: string; readonly to: string }[],
  kinds: ReadonlyMap<string, Kind>,
): { from: string; to: string }[] {
  const seen = new Set<string>();
  const out: { from: string; to: string }[] = [];
  for (const c of all) {
    const key = `${c.from}>${c.to}`;
    const usable = kinds.get(c.to) === "box" && kinds.has(c.from) && c.from !== c.to;
    if (!usable || seen.has(key)) continue;
    seen.add(key);
    out.push({ from: c.from, to: c.to });
  }
  return out;
}

/** The calls that close a cycle, found depth first from the nodes in order. */
function backCalls(
  calls: readonly { readonly from: string; readonly to: string }[],
  order: readonly string[],
): Set<string> {
  const adjacent = new Map<string, string[]>();
  for (const c of calls) adjacent.set(c.from, [...(adjacent.get(c.from) ?? []), c.to]);
  const state = new Map<string, 1 | 2>();
  const back = new Set<string>();
  const visit = (u: string): void => {
    state.set(u, 1);
    for (const v of adjacent.get(u) ?? []) {
      if (state.get(v) === 1) back.add(`${u}>${v}`);
      else if (!state.has(v)) visit(v);
    }
    state.set(u, 2);
  };
  for (const id of order) if (!state.has(id)) visit(id);
  return back;
}

/** Each node's depth by the calls that are not back calls: 0 outside, 1 and more for a box. */
function depths(
  list: readonly { readonly from: string; readonly to: string; readonly back: boolean }[],
  kinds: ReadonlyMap<string, Kind>,
  boxes: number,
): Map<string, number> {
  const depth = new Map<string, number>();
  for (const [id, kind] of kinds) depth.set(id, kind === "box" ? 1 : 0);
  for (let pass = 0; pass <= boxes; pass++) {
    let changed = false;
    for (const c of list.filter((x) => !x.back)) {
      const next = (depth.get(c.from) ?? 0) + 1;
      if (next > (depth.get(c.to) ?? 1)) {
        depth.set(c.to, next);
        changed = true;
      }
    }
    if (!changed) break;
  }
  return depth;
}

/**
 * The map's columns, as ids: the segments and the third parties first, then
 * the boxes by call depth (forward calls only), each column in the engine's
 * order. A box no call reaches takes the first box column.
 */
export function columnsOf(arch: Architecture): { kind: NodeKind; ids: string[] }[] {
  const { depth } = callsOf(arch);
  const columns: { kind: NodeKind; ids: string[] }[] = [];
  const outside = [...arch.segments, ...(arch.thirds ?? [])].map((n) => n.id);
  if (outside.length > 0) columns.push({ kind: "segment", ids: outside });
  const steps = [...new Set(arch.boxes.map((b) => depth.get(b.id) ?? 1))].sort((a, b) => a - b);
  for (const s of steps) {
    columns.push({
      kind: "box",
      ids: arch.boxes.filter((b) => (depth.get(b.id) ?? 1) === s).map((b) => b.id),
    });
  }
  return columns;
}

// --- One line per pair -------------------------------------------------------

/** A connection between two nodes: one line, whatever the number of calls over it. */
interface Pair {
  /** The earlier end, or for a back line the caller. */
  a: string;
  b: string;
  readonly index: number;
  fwd: boolean;
  rev: boolean;
  /** A call that closes a circular dependency runs over it. */
  cycle: boolean;
  /** Every call runs back to an earlier column or the same one: an arc. */
  back: boolean;
  both: boolean;
  /** Its earlier end is a segment or a third party. */
  entry: boolean;
  /** The columns it crosses without a box of its own: its waypoints. */
  waypoints: Item[];
}

/** A column's item: a box or a waypoint, in the order of the stack. */
interface Item {
  readonly id: string;
  readonly waypoint: boolean;
  readonly pair?: Pair;
  band: number;
  key: number;
  /** The engine's order: boxes before waypoints. */
  readonly ord: number;
}

function pairsOf(calls: Calls): Pair[] {
  const byKey = new Map<string, Pair>();
  const pairs: Pair[] = [];
  const col = (id: string) => calls.depth.get(id) ?? 0;
  for (const c of calls.list) {
    const forward = col(c.from) < col(c.to);
    const same = col(c.from) === col(c.to);
    const key = forward || same ? `${c.from}|${c.to}` : `${c.to}|${c.from}`;
    let p = byKey.get(key);
    if (p === undefined) {
      const [a, b] = forward || same ? [c.from, c.to] : [c.to, c.from];
      p = {
        a,
        b,
        index: pairs.length,
        fwd: false,
        rev: false,
        cycle: false,
        back: false,
        both: false,
        entry: false,
        waypoints: [],
      };
      byKey.set(key, p);
      pairs.push(p);
    }
    if (forward) p.fwd = true;
    else p.rev = true;
    if (c.back) p.cycle = true;
  }
  for (const p of pairs) {
    p.back = !p.fwd;
    p.both = p.fwd && p.rev;
    if (p.back && col(p.a) !== col(p.b)) [p.a, p.b] = [p.b, p.a];
    p.entry = calls.kinds.get(p.a) !== "box";
  }
  return pairs;
}

// --- Band rows and the order in a column ------------------------------------

/** A frame's span of columns, from its first box's to its last's. */
interface Span {
  readonly site: string | null;
  readonly first: number;
  readonly last: number;
  band: number;
}

/**
 * The frames' spans, packed into band rows: each site in the view's order,
 * the cloud last, goes into the first band row where no frame already
 * stands over a column it spans, else into a new row under the last.
 */
function spansOf(arch: Architecture, depth: ReadonlyMap<string, number>): Span[] {
  const known = new Set((arch.sites ?? []).map((s) => s.id));
  const siteOf = (b: { site?: string | null }): string | null =>
    b.site !== undefined && b.site !== null && known.has(b.site) ? b.site : null;
  const keys: (string | null)[] = [...(arch.sites ?? []).map((s) => s.id), null];
  const spans: Span[] = [];
  const rows: Span[][] = [];
  for (const key of keys) {
    const cols = arch.boxes.filter((b) => siteOf(b) === key).map((b) => depth.get(b.id) ?? 1);
    if (cols.length === 0) continue;
    const span: Span = { site: key, first: Math.min(...cols), last: Math.max(...cols), band: 0 };
    let r = rows.findIndex((row) => row.every((o) => o.last < span.first || o.first > span.last));
    if (r < 0) {
      r = rows.length;
      rows.push([]);
    }
    (rows[r] as Span[]).push(span);
    span.band = r;
    spans.push(span);
  }
  return spans;
}

/**
 * Each depth's items in order: by band row, then by the mean row of the
 * callers in the earlier columns, ties and boxes with no caller in the
 * engine's order; one pass, left to right. A waypoint takes the row and the
 * band row of its line's earlier end (the later end is not placed yet).
 */
function orderColumns(
  arch: Architecture,
  calls: Calls,
  pairs: readonly Pair[],
  spans: readonly Span[],
  maxDepth: number,
): Item[][] {
  const depth = (id: string) => calls.depth.get(id) ?? 0;
  const siteKey = new Map(arch.boxes.map((b) => [b.id, b.site ?? null]));
  const bandOfSite = (id: string): number => {
    const key = siteKey.get(id) ?? null;
    return spans.find((s) => s.site === key)?.band ?? spans.find((s) => s.site === null)?.band ?? 0;
  };
  const cols: Item[][] = Array.from({ length: maxDepth + 1 }, () => []);
  arch.boxes.forEach((b, i) => {
    cols[depth(b.id)]?.push({ id: b.id, waypoint: false, band: bandOfSite(b.id), key: 0, ord: i });
  });
  for (const p of pairs.filter((q) => !q.back)) {
    const earlier = calls.kinds.get(p.a) === "box" ? p.a : p.b;
    const band = spans.length === 0 ? 0 : bandOfSite(earlier);
    for (let c = depth(p.a) + 1; c < depth(p.b); c++) {
      const w: Item = {
        id: `wp:${p.index}:${c}`,
        waypoint: true,
        pair: p,
        band,
        key: 0,
        ord: arch.boxes.length + p.index,
      };
      p.waypoints.push(w);
      cols[c]?.push(w);
    }
  }
  sortColumns(cols, callersOf(pairs), arch, maxDepth);
  return cols;
}

/** Whose rows each box and waypoint stands behind: the earlier end of its line, or the waypoint before it. */
function callersOf(pairs: readonly Pair[]): Map<string, string[]> {
  const callers = new Map<string, string[]>();
  const add = (id: string, from: string) => callers.set(id, [...(callers.get(id) ?? []), from]);
  for (const p of pairs.filter((q) => !q.back)) {
    add(p.b, p.waypoints.at(-1)?.id ?? p.a);
    p.waypoints.forEach((w, k) => add(w.id, p.waypoints[k - 1]?.id ?? p.a));
  }
  return callers;
}

/** Sorts each column: band row, mean row of the callers, the engine's order; one pass, left to right. */
function sortColumns(
  cols: Item[][],
  callers: ReadonlyMap<string, readonly string[]>,
  arch: Architecture,
  maxDepth: number,
): void {
  const row = new Map<string, number>();
  [...arch.segments, ...(arch.thirds ?? [])].forEach((n, i) => row.set(n.id, i));
  for (let c = 1; c <= maxDepth; c++) {
    const col = cols[c] as Item[];
    for (const it of col) {
      const rows = (callers.get(it.id) ?? []).flatMap((x) => row.get(x) ?? []);
      it.key = rows.length === 0 ? 1e6 : rows.reduce((s, r) => s + r, 0) / rows.length;
    }
    col.sort((x, y) => x.band - y.band || x.key - y.key || x.ord - y.ord);
    col.forEach((it, k) => row.set(it.id, k));
  }
}

// --- Placement ----------------------------------------------------------------

/** The entry lines the first gap makes room for. */
interface Entries {
  /** The boxes two or more segments call: one trunk each, in the order of their column. */
  readonly trunks: readonly string[];
  /** Every other entry line: a segment's own, a third party's. */
  readonly own: number;
}

function entriesOf(pairs: readonly Pair[], calls: Calls): Entries {
  const bySegment = new Map<string, number>();
  const direct = pairs.filter((p) => p.entry && p.waypoints.length === 0);
  for (const p of direct) {
    if (calls.kinds.get(p.a) === "segment") bySegment.set(p.b, (bySegment.get(p.b) ?? 0) + 1);
  }
  const trunks = [...bySegment].filter(([, n]) => n > 1).map(([id]) => id);
  const own = pairs.filter(
    (p) =>
      p.entry &&
      !(trunks.includes(p.b) && calls.kinds.get(p.a) === "segment" && p.waypoints.length === 0),
  ).length;
  return { trunks, own };
}

/** The gap before the first box column. */
function firstGap(e: Entries, m: MapMetrics): number {
  if (m.compact) {
    if (e.trunks.length > 0) return m.colGap + (e.trunks.length + e.own) * m.fanX;
    return e.own > 1 ? m.colGap + e.own * m.fanX : m.colGap;
  }
  return e.trunks.length > 0 ? m.colGapFan + (e.trunks.length - 1) * m.fanX : m.colGap;
}

/** The stack's height: its items and the gaps between them. */
function stackHeight(items: readonly Item[], h: (it: Item) => number, gap: number): number {
  return items.reduce((s, it) => s + h(it), 0) + Math.max(0, items.length - 1) * gap;
}

/** Everything the layout places, before the lines run through it. */
interface Plan {
  readonly arch: Architecture;
  readonly calls: Calls;
  readonly pairs: readonly Pair[];
  readonly spans: readonly Span[];
  readonly cols: readonly (readonly Item[])[];
  readonly entries: Entries;
  readonly heights: NodeHeights;
  readonly m: MapMetrics;
  readonly hasOutside: boolean;
  readonly maxDepth: number;
  /** Each depth's left edge. */
  readonly xs: readonly number[];
  /** The last column's right edge, its frame's pad included. */
  readonly right: number;
}

/** Each depth's left edge, and the drawing's right edge before its pad. */
function across(
  spans: readonly Span[],
  entries: Entries,
  hasOutside: boolean,
  maxDepth: number,
  m: MapMetrics,
): { xs: number[]; right: number } {
  const firstDepth = hasOutside ? 0 : 1;
  const xs: number[] = [];
  const framed = (d: number) => spans.some((s) => s.first === d);
  const ends = (d: number) => spans.some((s) => s.last === d);
  const widthOf = (d: number) => (d === 0 ? m.nodeW : m.boxW);
  xs[firstDepth] = m.pad + (framed(firstDepth) ? m.sitePad : 0);
  for (let d = firstDepth + 1; d <= maxDepth; d++) {
    let gap = d === 1 ? firstGap(entries, m) : m.colGap;
    if (ends(d - 1)) gap += m.sitePad;
    if (framed(d)) gap += m.sitePad;
    xs[d] = (xs[d - 1] ?? 0) + widthOf(d - 1) + gap;
  }
  const last = Math.max(firstDepth, maxDepth);
  const hasColumns = hasOutside || maxDepth >= 1;
  const right = hasColumns
    ? (xs[last] ?? m.pad) + widthOf(last) + (ends(last) ? m.sitePad : 0)
    : m.pad;
  return { xs, right };
}

/** The nodes and frames at their places, and the waypoints' slots. */
interface Placement {
  readonly nodes: Map<string, PlacedNode>;
  readonly outside: PlacedNode[];
  readonly slotY: Map<string, number>;
  readonly frames: PlacedFrame[];
  readonly heads: { site: string; column: number; frame: PlacedFrame }[];
  readonly bottom: number;
}

/** The first column's nodes' heights: the segments, then the third parties after a group gap. */
function outsideHeight(p: Plan): number {
  const s = p.arch.segments.length;
  const t = p.arch.thirds?.length ?? 0;
  const { segment, third } = p.heights;
  const segs = s * segment + Math.max(0, s - 1) * p.m.rowGap;
  const thirds = t * third + Math.max(0, t - 1) * p.m.rowGap;
  return segs + (s > 0 && t > 0 ? p.m.groupGap : 0) + thirds;
}

/** Stacks the first column's nodes from `top`. */
function placeOutside(p: Plan, column: number, top: number): PlacedNode[] {
  const out: PlacedNode[] = [];
  let y = top;
  const put = (id: string, kind: "segment" | "third", h: number) => {
    out.push({ id, kind, column, row: out.length, x: p.xs[0] ?? p.m.pad, y, w: p.m.nodeW, h });
    y += h + p.m.rowGap;
  };
  for (const s of p.arch.segments) put(s.id, "segment", p.heights.segment);
  const thirds = p.arch.thirds ?? [];
  if (thirds.length > 0 && p.arch.segments.length > 0) y += p.m.groupGap - p.m.rowGap;
  for (const t of thirds) put(t.id, "third", p.heights.third);
  return out;
}

/**
 * Places the nodes, the waypoints' slots and the frames; `extra` moves
 * everything down (room for a back line above the highest node).
 */
function place(p: Plan, extra: number): Placement {
  const { m, spans } = p;
  const firstDepth = p.hasOutside ? 0 : 1;
  const bands = bandsOf(p, extra);
  const nodes = new Map<string, PlacedNode>();
  const slotY = new Map<string, number>();
  const itemH = (it: Item) => (it.waypoint ? m.waypointH : p.heights.box);
  for (let d = Math.max(1, firstDepth); d <= p.maxDepth; d++) {
    for (let r = 0; r < bands.inner.length; r++) {
      const items = bands.itemsOf(d, r);
      let y = (bands.contentTops[r] ?? 0) + ((bands.inner[r] ?? 0) - bands.stackOf(d, r)) / 2;
      for (const it of items) {
        if (it.waypoint) slotY.set(it.id, y + m.waypointH / 2);
        else nodes.set(it.id, boxAt(p, it.id, d - firstDepth, y));
        y += itemH(it) + m.boxRowGap;
      }
    }
  }
  const outside = placeOutside(p, 0, bands.outsideTop);
  const { frames, heads } = framesOf(p, bands);
  let bottom = Math.max(0, ...outside.map((n) => n.y + n.h), ...frames.map((f) => f.y + f.h));
  if (spans.length === 0) bottom = Math.max(bottom, m.pad + extra + (bands.inner[0] ?? 0));
  return { nodes, outside, slotY, frames, heads, bottom };
}

/** The frames of the spans, each across its columns on its band row, with the heads they carry. */
function framesOf(p: Plan, bands: Bands): Pick<Placement, "frames" | "heads"> {
  const { m } = p;
  const firstDepth = p.hasOutside ? 0 : 1;
  const frames: PlacedFrame[] = [];
  const heads: Placement["heads"] = [];
  for (const s of p.spans) {
    const x = (p.xs[s.first] ?? 0) - m.sitePad;
    const frame: PlacedFrame = {
      site: s.site,
      x,
      y: bands.tops[s.band] ?? 0,
      w: (p.xs[s.last] ?? 0) + m.boxW + m.sitePad - x,
      h: m.siteHeadH + 2 * m.sitePad + (bands.inner[s.band] ?? 0),
      headOnly: false,
    };
    frames.push(frame);
    if (s.site !== null) heads.push({ site: s.site, column: s.first - firstDepth, frame });
  }
  return { frames, heads };
}

/** A box placed at a column's x and a height. */
function boxAt(p: Plan, id: string, column: number, y: number): PlacedNode {
  const depth = column + (p.hasOutside ? 0 : 1);
  return { id, kind: "box", column, row: 0, x: p.xs[depth] ?? 0, y, w: p.m.boxW, h: p.heights.box };
}

/** The band rows' places: each frame's top, its content's top and height, and the first column's top. */
interface Bands {
  readonly tops: readonly number[];
  readonly contentTops: readonly number[];
  readonly inner: number[];
  readonly outsideTop: number;
  itemsOf(depth: number, band: number): Item[];
  stackOf(depth: number, band: number): number;
}

/**
 * The band rows, top to bottom (one row without sites, whose content is
 * the drawing's): each row as tall as its tallest column's stack; the first
 * column centred on the rows' content, never above the pad.
 */
function bandsOf(p: Plan, extra: number): Bands {
  const { m, spans } = p;
  const withSites = (p.arch.sites?.length ?? 0) > 0;
  const count = withSites ? Math.max(1, ...spans.map((s) => s.band + 1)) : 1;
  const itemH = (it: Item) => (it.waypoint ? m.waypointH : p.heights.box);
  const itemsOf = (d: number, r: number) =>
    (p.cols[d] ?? []).filter((it) => !withSites || it.band === r);
  const stackOf = (d: number, r: number) => stackHeight(itemsOf(d, r), itemH, m.boxRowGap);
  const inner = Array.from({ length: count }, (_, r) =>
    Math.max(0, ...Array.from({ length: p.maxDepth }, (__, i) => stackOf(i + 1, r))),
  );
  const colH = outsideHeight(p);
  if (!withSites) {
    const maxH = Math.max(colH, inner[0] ?? 0);
    return {
      tops: [],
      contentTops: [m.pad + extra],
      inner: [maxH],
      outsideTop: m.pad + extra + (maxH - colH) / 2,
      itemsOf,
      stackOf,
    };
  }
  const chrome = m.siteHeadH + m.sitePad;
  const rel: number[] = [];
  let t = m.pad;
  for (const h of inner) {
    rel.push(t);
    t += chrome + h + m.sitePad + m.siteGap;
  }
  const regionH = (rel.at(-1) ?? 0) + (inner.at(-1) ?? 0) - (rel[0] ?? 0);
  const dy = extra + Math.max(0, (colH - regionH) / 2 - chrome);
  const tops = rel.map((v) => v + dy);
  const contentTops = tops.map((v) => v + chrome);
  return {
    tops,
    contentTops,
    inner,
    outsideTop: (contentTops[0] ?? 0) + (regionH - colH) / 2,
    itemsOf,
    stackOf,
  };
}

/**
 * The sites with no box, head-only: under the last band row at the last
 * box column, or in a column of their own after the segments when no box is
 * drawn. Returns the new frames' heads and the lowest edge.
 */
function headOnlyFrames(
  p: Plan,
  placed: Placement,
  extra: number,
): { frames: PlacedFrame[]; heads: Placement["heads"]; bottom: number; newColumn: boolean } {
  const { m } = p;
  const framed = new Set(p.spans.map((s) => s.site));
  const frames: PlacedFrame[] = [];
  const heads: Placement["heads"] = [];
  const newColumn = p.maxDepth < 1;
  const column = newColumn ? (p.hasOutside ? 1 : 0) : p.maxDepth - (p.hasOutside ? 0 : 1);
  const x = newColumn
    ? p.hasOutside
      ? p.right + m.colGap
      : m.pad
    : (p.xs[p.maxDepth] ?? 0) - m.sitePad;
  let y = newColumn
    ? m.pad + extra
    : Math.max(0, ...placed.frames.map((f) => f.y + f.h)) + m.siteGap;
  let bottom = placed.bottom;
  for (const site of p.arch.sites ?? []) {
    if (framed.has(site.id)) continue;
    const frame: PlacedFrame = {
      site: site.id,
      x,
      y,
      w: m.boxW + 2 * m.sitePad,
      h: m.siteHeadH + m.sitePad,
      headOnly: true,
    };
    frames.push(frame);
    heads.push({ site: site.id, column, frame });
    bottom = Math.max(bottom, y + frame.h);
    y += frame.h + m.siteGap;
  }
  return { frames, heads, bottom, newColumn };
}

// --- Lines --------------------------------------------------------------------

/** What the routing reads: the plan and where everything stands. */
interface Ground {
  readonly p: Plan;
  readonly byId: ReadonlyMap<string, PlacedNode>;
  readonly slotY: ReadonlyMap<string, number>;
  readonly frames: readonly PlacedFrame[];
}

const depthOf = (g: Ground, id: string) => g.p.calls.depth.get(id) ?? 0;
const middle = (n: PlacedNode) => n.y + n.h / 2;

/** The box columns' highest edge for a back line over [lo, hi], with the frames over them. */
function highest(g: Ground, lo: number, hi: number): number {
  let top = Infinity;
  for (const [id, n] of g.byId) {
    const d = depthOf(g, id);
    if (n.kind === "box" && d >= lo && d <= hi) top = Math.min(top, n.y);
  }
  g.p.spans.forEach((s, i) => {
    const f = g.frames[i];
    if (f !== undefined && s.first <= hi && s.last >= lo) top = Math.min(top, f.y);
  });
  return top;
}

/** The back line's apex above the columns it spans. */
function arcTop(g: Ground, pair: Pair): number {
  const lo = Math.min(depthOf(g, pair.a), depthOf(g, pair.b));
  const hi = Math.max(depthOf(g, pair.a), depthOf(g, pair.b));
  return highest(g, lo, hi) - g.p.m.backLift;
}

/** A polyline with its collinear and repeated points taken out. */
function cleaned(pts: readonly Point[]): Point[] {
  const same = (a: number, b: number) => Math.abs(a - b) < 0.01;
  const out: Point[] = [];
  for (const q of pts) {
    const last = out.at(-1);
    if (last === undefined || !same(last.x, q.x) || !same(last.y, q.y)) out.push(q);
  }
  return out.filter((q, i) => {
    const a = out[i - 1];
    const b = out[i + 1];
    if (a === undefined || b === undefined) return true;
    return !((same(a.x, q.x) && same(q.x, b.x)) || (same(a.y, q.y) && same(q.y, b.y)));
  });
}

/** Whether a point is inside a frame (a head-only one holds no box). */
function inFrame(g: Ground, q: Point): boolean {
  return g.frames.some(
    (f) => !f.headOnly && q.x >= f.x && q.x <= f.x + f.w && q.y >= f.y && q.y <= f.y + f.h,
  );
}

/**
 * Where the tag stands: on the longest straight horizontal run of the line
 * outside every frame, centred on it; a line with no run as long as its tag
 * keeps it at its first run's middle (Map: Line, Tag place).
 */
function tagOn(g: Ground, pts: readonly Point[]): Point | undefined {
  const runs: { x0: number; x1: number; y: number }[] = [];
  for (let i = 1; i < pts.length; i++) {
    const a = pts[i - 1] as Point;
    const b = pts[i] as Point;
    if (Math.abs(a.y - b.y) < 0.01 && Math.abs(b.x - a.x) > 0.01) {
      runs.push({ x0: Math.min(a.x, b.x), x1: Math.max(a.x, b.x), y: a.y });
    }
  }
  const first = runs[0];
  if (first === undefined) return undefined;
  let best: { x0: number; x1: number; y: number } | undefined;
  for (const r of runs) {
    let pieces = [[r.x0, r.x1] as [number, number]];
    for (const f of g.frames) {
      if (f.headOnly || r.y < f.y || r.y > f.y + f.h) continue;
      pieces = pieces.flatMap(([a, b]): [number, number][] => {
        if (f.x + f.w <= a || f.x >= b) return [[a, b]];
        const out: [number, number][] = [];
        if (f.x > a) out.push([a, f.x]);
        if (f.x + f.w < b) out.push([f.x + f.w, b]);
        return out;
      });
    }
    for (const [a, b] of pieces) {
      if (best === undefined || b - a > best.x1 - best.x0) best = { x0: a, x1: b, y: r.y };
    }
  }
  if (best !== undefined && best.x1 - best.x0 >= g.p.m.tagW) {
    return { x: (best.x0 + best.x1) / 2, y: best.y };
  }
  return { x: (first.x0 + first.x1) / 2, y: first.y };
}

/** The frame a box stands in, from its place. */
function frameOfBox(g: Ground, n: PlacedNode): PlacedFrame | undefined {
  return g.frames.find(
    (f) =>
      !f.headOnly && n.x >= f.x && n.x + n.w <= f.x + f.w && n.y >= f.y && n.y + n.h <= f.y + f.h,
  );
}

/**
 * With sites, the tag of a straight or fanned line centres on the stretch
 * outside every frame: from the line's start (the trunk, with a fan) or its
 * frame's right edge, to the frame it enters. Undefined when the line
 * enters no other frame.
 */
function tagXOf(
  g: Ground,
  a: PlacedNode,
  b: PlacedNode,
  trunkX: number | null,
): number | undefined {
  const into = frameOfBox(g, b);
  const from = a.kind === "box" ? frameOfBox(g, a) : undefined;
  if (into === undefined || from === into) return undefined;
  const start = from !== undefined ? from.x + from.w : (trunkX ?? a.x + a.w);
  return (start + into.x) / 2;
}

/**
 * A back line, an arc: out of the caller's right edge, up in the gap after
 * its column, over the columns, down before the callee and into its left
 * edge. It leaves and enters --space-3 below the boxes' middles (the entry
 * 2 x --space-3 below when a third party's line shares the box's entry).
 */
function arcPoints(g: Ground, pair: Pair, shared: boolean): { pts: Point[]; tag: Point } {
  const a = g.byId.get(pair.a) as PlacedNode;
  const b = g.byId.get(pair.b) as PlacedNode;
  const { xs, m } = g.p;
  const db = depthOf(g, pair.b);
  const widthBefore = db - 1 === 0 ? m.nodeW : m.boxW;
  const gap =
    db - 1 >= (g.p.hasOutside ? 0 : 1) ? b.x - ((xs[db - 1] ?? 0) + widthBefore) : m.colGap;
  const top = arcTop(g, pair);
  const s3 = m.entryDrop;
  const aR = a.x + a.w;
  const da = depthOf(g, pair.a);
  const next = da < g.p.maxDepth ? xs[da + 1] : undefined;
  const gapAfter = next === undefined ? m.colGap : next - aR;
  const rx = aR + gapAfter / 2 + s3;
  const bx = b.x - gap / 2;
  const ay = middle(a) + s3;
  const by = middle(b) + (shared ? 2 * s3 : s3);
  return {
    pts: [
      { x: aR, y: ay },
      { x: rx, y: ay },
      { x: rx, y: top },
      { x: bx, y: top },
      { x: bx, y: by },
      { x: b.x, y: by },
    ],
    tag: { x: (rx + bx) / 2, y: top },
  };
}

/** The routing's state across the lines: the trunks' places and the own lines' counter. */
interface Fans {
  readonly trunks: readonly string[];
  readonly segRight: number;
  own: number;
  readonly reached: Set<string>;
}

/** The x of a segment's own turn into the gap: after the trunks, one fan step each. */
function ownTurn(g: Ground, fans: Fans, targetX: number): number {
  if (fans.trunks.length === 0 && !g.p.m.compact)
    return fans.segRight + (targetX - fans.segRight) / 2;
  return fans.segRight + g.p.m.fanX * (fans.trunks.length + 1 + fans.own++);
}

/** A line through its waypoints, turning in the gaps near the earlier end. */
function through(g: Ground, pair: Pair, fans: Fans, drop: number): Point[] {
  const { m, xs } = g.p;
  const a = g.byId.get(pair.a) as PlacedNode;
  const b = g.byId.get(pair.b) as PlacedNode;
  const pts: Point[] = [{ x: a.x + a.w, y: middle(a) }];
  pair.waypoints.forEach((w, k) => {
    const d = depthOf(g, pair.a) + 1 + k;
    const y = g.slotY.get(w.id) ?? middle(a);
    pts.push({ x: xs[d] ?? 0, y }, { x: (xs[d] ?? 0) + m.boxW, y });
  });
  pts.push({ x: b.x, y: middle(b) + drop });
  const full: Point[] = [pts[0] as Point];
  for (let i = 1; i < pts.length; i++) {
    const q = full[full.length - 1] as Point;
    const next = pts[i] as Point;
    if (i % 2 === 1 && Math.abs(q.y - next.y) > 0.5) {
      let tx = q.x + (inFrame(g, q) ? m.sitePad + m.fanX : m.fanX);
      if (i === 1 && pair.entry) tx = Math.min(ownTurn(g, fans, next.x), next.x - 1);
      else tx = Math.min(tx, (q.x + next.x) / 2);
      full.push({ x: tx, y: q.y }, { x: tx, y: next.y });
    }
    full.push(next);
  }
  return full;
}

/** A pair's line from its points: the extra fields say how it is drawn. */
function lineFrom(
  pair: Pair,
  pts: Point[],
  extra: Partial<PlacedLine>,
  fan = false,
  marked = true,
): PlacedLine {
  const first = pts[0] as Point;
  const last = pts[pts.length - 1] as Point;
  return {
    from: pair.a,
    to: pair.b,
    x0: first.x,
    y0: first.y,
    x1: last.x,
    y1: last.y,
    fan,
    marked,
    points: pts,
    ...(pair.both ? { both: true as const } : {}),
    ...(pair.cycle && (pair.back || pair.both) ? { cycle: true as const } : {}),
    ...extra,
  };
}

/** A segment's line into a box two or more segments call: through the box's trunk. */
function trunkLine(g: Ground, pair: Pair, fans: Fans): PlacedLine {
  const a = g.byId.get(pair.a) as PlacedNode;
  const b = g.byId.get(pair.b) as PlacedNode;
  const vx = fans.segRight + g.p.m.fanX * (fans.trunks.indexOf(pair.b) + 1);
  const pts = [
    { x: a.x + a.w, y: middle(a) },
    { x: vx, y: middle(a) },
    { x: vx, y: middle(b) },
    { x: b.x, y: middle(b) },
  ];
  const marked = !fans.reached.has(pair.b);
  fans.reached.add(pair.b);
  const tagX = g.frames.length > 0 ? tagXOf(g, a, b, vx) : undefined;
  return lineFrom(pair, pts, tagX === undefined ? {} : { tagX }, true, marked);
}

/** One pair's line, placed. */
function lineOf(g: Ground, pair: Pair, fans: Fans): PlacedLine {
  if (pair.back) {
    const sharedEntry = g.p.pairs.some(
      (q) =>
        !q.back &&
        q.b === pair.b &&
        q.entry &&
        g.p.calls.kinds.get(q.a) !== "segment" &&
        fans.trunks.includes(q.b),
    );
    const arc = arcPoints(g, pair, sharedEntry);
    return lineFrom(pair, arc.pts, { tag: arc.tag, back: true });
  }
  const isSegment = g.p.calls.kinds.get(pair.a) === "segment";
  if (isSegment && pair.waypoints.length === 0 && fans.trunks.includes(pair.b)) {
    return trunkLine(g, pair, fans);
  }
  const shared = pair.entry && !isSegment && fans.trunks.includes(pair.b);
  const pts = cleaned(through(g, pair, fans, shared ? g.p.m.entryDrop : 0));
  if (pair.waypoints.length > 0 || pts.length > 2) {
    const tag = tagOn(g, pts);
    return lineFrom(pair, pts, tag === undefined ? {} : { tag });
  }
  const a = g.byId.get(pair.a) as PlacedNode;
  const b = g.byId.get(pair.b) as PlacedNode;
  const tagX = g.frames.length > 0 ? tagXOf(g, a, b, null) : undefined;
  return lineFrom(pair, pts, tagX === undefined ? {} : { tagX });
}

/**
 * The lines in the order the description reads them: the segments', then
 * the third parties', then the boxes' by their earlier end.
 */
function inOrder(g: Ground, pairs: readonly Pair[]): Pair[] {
  const order = new Map<string, number>();
  [...g.p.arch.segments, ...(g.p.arch.thirds ?? [])].forEach((n, i) => order.set(n.id, i));
  const earlier = (q: Pair) => g.byId.get(q.back ? q.b : q.a) as PlacedNode;
  return [...pairs].sort((p, q) => {
    const op = p.entry ? (order.get(p.a) ?? 0) : Infinity;
    const oq = q.entry ? (order.get(q.a) ?? 0) : Infinity;
    if (op !== oq) return op < oq ? -1 : 1;
    if (!p.entry) {
      const a = earlier(p);
      const b = earlier(q);
      return a.column - b.column || a.y - b.y || p.index - q.index;
    }
    return p.index - q.index;
  });
}

function placeLines(g: Ground): PlacedLine[] {
  const { p } = g;
  const trunks = p.entries.trunks
    .map((id) => g.byId.get(id))
    .filter((n): n is PlacedNode => n !== undefined)
    .sort((x, y) => x.y - y.y)
    .map((n) => n.id);
  const fans: Fans = {
    trunks,
    segRight: (p.xs[0] ?? p.m.pad) + p.m.nodeW,
    own: 0,
    reached: new Set(),
  };
  return inOrder(g, p.pairs)
    .filter((q) => g.byId.has(q.a) && g.byId.has(q.b))
    .map((q) => lineOf(g, q, fans));
}

// --- The layout ---------------------------------------------------------------

/** layOut places the architecture's nodes, lines and, in a game with sites, frames on the drawing. */
// @spec-link [[rule_map_laid_out_from_architecture]]
// @spec-link [[specification_ui_map_layout_inputs]]
export function layOut(arch: Architecture, heights: NodeHeights, m: MapMetrics): MapLayout {
  const calls = callsOf(arch);
  const pairs = pairsOf(calls);
  const maxDepth = Math.max(0, ...arch.boxes.map((b) => calls.depth.get(b.id) ?? 1));
  const spans = (arch.sites?.length ?? 0) > 0 ? spansOf(arch, calls.depth) : [];
  const cols = orderColumns(arch, calls, pairs, spans, maxDepth);
  const entries = entriesOf(pairs, calls);
  const hasOutside = arch.segments.length + (arch.thirds?.length ?? 0) > 0;
  const { xs, right } = across(spans, entries, hasOutside, maxDepth, m);
  const plan: Plan = {
    arch,
    calls,
    pairs,
    spans,
    cols,
    entries,
    heights,
    m,
    hasOutside,
    maxDepth,
    xs,
    right,
  };
  const ground = (pl: Placement, frames: PlacedFrame[]): Ground => ({
    p: plan,
    byId: new Map([...pl.outside, ...pl.nodes.values()].map((n) => [n.id, n])),
    slotY: pl.slotY,
    frames,
  });
  // A back line rises above the highest node it spans: make room above it.
  let placed = place(plan, 0);
  const top = Math.min(
    Infinity,
    ...pairs.filter((q) => q.back).map((q) => arcTop(ground(placed, placed.frames), q)),
  );
  if (top < m.pad) placed = place(plan, m.pad - top);
  const only = headOnlyFrames(plan, placed, top < m.pad ? m.pad - top : 0);
  const frames = [...placed.frames, ...only.frames];
  const columns = columnsOf2(plan, placed, [...placed.heads, ...only.heads], only.newColumn, m);
  const nodes = columns.flat();
  const lines = placeLines(ground(placed, frames));
  const reach = Math.max(
    0,
    ...lines.filter((x) => x.back === true).flatMap((x) => x.points.map((q) => q.x)),
  );
  const width = Math.max(
    hasOutside || maxDepth >= 1 ? right + m.pad : 2 * m.pad,
    ...frames.map((f) => f.x + f.w + m.pad),
    reach > 0 ? reach + m.pad : 0,
  );
  const thirds = placed.outside.filter((n) => n.kind === "third");
  return { width, height: only.bottom + m.pad, nodes, columns, thirds, lines, frames };
}

/** The columns' nodes: each frame head joins its first column, in place, and the rows are numbered. */
function columnsOf2(
  plan: Plan,
  placed: Placement,
  heads: Placement["heads"],
  newColumn: boolean,
  m: MapMetrics,
): PlacedNode[][] {
  const firstDepth = plan.hasOutside ? 0 : 1;
  const columns: PlacedNode[][] = [];
  if (plan.hasOutside) columns.push(placed.outside.filter((n) => n.kind === "segment"));
  for (let d = Math.max(1, firstDepth); d <= plan.maxDepth; d++) {
    const ids = (plan.cols[d] ?? []).filter((it) => !it.waypoint).map((it) => it.id);
    columns.push(ids.flatMap((id) => placed.nodes.get(id) ?? []));
  }
  if (newColumn) columns.push([]);
  for (const head of heads) {
    const column = columns[head.column];
    if (column === undefined) continue;
    column.push({
      id: head.site,
      kind: "site",
      column: head.column,
      row: 0,
      x: head.frame.x,
      y: head.frame.y,
      w: head.frame.w,
      h: m.siteHeadH,
    });
  }
  return columns.map((column, c) =>
    column
      .map((n, i) => ({ n, i }))
      .sort((p, q) => p.n.y - q.n.y || p.i - q.i)
      .map(({ n }, row) => ({ ...n, column: c, row })),
  );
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
// @spec-link [[rule_dots_decorative_until_monitored]]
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

/** A drawn line's shape: where it stops short of its arrows, and the arrows' directions. */
export interface LineShape {
  readonly drawn: Point[];
  readonly length: number;
  readonly start: Point;
  readonly startBase: Point;
  readonly end: Point;
  readonly base: Point;
  /** The last stretch's two ends: where the tag stands by default. */
  readonly last: readonly [Point, Point];
}

const origin: Point = { x: 0, y: 0 };

/**
 * A line's shape: it stops at its end arrow's base, and, used both ways,
 * at its start arrow's base too.
 */
export function lineShape(points: readonly Point[], arrow: number, both: boolean): LineShape {
  let drawn = shortened(points, arrow);
  if (both) drawn = shortened([...drawn].reverse(), arrow).reverse();
  const start = points[0] ?? origin;
  const end = points[points.length - 1] ?? origin;
  const base = drawn[drawn.length - 1] ?? end;
  return {
    drawn,
    length: pathLength(drawn),
    start,
    startBase: drawn[0] ?? start,
    end,
    base,
    last: [drawn[drawn.length - 2] ?? base, base],
  };
}

/** An arrow's triangle: its tip, its base's middle, and half its base's width. */
export function arrowPath(tip: Point, base: Point, half: number): string {
  const dx = tip.x - base.x;
  const dy = tip.y - base.y;
  const len = Math.hypot(dx, dy) || 1;
  const ux = dx / len;
  const uy = dy / len;
  return `M${tip.x} ${tip.y}L${base.x - uy * half} ${base.y + ux * half}L${base.x + uy * half} ${base.y - ux * half}Z`;
}

/** The point on a stretch a tag stands at: its midpoint, or at x along it. */
export function tagPoint(a: Point, b: Point, x: number | undefined): Point {
  if (x === undefined || b.x === a.x) return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
  return { x, y: a.y + ((b.y - a.y) * (x - a.x)) / (b.x - a.x) };
}

/** The polyline's path, its corners rounded by the radius (a fan's trunk keeps its square ones). */
export function roundedPath(pts: readonly Point[], radius: number): string {
  let d = `M${pts[0]?.x ?? 0} ${pts[0]?.y ?? 0}`;
  for (let i = 1; i < pts.length - 1; i++) {
    const p = pts[i] as Point;
    const a = pts[i - 1] as Point;
    const b = pts[i + 1] as Point;
    const la = Math.hypot(p.x - a.x, p.y - a.y);
    const lb = Math.hypot(b.x - p.x, b.y - p.y);
    const r = Math.min(radius, la / 2, lb / 2);
    if (r < 0.5) {
      d += `L${p.x} ${p.y}`;
      continue;
    }
    d += `L${p.x - ((p.x - a.x) / la) * r} ${p.y - ((p.y - a.y) / la) * r}`;
    d += `Q${p.x} ${p.y} ${p.x + ((b.x - p.x) / lb) * r} ${p.y + ((b.y - p.y) / lb) * r}`;
  }
  const last = pts[pts.length - 1];
  return pts.length < 2 || last === undefined ? d : `${d}L${last.x} ${last.y}`;
}

/**
 * The dots on a line: from its start at the phase, and, used both ways, a
 * second train from its end half a gap along; a fanned line's counted back
 * from its end.
 */
export function dotsOn(
  shape: LineShape,
  gap: number,
  phase: number,
  fan: boolean,
  both: boolean,
): Point[] {
  const at = fan ? dotDistancesToEnd : dotDistances;
  const forward = at(shape.length, gap, phase).map((d) => pointAt(shape.drawn, d));
  if (!both || gap <= 0) return forward;
  const second = at(shape.length, gap, (phase + gap / 2) % gap);
  return [...forward, ...second.map((d) => pointAt(shape.drawn, shape.length - d))];
}

/**
 * How far the scroller moves to bring a box into view with the least
 * movement (screens/game, Map: Fit, Into view): none for an edge already
 * inside; the box's edge, with a margin, otherwise.
 */
export function scrollBy(
  view: { left: number; right: number; top: number; bottom: number },
  box: { left: number; right: number; top: number; bottom: number },
  margin: number,
): { dx: number; dy: number } {
  const along = (lo: number, hi: number, boxLo: number, boxHi: number): number => {
    if (boxLo < lo) return boxLo - lo - margin;
    if (boxHi > hi) return boxHi - hi + margin;
    return 0;
  };
  return {
    dx: along(view.left, view.right, box.left, box.right),
    dy: along(view.top, view.bottom, box.top, box.bottom),
  };
}

/** The box form the fit chooses: full when it fits at the minimum scale or above, else compact. */
export function fitForm(
  full: { width: number; height: number },
  room: { width: number; height: number },
  min: number,
): "full" | "compact" {
  if (room.width === 0 || full.width <= 0 || full.height <= 0) return "full";
  return Math.min(room.width / full.width, room.height / full.height) >= min ? "full" : "compact";
}
