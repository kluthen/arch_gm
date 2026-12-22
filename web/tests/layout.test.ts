// The map's layout (screens/game, Map: Columns; v0.2 MS §9.1): the
// segments first, then the boxes in the order requests reach them, from
// the architecture alone, so the same architecture always draws the same
// map; the keys between nodes; the fit; and the dots' tempo, which takes
// real time and never the game's speed. With two or more segments, their
// lines fan in to one trunk (screens/game, Map: Fan-in), and up to eight
// segments lay out without overlap at 1280×720. In a game with sites, each
// site and the cloud is a frame around its boxes' columns, and a site with
// no box a head-only frame (screens/game, Map: Site frames).
import { describe, expect, it } from "vitest";
import {
  columnsOf,
  dotDistances,
  dotDistancesToEnd,
  dotPhase,
  fitScale,
  layOut,
  nextNode,
  pathLength,
  pointAt,
  shortened,
  type Architecture,
  type PlacedNode,
} from "../src/components/map/layout";

/** The value, failing the test when there is none. */
function defined<T>(value: T | undefined): T {
  expect(value).toBeDefined();
  return value as T;
}

// v0.1's one topology, as the player view gives it.
const v01: Architecture = {
  segments: [{ id: "bakeries" }],
  boxes: [{ id: "app" }, { id: "db" }],
  lines: [
    { from: "bakeries", to: "app" },
    { from: "app", to: "db" },
  ],
};

const metrics = {
  nodeW: 208,
  colGap: 120,
  rowGap: 32,
  pad: 48,
  colGapFan: 168,
  fanX: 16,
  sitePad: 16,
  siteHeadH: 80,
  siteGap: 24,
  boxW: 208,
  boxRowGap: 32,
  groupGap: 64,
  waypointH: 8,
  backLift: 48,
  entryDrop: 12,
  tagW: 100,
  compact: false,
};
const heights = { segment: 90, third: 70, box: 130 };

describe("columnsOf", () => {
  it("puts the segments first, then the boxes along the journey", () => {
    expect(columnsOf(v01)).toEqual([
      { kind: "segment", ids: ["bakeries"] },
      { kind: "box", ids: ["app"] },
      { kind: "box", ids: ["db"] },
    ]);
  });

  it("orders boxes by the journey, not by the scenario's order", () => {
    const reversed: Architecture = { ...v01, boxes: [{ id: "db" }, { id: "app" }] };
    expect(columnsOf(reversed).map((c) => c.ids)).toEqual([["bakeries"], ["app"], ["db"]]);
  });

  // @test-link [[rule_map_laid_out_from_architecture]]
  it("places a box at its longest path from a segment, columns in scenario order", () => {
    const wider: Architecture = {
      segments: [{ id: "shops" }, { id: "firms" }],
      boxes: [{ id: "lb" }, { id: "a" }, { id: "b" }, { id: "db" }, { id: "lone" }],
      lines: [
        { from: "shops", to: "lb" },
        { from: "firms", to: "lb" },
        { from: "lb", to: "b" },
        { from: "lb", to: "a" },
        { from: "a", to: "db" },
        { from: "b", to: "db" },
        { from: "lb", to: "db" },
      ],
    };
    expect(columnsOf(wider).map((c) => c.ids)).toEqual([
      ["shops", "firms"],
      ["lb", "lone"],
      ["a", "b"],
      ["db"],
    ]);
  });

  it("ends on a cycle", () => {
    const loop: Architecture = {
      segments: [{ id: "s" }],
      boxes: [{ id: "a" }, { id: "b" }],
      lines: [
        { from: "s", to: "a" },
        { from: "a", to: "b" },
        { from: "b", to: "a" },
      ],
    };
    expect(
      columnsOf(loop)
        .flatMap((c) => c.ids)
        .sort(),
    ).toEqual(["a", "b", "s"]);
  });
});

