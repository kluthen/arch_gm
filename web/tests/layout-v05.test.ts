// The map's layout for any number of boxes (screens/game, Map: Columns,
// Waypoints, Third party, Back line, Band rows, Compact form; v0.5 MS §25):
// a box's column is its call depth, forward calls only, read from the
// lines and the lanes' routes; third parties stand under the segments;
// a line skipping columns passes a waypoint in each; a line whose calls
// only run back is an arc; sites are packed into band rows; the same
// inputs always give the same coordinates.
import { describe, expect, it } from "vitest";
import {
  arrowPath,
  columnsOf,
  dotsOn,
  fitForm,
  layOut,
  lineShape,
  roundedPath,
  scrollBy,
  tagPoint,
  type Architecture,
  type MapLayout,
  type PlacedFrame,
  type PlacedNode,
} from "../src/components/map/layout";
import { uiMoreBoxes } from "./ui-more-boxes";

const metrics = {
  nodeW: 208,
  boxW: 208,
  colGap: 120,
  rowGap: 32,
  boxRowGap: 32,
  pad: 48,
  colGapFan: 168,
  fanX: 16,
  sitePad: 16,
  siteHeadH: 80,
  siteGap: 24,
  groupGap: 64,
  waypointH: 8,
  backLift: 48,
  entryDrop: 12,
  tagW: 100,
  compact: false,
};
const heights = { segment: 90, third: 70, box: 130 };

function node(l: MapLayout, id: string): PlacedNode {
  const n = l.nodes.find((x) => x.id === id) ?? l.thirds.find((x) => x.id === id);
  expect(n).toBeDefined();
  return n as PlacedNode;
}

function frame(l: MapLayout, site: string | null): PlacedFrame {
  const f = l.frames.find((x) => x.site === site);
  expect(f).toBeDefined();
  return f as PlacedFrame;
}

/** Whether a node stands wholly inside a frame. */
function inside(n: PlacedNode, f: PlacedFrame): boolean {
  return n.y > f.y && n.y + n.h < f.y + f.h && n.x > f.x && n.x + n.w < f.x + f.w;
}

/** Whether a polyline passes through a node's rectangle. */
function crosses(pts: readonly { x: number; y: number }[], n: PlacedNode): boolean {
  return pts.slice(1).some((b, i) => {
    const a = pts[i] as { x: number; y: number };
    return (
      Math.max(a.x, b.x) > n.x &&
      Math.min(a.x, b.x) < n.x + n.w &&
      Math.max(a.y, b.y) > n.y &&
      Math.min(a.y, b.y) < n.y + n.h
    );
  });
}

/** ui-more-boxes' architecture, as MapView gives it: its lines and its lanes' calls. */
function sixBoxes(sites = true): Architecture {
  const lines = [
    ["bakeries", "api-gateway-1"],
    ["bakeries", "assets-1"],
    ["firms", "api-gateway-1"],
    ["payment-provider", "api-gateway-1"],
    ["api-gateway-1", "service-a-1"],
    ["api-gateway-1", "service-b-1"],
    ["api-gateway-1", "service-c-1"],
    ["api-gateway-1", "db-auth-1"],
    ["service-a-1", "db-auth-1"],
    ["service-b-1", "db-main-1"],
    ["service-c-1", "db-main-1"],
    ["service-b-1", "nas-1"],
  ].map(([from, to]) => ({ from: from as string, to: to as string }));
  const calls = uiMoreBoxes.lanes.flatMap((lane) =>
    lane.route.flatMap((s) => (s.from === undefined ? [] : [{ from: s.from, to: s.box }])),
  );
  return {
    segments: [{ id: "bakeries" }, { id: "firms" }],
    thirds: uiMoreBoxes.third_parties.map((t) => ({ id: t.id })),
    boxes: uiMoreBoxes.boxes.map((b) => ({
      id: b.id,
      site: sites && b.id === "nas-1" ? "office" : null,
    })),
    lines,
    calls,
    ...(sites ? { sites: [{ id: "office" }] } : {}),
  };
}

