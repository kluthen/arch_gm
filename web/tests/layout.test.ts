// The map's layout (screens/game, Map: Columns; v0.2 MS §9.1): the
// segments first, then the boxes in the order requests reach them, from
// the architecture alone, so the same architecture always draws the same
// map; the keys between nodes; the fit; and the dots' tempo, which takes
// real time and never the game's speed.
// @test-link [[rule_map_laid_out_from_architecture]]
// @test-link [[rule_dots_decorative_until_monitored]]
import { describe, expect, it } from "vitest";
import {
  columnsOf,
  dotDistances,
  dotPhase,
  fitScale,
  layOut,
  nextNode,
  type Architecture,
} from "../src/components/map/layout";

// v0.1's one topology, as the player view gives it.
const v01: Architecture = {
  segments: [{ id: "bakeries" }],
  boxes: [{ id: "app" }, { id: "db" }],
  lines: [
    { from: "bakeries", to: "app" },
    { from: "app", to: "db" },
  ],
};

const metrics = { nodeW: 208, colGap: 120, rowGap: 32, pad: 48 };
const heights = { segment: 90, box: 130 };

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
        "height": 226,
        "lines": [
          {
            "from": "bakeries",
            "to": "app",
            "x0": 256,
            "x1": 376,
            "y0": 113,
            "y1": 113,
          },
          {
            "from": "app",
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
        "width": 960,
      }
    `);
  });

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

describe("fitScale", () => {
  it("scales down uniformly to fit, never above 1, never below the minimum", () => {
    const drawing = { width: 1000, height: 400 };
    expect(fitScale(drawing, { width: 2000, height: 2000 }, 0.75)).toBe(1);
    expect(fitScale(drawing, { width: 900, height: 2000 }, 0.75)).toBeCloseTo(0.9);
    expect(fitScale(drawing, { width: 2000, height: 340 }, 0.75)).toBeCloseTo(0.85);
    expect(fitScale(drawing, { width: 500, height: 400 }, 0.75)).toBe(0.75);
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