describe("layOut", () => {
  // @test-link [[rule_map_laid_out_from_architecture]]
  it("draws the same map for the same architecture", () => {
    const a = layOut(v01, heights, metrics);
    const b = layOut(structuredClone(v01), heights, metrics);
    expect(b).toEqual(a);
    expect(a).toMatchInlineSnapshot(`
      {
        "columns": [
          [
            {
              "column": 0,
              "h": 90,
              "id": "bakeries",
              "kind": "segment",
              "row": 0,
              "w": 208,
              "x": 48,
              "y": 68,
            },
          ],
          [
            {
              "column": 1,
              "h": 130,
              "id": "app",
              "kind": "box",
              "row": 0,
              "w": 208,
              "x": 376,
              "y": 48,
            },
          ],
          [
            {
              "column": 2,
              "h": 130,
              "id": "db",
              "kind": "box",
              "row": 0,
              "w": 208,
              "x": 704,
              "y": 48,
            },
          ],
        ],
        "frames": [],
        "height": 226,
        "lines": [
          {
            "fan": false,
            "from": "bakeries",
            "marked": true,
            "points": [
              {
                "x": 256,
                "y": 113,
              },
              {
                "x": 376,
                "y": 113,
              },
            ],
            "to": "app",
            "x0": 256,
            "x1": 376,
            "y0": 113,
            "y1": 113,
          },
          {
            "fan": false,
            "from": "app",
            "marked": true,
            "points": [
              {
                "x": 584,
                "y": 113,
              },
              {
                "x": 704,
                "y": 113,
              },
            ],
            "to": "db",
            "x0": 584,
            "x1": 704,
            "y0": 113,
            "y1": 113,
          },
        ],
        "nodes": [
          {
            "column": 0,
            "h": 90,
            "id": "bakeries",
            "kind": "segment",
            "row": 0,
            "w": 208,
            "x": 48,
            "y": 68,
          },
          {
            "column": 1,
            "h": 130,
            "id": "app",
            "kind": "box",
            "row": 0,
            "w": 208,
            "x": 376,
            "y": 48,
          },
          {
            "column": 2,
            "h": 130,
            "id": "db",
            "kind": "box",
            "row": 0,
            "w": 208,
            "x": 704,
            "y": 48,
          },
        ],
        "thirds": [],
        "width": 960,
      }
    `);
  });

  // @test-link [[rule_map_laid_out_from_architecture]]
  it("depends on nothing but the architecture: no figure enters it", () => {
    const withFigures = {
      segments: [{ id: "bakeries", customers: 3, label: "Bakeries" }],
      boxes: [
        { id: "app", metrics: { cpu: null } },
        { id: "db", metrics: { cpu: 99 } },
      ],
      lines: v01.lines,
    };
    expect(layOut(withFigures, heights, metrics)).toEqual(layOut(v01, heights, metrics));
  });

  it("stacks a column's nodes row gap apart and centres each column", () => {
    const two: Architecture = {
      segments: [{ id: "s" }],
      boxes: [{ id: "a" }, { id: "b" }],
      lines: [
        { from: "s", to: "a" },
        { from: "s", to: "b" },
      ],
    };
    const l = layOut(two, heights, metrics);
    const [a, b] = l.columns[1] ?? [];
    expect(a?.y).toBe(48);
    expect(b?.y).toBe(48 + 130 + 32);
    expect(l.height).toBe(2 * 48 + 2 * 130 + 32);
    expect(l.columns[0]?.[0]?.y).toBe(48 + (2 * 130 + 32 - 90) / 2);
  });

  it("skips a line whose end is not on the map", () => {
    const l = layOut(
      { ...v01, lines: [...v01.lines, { from: "app", to: "cache" }] },
      heights,
      metrics,
    );
    expect(l.lines.map((x) => `${x.from}>${x.to}`)).toEqual(["bakeries>app", "app>db"]);
  });
});

/** n self-serve segments into the server, then the database: v0.3's topology rule (MS §6.1). */
function segmentsArch(n: number): Architecture {
  const ids = Array.from({ length: n }, (_, i) => `s${i + 1}`);
  return {
    segments: ids.map((id) => ({ id })),
    boxes: [{ id: "app" }, { id: "db" }],
    lines: [...ids.map((id) => ({ from: id, to: "app" })), { from: "app", to: "db" }],
  };
}