describe("columns by call depth", () => {
  // @test-link [[rule_map_laid_out_from_architecture]]
  it("puts each box one column after the deepest box that calls it", () => {
    const cols = columnsOf(sixBoxes(false)).map((c) => c.ids);
    expect(cols).toEqual([
      ["bakeries", "firms", "payment-provider"],
      ["api-gateway-1", "assets-1"],
      ["service-a-1", "service-b-1", "service-c-1"],
      ["db-main-1", "db-auth-1", "nas-1"],
    ]);
  });

  it("never lets a cycle move a box: a back call does not count", () => {
    const loop: Architecture = {
      segments: [{ id: "s" }],
      boxes: [{ id: "a" }, { id: "b" }, { id: "c" }],
      lines: [
        { from: "s", to: "a" },
        { from: "a", to: "b" },
        { from: "b", to: "c" },
        { from: "c", to: "a" },
      ],
    };
    expect(columnsOf(loop).map((c) => c.ids)).toEqual([["s"], ["a"], ["b"], ["c"]]);
  });

  it("stands a box only a workload starts at, or nothing uses, in the first box column", () => {
    const arch: Architecture = {
      segments: [{ id: "s" }],
      boxes: [{ id: "app" }, { id: "batch-target" }, { id: "idle" }],
      lines: [{ from: "s", to: "app" }],
    };
    expect(columnsOf(arch).map((c) => c.ids)).toEqual([["s"], ["app", "batch-target", "idle"]]);
  });

  it("reads the direction of a line from the lanes' routes", () => {
    // The lines alone give a -> b; a route calls b -> a too: one line, used both ways.
    const arch: Architecture = {
      segments: [{ id: "s" }],
      boxes: [{ id: "a" }, { id: "b" }],
      lines: [
        { from: "s", to: "a" },
        { from: "a", to: "b" },
      ],
      calls: [{ from: "b", to: "a" }],
    };
    const l = layOut(arch, heights, metrics);
    const between = l.lines.filter((x) => x.from === "a" && x.to === "b");
    expect(between).toHaveLength(1);
    expect(between[0]?.both).toBe(true);
    expect(between[0]?.cycle).toBe(true);
  });
});

describe("the six-box map", () => {
  // @test-link [[rule_map_laid_out_from_architecture]]
  // @test-link [[specification_ui_map_layout_inputs]]
  it("draws the same map for the same inputs", () => {
    expect(layOut(sixBoxes(), heights, metrics)).toEqual(
      layOut(structuredClone(sixBoxes()), heights, metrics),
    );
  });

  it("stacks the third party under the segments, a group gap below the last", () => {
    const l = layOut(sixBoxes(false), heights, metrics);
    const firms = node(l, "firms");
    const third = node(l, "payment-provider");
    expect(third.x).toBe(firms.x);
    expect(third.y).toBe(firms.y + firms.h + metrics.groupGap);
    expect(third.h).toBe(heights.third);
    // Not a node of the map's keys.
    expect(l.nodes.some((n) => n.id === "payment-provider")).toBe(false);
  });

  it("centres each column on the drawing and orders a column by its callers' mean row", () => {
    const l = layOut(sixBoxes(false), heights, metrics);
    expect(l.columns.map((c) => c.map((n) => n.id))).toEqual([
      ["bakeries", "firms"],
      ["assets-1", "api-gateway-1"],
      ["service-a-1", "service-b-1", "service-c-1"],
      // The NAS is called by Invoices alone (row 1); the two databases by rows 1.5 each, in the engine's order.
      ["nas-1", "db-main-1", "db-auth-1"],
    ]);
  });

  it("draws one line from the third party into the gateway, entering below the trunk's point", () => {
    const l = layOut(sixBoxes(false), heights, metrics);
    const gateway = node(l, "api-gateway-1");
    const trunk = l.lines.find((x) => x.from === "bakeries" && x.to === "api-gateway-1");
    const third = l.lines.find((x) => x.from === "payment-provider");
    expect(trunk?.fan).toBe(true);
    expect(third?.fan).toBe(false);
    expect(third?.marked).toBe(true);
    expect(third?.y1).toBe(gateway.y + gateway.h / 2 + metrics.entryDrop);
    expect(trunk?.y1).toBe(gateway.y + gateway.h / 2);
  });

  it("makes a line skipping a column pass a waypoint, so it crosses no node", () => {
    const l = layOut(sixBoxes(false), heights, metrics);
    const skip = l.lines.find((x) => x.from === "api-gateway-1" && x.to === "db-auth-1");
    expect(skip).toBeDefined();
    const services = ["service-a-1", "service-b-1", "service-c-1"].map((id) => node(l, id));
    for (const n of services) expect(crosses(skip?.points ?? [], n)).toBe(false);
    expect(skip?.tag).toBeDefined();
  });

  // @test-link [[specification_ui_map_layout_inputs]]
  it("packs the office and the cloud into two band rows, each frame one rectangle", () => {
    const l = layOut(sixBoxes(), heights, metrics);
    const office = frame(l, "office");
    const cloud = frame(l, null);
    // The cloud spans columns the office spans: another band row, under the first.
    expect(cloud.y - (office.y + office.h)).toBe(metrics.siteGap);
    expect(inside(node(l, "nas-1"), office)).toBe(true);
    for (const id of ["db-main-1", "db-auth-1", "api-gateway-1"]) {
      expect(inside(node(l, id), cloud)).toBe(true);
    }
    expect(l.height).toBeGreaterThanOrEqual(cloud.y + cloud.h + metrics.pad);
  });

  it("puts two sites side by side in one band row when they span apart", () => {
    const arch: Architecture = {
      segments: [{ id: "s" }],
      boxes: [
        { id: "app", site: "office" },
        { id: "mid", site: "office" },
        { id: "db", site: "colo" },
      ],
      lines: [
        { from: "s", to: "app" },
        { from: "app", to: "mid" },
        { from: "mid", to: "db" },
      ],
      sites: [{ id: "office" }, { id: "colo" }],
    };
    const l = layOut(arch, heights, metrics);
    const [office, colo] = l.frames;
    expect(office?.y).toBe(colo?.y);
    expect((colo?.x ?? 0) - ((office?.x ?? 0) + (office?.w ?? 0))).toBe(metrics.colGap);
  });
});

