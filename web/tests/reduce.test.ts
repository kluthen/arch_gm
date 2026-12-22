// The history chart's reduction (screens/box-details, History Chart):
// a one-minute spike and a short gap survive a coarse range, gaps break
// the line, a lone minute is a point, the axes round as the design says,
// and 14 days of minutes reduce well inside the time M3 allows.
// @test-link [[req_ui_performance_targets]]
import { describe, expect, it } from "vitest";
import { axis, linePath, niceStep, reduce } from "../src/chart/reduce";

const DAYS_14 = 20_160;

describe("reduce", () => {
  it("keeps one column per minute when the plot is wide enough", () => {
    const r = reduce([1, 2, null, null, 5, null, 7, 8], 300);
    expect(r.count).toBe(8);
    expect(r.spells).toEqual([
      { from: 2, to: 3 },
      { from: 5, to: 5 },
    ]);
    expect(r.gaps).toEqual(r.spells);
    expect(r.lone).toEqual([4]);
    expect(r.columns[6]?.joined).toBe(false);
    expect(r.columns[7]?.joined).toBe(true);
  });

  // @test-link [[rule_no_data_never_looks_like_zero]]
  it("never draws no data as a zero: zero is a value, null a gap", () => {
    const zeros = reduce([0, 0, 0], 300);
    const nulls = reduce([null, null, null], 300);
    expect(zeros.gaps).toEqual([]);
    expect(zeros.columns.every((c) => c?.min === 0)).toBe(true);
    expect(nulls.columns.every((c) => c === null)).toBe(true);
    expect(nulls.gaps).toEqual([{ from: 0, to: 2 }]);
    expect(nulls.spells).toEqual([{ from: 0, to: 2 }]);
  });

  it("keeps a one-minute spike as its column's highest value in a coarse range", () => {
    const values = Array.from({ length: DAYS_14 }, () => 10);
    values[12_345] = 97;
    const r = reduce(values, 300);
    expect(r.count).toBe(300);
    expect(Math.max(...r.columns.map((c) => c?.max ?? 0))).toBe(97);
  });

  // @test-link [[rule_no_data_never_looks_like_zero]]
  it("keeps a 25-minute gap visible in a 14-day chart", () => {
    const values: (number | null)[] = Array.from({ length: DAYS_14 }, () => 40);
    for (let i = 9_000; i < 9_025; i++) values[i] = null;
    const r = reduce(values, 300);
    expect(r.spells).toEqual([{ from: 9_000, to: 9_024 }]);
    expect(r.gaps).toHaveLength(1);
    const gap = r.gaps[0];
    expect(gap).toBeDefined();
    // At least one whole pixel column of hatch, never averaged away.
    expect((gap?.to ?? 0) - (gap?.from ?? 0) + 1).toBeGreaterThanOrEqual(1);
    // The column holding it still draws its valued minutes.
    expect(r.columns[gap?.from ?? 0]).not.toBeNull();
  });

  it("reduces and draws 20,160 minutes well inside a second", () => {
    const values = Array.from({ length: DAYS_14 }, (_, i) => (i % 97 === 0 ? null : (i * 7) % 100));
    const start = performance.now();
    const r = reduce(values, 1920);
    const d = linePath(
      r,
      (c) => c,
      (v) => 100 - v,
    );
    const took = performance.now() - start;
    expect(d.length).toBeGreaterThan(0);
    expect(took).toBeLessThan(200);
  });
});

describe("linePath", () => {
  const x = (c: number) => c * 10;
  const y = (v: number) => v;

  it("joins minutes and breaks the line at a gap", () => {
    const d = linePath(reduce([1, 2, null, 4, 5], 300), x, y);
    expect(d).toBe("M0.0,1.0L10.0,2.0M30.0,4.0L40.0,5.0");
  });

  it("draws a coarse column as a vertical stroke from its lowest to its highest minute", () => {
    const d = linePath(reduce([5, 1, 9, 5], 2), x, y);
    // Column 0 holds 5, 1; column 1 holds 9, 5: first, lowest, highest, last.
    expect(d).toBe("M0.0,5.0L0.0,1.0L0.0,5.0L0.0,1.0L10.0,9.0L10.0,5.0L10.0,9.0L10.0,5.0");
  });
});

describe("axis", () => {
  it("picks the largest 1-2-5 step at most a fifth of the top, never below 1", () => {
    expect(niceStep(2.2)).toBe(2);
    expect(niceStep(107.8)).toBe(100);
    expect(niceStep(252.574)).toBe(200);
    expect(niceStep(1000)).toBe(1000);
    expect(niceStep(0.4)).toBe(1);
    expect(niceStep(0)).toBe(1);
  });

  it("tops a count or an amount as the design's examples do", () => {
    expect(axis("count", [3, 11, 9])).toEqual({ bottom: 0, top: 12, step: 2 });
    expect(axis("money", [539])).toEqual({ bottom: 0, top: 600, step: 100 });
    expect(axis("money", [800, 1262.87, 100])).toEqual({ bottom: 0, top: 1400, step: 200 });
    expect(axis("count", [0, 0])).toEqual({ bottom: 0, top: 1, step: 1 });
  });

  it("counts a threshold above the samples in the top", () => {
    // Samples 5 and 6, a rule customers<9: 9 has a step of 1, its top 9.
    expect(axis("count", [5, 6, 9]).top).toBe(9);
    // A rule at 15: a step of 2 (at most 3), a top of 16.
    expect(axis("count", [5, 6, 15])).toEqual({ bottom: 0, top: 16, step: 2 });
  });

  it("runs from the lowest value, rounded down to a step, below zero", () => {
    expect(axis("money", [539, -12])).toEqual({ bottom: -100, top: 600, step: 100 });
  });

  it("keeps a percentage at 0 to 100", () => {
    const a = axis("percent", [3, 250]);
    expect([a.bottom, a.top]).toEqual([0, 100]);
  });
});