function overlap(a: PlacedNode, b: PlacedNode, margin: number): boolean {
  return (
    a.x - margin < b.x + b.w + margin &&
    b.x - margin < a.x + a.w + margin &&
    a.y - margin < b.y + b.h + margin &&
    b.y - margin < a.y + a.h + margin
  );
}

describe("several segments", () => {
  it("keeps v0.2's straight line and gap with one segment", () => {
    const l = layOut(v01, heights, metrics);
    expect(l.lines.every((x) => !x.fan && x.marked && x.points.length === 2)).toBe(true);
    expect(l.columns[1]?.[0]?.x).toBe(48 + 208 + 120);
  });

  it("fans two or more segments into one trunk, one line marked, the segment gap widened", () => {
    const l = layOut(segmentsArch(2), heights, metrics);
    const app = l.columns[1]?.[0];
    expect(app?.x).toBe(48 + 208 + 168);
    expect(l.columns[2]?.[0]?.x).toBe(48 + 208 + 168 + 208 + 120);
    const fans = l.lines.filter((x) => x.fan);
    expect(fans.map((x) => x.from)).toEqual(["s1", "s2"]);
    expect(fans.map((x) => x.marked)).toEqual([true, false]);
    const trunk = 48 + 208 + 16;
    for (const f of fans) {
      // Out of the segment horizontally, down or up the trunk, along the last stretch.
      expect(f.points).toEqual([
        { x: f.x0, y: f.y0 },
        { x: trunk, y: f.y0 },
        { x: trunk, y: f.y1 },
        { x: f.x1, y: f.y1 },
      ]);
      expect(f.x1).toBe(app?.x);
      expect(f.y1).toBe((app?.y ?? 0) + (app?.h ?? 0) / 2);
    }
    // The server's line to the database stays straight and marked.
    const db = l.lines.find((x) => x.from === "app");
    expect(db?.fan).toBe(false);
    expect(db?.marked).toBe(true);
  });

  it("lists the segments' lines in the segments' order, then the others", () => {
    const arch = segmentsArch(3);
    const shuffled: Architecture = {
      ...arch,
      lines: [arch.lines[3], arch.lines[2], arch.lines[0], arch.lines[1]].filter(
        (x) => x !== undefined,
      ),
    };
    expect(layOut(shuffled, heights, metrics).lines.map((x) => `${x.from}>${x.to}`)).toEqual([
      "s1>app",
      "s2>app",
      "s3>app",
      "app>db",
    ]);
  });

  // @test-link [[rule_inactive_segment]]
  it("lays out without a segment the player view leaves out, and again with it once activated", () => {
    // An inactive segment is absent from the player view: the map is the two others'.
    const before = layOut(segmentsArch(2), heights, metrics);
    const after = layOut(segmentsArch(3), heights, metrics);
    expect(before.columns[0]?.map((n) => n.id)).toEqual(["s1", "s2"]);
    expect(after.columns[0]?.map((n) => n.id)).toEqual(["s1", "s2", "s3"]);
    expect(after.lines.filter((x) => x.fan)).toHaveLength(3);
  });

  it("lays out eight segments without overlap at 1280×720", () => {
    // The compact and short ranges' tokens (ui_common.css 1.9, 1.12):
    // --map-box-w 192px, --map-col-gap 120px, --map-col-gap-fan 168px,
    // --map-fan-x 16px; a segment node as the map measures it (four lines
    // in --map-node-pad), a box with its two gauges.
    const compact = { ...metrics, nodeW: 192, boxW: 192, colGap: 120, colGapFan: 168, fanX: 16 };
    const sized = { segment: 89, third: 70, box: 140 };
    const l = layOut(segmentsArch(8), sized, compact);
    expect(l.columns[0]).toHaveLength(8);
    // No two nodes overlap, focus rings (--map-focus-offset) and selection
    // brackets (--map-select-offset) included.
    for (const [i, a] of l.nodes.entries()) {
      for (const b of l.nodes.slice(i + 1)) expect(overlap(a, b, 8)).toBe(false);
      expect(a.x).toBeGreaterThanOrEqual(compact.pad);
      expect(a.y).toBeGreaterThanOrEqual(compact.pad);
      expect(a.x + a.w).toBeLessThanOrEqual(l.width - compact.pad);
      expect(a.y + a.h).toBeLessThanOrEqual(l.height - compact.pad);
    }
    // Every line leaves its segment and turns into the trunk between the
    // columns; the last stretch, which holds the one tag, is longer than a
    // plain gap's line, which holds a tag.
    const app = l.nodes.find((n) => n.id === "app") as PlacedNode;
    const fans = l.lines.filter((x) => x.fan);
    expect(fans).toHaveLength(8);
    expect(fans.filter((x) => x.marked)).toHaveLength(1);
    for (const f of fans) {
      const trunk = f.points[1]?.x ?? 0;
      expect(trunk).toBeGreaterThan(compact.pad + compact.nodeW);
      expect(trunk).toBeLessThan(app.x);
      expect(app.x - trunk).toBeGreaterThanOrEqual(compact.colGap);
    }
    // The fit (Map: Fit): eight segments are taller than the map region at
    // 1280×720; the drawing scales to the minimum, never smaller, and the
    // region scrolls.
    expect(fitScale(l, { width: 1280 - 360, height: 720 - 300 }, 0.75)).toBe(0.75);
  });
});