describe("back lines", () => {
  // s -> a -> b -> c, and c calls back to a.
  const loop: Architecture = {
    segments: [{ id: "s" }],
    boxes: [{ id: "a" }, { id: "b" }, { id: "c" }],
    lines: [
      { from: "s", to: "a" },
      { from: "a", to: "b" },
      { from: "b", to: "c" },
      { from: "c", to: "a" },
    ],
  };

  it("draws a line whose every call runs back as an arc over the columns it spans", () => {
    const l = layOut(loop, heights, metrics);
    const arc = l.lines.find((x) => x.back === true);
    expect(arc?.from).toBe("c");
    expect(arc?.to).toBe("a");
    const pts = arc?.points ?? [];
    const c = node(l, "c");
    const a = node(l, "a");
    // Leaves the caller's right edge --space-3 below its middle, rises in the gap after
    // its column, runs over every node it spans, comes down before the callee and enters
    // its left edge --space-3 below its middle.
    const s3 = metrics.entryDrop;
    const gapAfter = metrics.colGap;
    const rx = c.x + c.w + gapAfter / 2 + s3;
    const apex = pts[2]?.y ?? 0;
    expect(pts[0]).toEqual({ x: c.x + c.w, y: c.y + c.h / 2 + s3 });
    expect(pts[1]).toEqual({ x: rx, y: c.y + c.h / 2 + s3 });
    expect(pts[2]).toEqual({ x: rx, y: apex });
    for (const id of ["a", "b", "c"])
      expect(apex).toBeLessThanOrEqual(node(l, id).y - metrics.backLift);
    expect(pts[3]).toEqual({ x: a.x - metrics.colGap / 2, y: apex });
    expect(pts[4]).toEqual({ x: a.x - metrics.colGap / 2, y: a.y + a.h / 2 + s3 });
    expect(pts.at(-1)).toEqual({ x: a.x, y: a.y + a.h / 2 + s3 });
    expect(pts).toHaveLength(6);
    expect(apex).toBeGreaterThanOrEqual(metrics.pad);
    expect(arc?.tag).toEqual({ x: (rx + (a.x - metrics.colGap / 2)) / 2, y: apex });
    // No point of the line is inside a box.
    for (const q of pts)
      for (const id of ["a", "b", "c"]) {
        const n = node(l, id);
        const inside = q.x > n.x && q.x < n.x + n.w && q.y > n.y && q.y < n.y + n.h;
        expect(inside).toBe(false);
      }
    // The drawing is wide enough: --map-pad past the line's right turn.
    expect(l.width).toBeGreaterThanOrEqual(rx + metrics.pad);
    // The forward lines are drawn as any, and no second line for the pair.
    expect(l.lines).toHaveLength(4);
  });

  const withBack = (from: string, to: string) => {
    const arch = sixBoxes(false);
    const back = { from, to };
    const l = layOut(
      { ...arch, lines: [...arch.lines, back], calls: [...(arch.calls ?? []), back] },
      heights,
      metrics,
    );
    const arc = l.lines.find((x) => x.back === true);
    expect(arc?.from).toBe(from);
    return { l, points: arc?.points ?? [] };
  };

  it("leaves a middle column's box into the gap after its column, not the last one's colGap", () => {
    const chain: Architecture = {
      segments: [{ id: "s" }],
      boxes: [{ id: "a" }, { id: "b" }, { id: "c" }, { id: "d" }],
      lines: [
        { from: "s", to: "a" },
        { from: "a", to: "b" },
        { from: "b", to: "c" },
        { from: "c", to: "d" },
        { from: "c", to: "a" },
      ],
    };
    const l = layOut(chain, heights, metrics);
    const arc = l.lines.find((x) => x.back === true);
    const c = node(l, "c");
    const d = node(l, "d");
    const s3 = metrics.entryDrop;
    expect(arc?.from).toBe("c");
    expect(arc?.points[0]).toEqual({ x: c.x + c.w, y: c.y + c.h / 2 + s3 });
    expect(arc?.points[1]?.x).toBe(c.x + c.w + (d.x - (c.x + c.w)) / 2 + s3);
  });

  it("enters a gateway the third party also enters 2 x --space-3 below its middle", () => {
    const { l, points } = withBack("db-main-1", "api-gateway-1");
    const gateway = node(l, "api-gateway-1");
    expect(points.at(-1)).toEqual({
      x: gateway.x,
      y: gateway.y + gateway.h / 2 + 2 * metrics.entryDrop,
    });
  });

  it("moves no box for a cycle: the same boxes in the same columns with and without it", () => {
    const without: Architecture = { ...loop, lines: loop.lines.slice(0, 3) };
    const ids = (l: MapLayout) => l.columns.map((c) => c.map((n) => n.id));
    expect(ids(layOut(loop, heights, metrics))).toEqual(ids(layOut(without, heights, metrics)));
  });
});