describe("a line's path", () => {
  const pts = [
    { x: 0, y: 0 },
    { x: 10, y: 0 },
    { x: 10, y: 20 },
    { x: 30, y: 20 },
  ];

  it("measures, walks and shortens a polyline", () => {
    expect(pathLength(pts)).toBe(50);
    expect(pointAt(pts, 5)).toEqual({ x: 5, y: 0 });
    expect(pointAt(pts, 20)).toEqual({ x: 10, y: 10 });
    expect(pointAt(pts, 45)).toEqual({ x: 25, y: 20 });
    expect(pointAt(pts, 99)).toEqual({ x: 30, y: 20 });
    expect(shortened(pts, 8).at(-1)).toEqual({ x: 22, y: 20 });
  });

  it("puts a fan's dots at the same distances from the end, moving forward", () => {
    // Two lines sharing their end: their dots coincide on what they share.
    const fromEnd = (length: number, phase: number) =>
      dotDistancesToEnd(length, 28, phase).map((d) => length - d);
    expect(fromEnd(100, 0).filter((e) => e <= 40)).toEqual(fromEnd(70, 0).filter((e) => e <= 40));
    expect(fromEnd(100, 9).filter((e) => e <= 40)).toEqual(fromEnd(70, 9).filter((e) => e <= 40));
    // A larger phase moves each dot forward along the line.
    expect(dotDistancesToEnd(100, 28, 5)[0]).toBe((dotDistancesToEnd(100, 28, 0)[0] ?? 0) + 5);
  });
});

describe("fitScale", () => {
  it("scales down uniformly to fit, never above 1, never below the minimum", () => {
    const drawing = { width: 1000, height: 400 };
    expect(fitScale(drawing, { width: 2000, height: 2000 }, 0.75)).toBe(1);
    expect(fitScale(drawing, { width: 900, height: 2000 }, 0.75)).toBeCloseTo(0.9);
    expect(fitScale(drawing, { width: 2000, height: 340 }, 0.75)).toBeCloseTo(0.85);
    expect(fitScale(drawing, { width: 500, height: 400 }, 0.75)).toBe(0.75);
  });
});

describe("sites", () => {
  // ui-hardware: the app server in the office, the database in the colo.
  const twoSites: Architecture = {
    ...v01,
    boxes: [
      { id: "app", site: "office" },
      { id: "db", site: "colo" },
    ],
    sites: [{ id: "office" }, { id: "colo" }],
  };
  const { pad, nodeW, colGap, sitePad, siteHeadH, siteGap } = metrics;

  it("draws no frame in a game without sites, as v0.3", () => {
    const l = layOut(v01, heights, metrics);
    expect(l.frames).toEqual([]);
    expect(l.nodes.map((n) => n.kind)).toEqual(["segment", "box", "box"]);
  });

  it("frames each site's boxes, adjacent frames a column gap apart, edge to edge", () => {
    const l = layOut(twoSites, heights, metrics);
    const office = defined(l.frames[0]);
    const colo = defined(l.frames[1]);
    const app = defined(l.nodes.find((n) => n.id === "app"));
    const db = defined(l.nodes.find((n) => n.id === "db"));
    expect(office.site).toBe("office");
    expect(colo.site).toBe("colo");
    // The segment column stands a column gap from the first frame's edge.
    expect(office.x).toBe(pad + nodeW + colGap);
    expect(app.x).toBe(pad + nodeW + colGap + sitePad);
    expect(colo.x - (office.x + office.w)).toBe(colGap);
    expect(db.x).toBe(colo.x + sitePad);
    // One shared top edge, the head band and the pad above the boxes, level.
    expect(office.y).toBe(pad);
    expect(colo.y).toBe(pad);
    expect(app.y).toBe(pad + siteHeadH + sitePad);
    expect(db.y).toBe(app.y);
    expect(office.h).toBe(siteHeadH + sitePad + heights.box + sitePad);
    expect(l.width).toBe(colo.x + colo.w + pad);
  });

  it("makes both boxes on one site one frame across two columns", () => {
    const l = layOut(
      {
        ...twoSites,
        boxes: [
          { id: "app", site: "office" },
          { id: "db", site: "office" },
        ],
      },
      heights,
      metrics,
    );
    expect(l.frames.filter((f) => !f.headOnly).map((f) => f.site)).toEqual(["office"]);
    const app = l.nodes.find((n) => n.id === "app");
    const db = l.nodes.find((n) => n.id === "db");
    expect((db?.x ?? 0) - ((app?.x ?? 0) + nodeW)).toBe(colGap);
    expect(l.frames[0]?.w).toBe(2 * nodeW + colGap + 2 * sitePad);
  });

  it("puts a box on no site in the cloud frame, which is no node", () => {
    const l = layOut(
      {
        ...twoSites,
        boxes: [
          { id: "app", site: "office" },
          { id: "db", site: null },
        ],
      },
      heights,
      metrics,
    );
    expect(l.frames.map((f) => [f.site, f.headOnly])).toEqual([
      ["office", false],
      [null, false],
      ["colo", true],
    ]);
    expect(l.nodes.filter((n) => n.kind === "site").map((n) => n.id)).toEqual(["office", "colo"]);
  });

  it("stacks a site with no box as a head-only frame under the last column, in the sites' order", () => {
    const l = layOut(
      {
        ...twoSites,
        boxes: [{ id: "app", site: "office" }, { id: "db" }],
        sites: [{ id: "office" }, { id: "hartley" }, { id: "annex" }],
      },
      heights,
      metrics,
    );
    const cloud = defined(l.frames.find((f) => f.site === null));
    const heads = l.frames.filter((f) => f.headOnly);
    const hartley = defined(heads[0]);
    const annex = defined(heads[1]);
    expect(hartley.site).toBe("hartley");
    expect(annex.site).toBe("annex");
    expect(hartley.x).toBe(cloud.x);
    expect(hartley.y).toBe(cloud.y + cloud.h + siteGap);
    expect(hartley.h).toBe(siteHeadH + sitePad);
    expect(annex.y).toBe(hartley.y + hartley.h + siteGap);
    expect(l.height).toBe(annex.y + annex.h + pad);
  });

  it("makes a frame head a node of its first column above its boxes, a head-only one last", () => {
    const l = layOut(
      { ...twoSites, sites: [{ id: "office" }, { id: "colo" }, { id: "hartley" }] },
      heights,
      metrics,
    );
    expect(l.columns.map((c) => c.map((n) => n.id))).toEqual([
      ["bakeries"],
      ["office", "app"],
      ["colo", "db", "hartley"],
    ]);
    expect(l.columns[2]?.map((n) => n.row)).toEqual([0, 1, 2]);
    expect(nextNode(l, "office", "ArrowDown")).toBe("app");
    expect(nextNode(l, "bakeries", "ArrowRight")).toBe("app");
    expect(nextNode(l, "db", "End")).toBe("hartley");
    const head = l.nodes.find((n) => n.id === "office");
    expect(head?.h).toBe(siteHeadH);
  });

  it("centres a line's tag on its stretch outside every frame", () => {
    const l = layOut(twoSites, heights, metrics);
    const [office, colo] = l.frames;
    const [intoApp, intoDb] = l.lines;
    expect(intoApp?.tagX).toBe(((intoApp?.x0 ?? 0) + (office?.x ?? 0)) / 2);
    expect(intoDb?.tagX).toBe(((office?.x ?? 0) + (office?.w ?? 0) + (colo?.x ?? 0)) / 2);
    // Inside one frame, the tag keeps the last stretch's midpoint.
    const one = layOut(
      {
        ...twoSites,
        boxes: [
          { id: "app", site: "office" },
          { id: "db", site: "office" },
        ],
      },
      heights,
      metrics,
    );
    expect(one.lines[1]?.tagX).toBeUndefined();
  });

  it("puts a fan's tag between the trunk and the first frame", () => {
    const l = layOut(
      {
        ...twoSites,
        segments: [{ id: "s1" }, { id: "s2" }],
        lines: [
          { from: "s1", to: "app" },
          { from: "s2", to: "app" },
          { from: "app", to: "db" },
        ],
      },
      heights,
      metrics,
    );
    const office = l.frames[0];
    expect(office?.x).toBe(pad + nodeW + metrics.colGapFan);
    expect(l.lines[0]?.tagX).toBe((pad + nodeW + metrics.fanX + (office?.x ?? 0)) / 2);
  });

  it("draws the same map for the same architecture on the same sites", () => {
    expect(layOut(structuredClone(twoSites), heights, metrics)).toEqual(
      layOut(twoSites, heights, metrics),
    );
  });
});