describe("the compact form", () => {
  it("narrows the box columns and their gaps, the segments keeping their width", () => {
    const compact = {
      ...metrics,
      boxW: 152,
      colGap: 56,
      boxRowGap: 12,
      compact: true,
    };
    const full = layOut(sixBoxes(false), heights, metrics);
    const small = layOut(sixBoxes(false), { ...heights, box: 100 }, compact);
    expect(small.width).toBeLessThan(full.width);
    expect(node(small, "bakeries").w).toBe(metrics.nodeW);
    expect(node(small, "service-a-1").w).toBe(152);
    // Before the first box column: the compact gap plus a fan step per trunk and own line.
    const segRight = metrics.pad + metrics.nodeW;
    expect(node(small, "api-gateway-1").x - segRight).toBe(56 + (1 + 2) * metrics.fanX);
  });
});

describe("a line's drawing", () => {
  const route = [
    { x: 0, y: 0 },
    { x: 40, y: 0 },
    { x: 40, y: 40 },
    { x: 100, y: 40 },
  ];

  it("rounds the turns of a routed line by the radius, and keeps a fan's square", () => {
    expect(roundedPath(route, 8)).toBe("M0 0L32 0Q40 0 40 8L40 32Q40 40 48 40L100 40");
    expect(roundedPath(route, 0)).toBe("M0 0L40 0L40 40L100 40");
  });

  it("stops short of the arrow at its end, and of a second one when used both ways", () => {
    const one = lineShape(route, 8, false);
    expect(one.drawn[0]).toEqual({ x: 0, y: 0 });
    expect(one.base).toEqual({ x: 92, y: 40 });
    const both = lineShape(route, 8, true);
    expect(both.startBase).toEqual({ x: 8, y: 0 });
    expect(both.length).toBe(one.length - 8);
    expect(arrowPath(one.end, one.base, 4)).toBe("M100 40L92 44L92 36Z");
  });

  it("stands the tag at the stretch's midpoint, or at an x along it", () => {
    expect(tagPoint({ x: 0, y: 0 }, { x: 100, y: 0 }, undefined)).toEqual({ x: 50, y: 0 });
    expect(tagPoint({ x: 0, y: 0 }, { x: 100, y: 50 }, 20)).toEqual({ x: 20, y: 10 });
  });

  it("puts a second train of dots on a line used both ways, half a gap along from its end", () => {
    const shape = lineShape(
      [
        { x: 0, y: 0 },
        { x: 100, y: 0 },
      ],
      0,
      true,
    );
    expect(dotsOn(shape, 40, 10, false, false).map((p) => p.x)).toEqual([10, 50, 90]);
    expect(dotsOn(shape, 40, 10, false, true).map((p) => p.x)).toEqual([10, 50, 90, 70, 30]);
  });
});

describe("the scroller", () => {
  const view = { left: 0, right: 400, top: 0, bottom: 300 };

  it("moves nothing for a node in view, and the least for one out of it", () => {
    expect(scrollBy(view, { left: 10, right: 110, top: 10, bottom: 90 }, 4)).toEqual({
      dx: 0,
      dy: 0,
    });
    expect(scrollBy(view, { left: 450, right: 550, top: 10, bottom: 90 }, 4)).toEqual({
      dx: 154,
      dy: 0,
    });
    expect(scrollBy(view, { left: -50, right: 50, top: 320, bottom: 400 }, 4)).toEqual({
      dx: -54,
      dy: 104,
    });
  });

  it("draws full when that form fits at the minimum scale, else compact", () => {
    const full = { width: 1000, height: 800 };
    expect(fitForm(full, { width: 0, height: 0 }, 0.75)).toBe("full");
    expect(fitForm(full, { width: 800, height: 700 }, 0.75)).toBe("full");
    expect(fitForm(full, { width: 700, height: 700 }, 0.75)).toBe("compact");
  });
});