describe("nextNode", () => {
  const l = layOut(
    {
      segments: [{ id: "s" }],
      boxes: [{ id: "a" }, { id: "b" }, { id: "c" }],
      lines: [
        { from: "s", to: "a" },
        { from: "s", to: "b" },
        { from: "a", to: "c" },
      ],
    },
    heights,
    metrics,
  );

  it("moves between columns to the node nearest in height, and within a column", () => {
    expect(nextNode(l, "s", "ArrowRight")).toBe("a");
    expect(nextNode(l, "b", "ArrowRight")).toBe("c");
    expect(nextNode(l, "a", "ArrowDown")).toBe("b");
    expect(nextNode(l, "b", "ArrowUp")).toBe("a");
    expect(nextNode(l, "a", "ArrowUp")).toBeNull();
    expect(nextNode(l, "s", "ArrowLeft")).toBeNull();
    expect(nextNode(l, "c", "ArrowLeft")).toBe("a");
  });

  it("goes to the first and last node with Home and End, and ignores other keys", () => {
    expect(nextNode(l, "b", "Home")).toBe("s");
    expect(nextNode(l, "s", "End")).toBe("c");
    expect(nextNode(l, "s", "x")).toBeNull();
  });
});

describe("the dots", () => {
  // @test-link [[rule_dots_decorative_until_monitored]]
  it("move at a fixed tempo in real time, whatever the game's speed", () => {
    // dotPhase takes real milliseconds and the token tempo: no game speed
    // enters it, so x1 and x10,000 give the same phase after the same time.
    expect(dotPhase(0, 40, 28)).toBe(0);
    expect(dotPhase(500, 40, 28)).toBe(20);
    expect(dotPhase(1000, 40, 28)).toBe(12);
    expect(dotPhase.length).toBe(3);
  });

  it("stand evenly spaced along the line", () => {
    expect(dotDistances(100, 28, 0)).toEqual([0, 28, 56, 84]);
    expect(dotDistances(100, 28, 20)).toEqual([20, 48, 76]);
    expect(dotDistances(0, 28, 0)).toEqual([]);
  });
});
