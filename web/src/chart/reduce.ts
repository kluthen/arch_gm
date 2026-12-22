// The history chart's reduction (screens/box-details, History Chart:
// Series, Lone minute, Gaps, Coarse ranges, Y axis): a series of minute
// positions, null for no data, brought down to at most one column per
// pixel. Each column keeps the lowest and highest of its minutes, so a
// one-minute spike survives; a column holding any no-data minute is part
// of a gap band, so a short gap is never averaged away. Everything here
// is presentation: where a sample is drawn, never a figure written.
// @spec-link [[req_ui_performance_targets]]

/** One column's valued minutes; null when it holds none. */
export interface ColumnValues {
  readonly min: number;
  readonly max: number;
  /** Its first and last valued minutes' positions. */
  readonly first: number;
  readonly last: number;
  /** The line joins it to the previous column (no gap between them). */
  readonly joined: boolean;
}

/** A run of indices, both ends included. */
export interface Span {
  readonly from: number;
  readonly to: number;
}

export interface Reduced {
  /** The minutes in the series. */
  readonly minutes: number;
  /** The columns drawn: the minutes, or the pixel columns when fewer. */
  readonly count: number;
  readonly columns: readonly (ColumnValues | null)[];
  /** The gap bands, in columns: each run of columns holding a no-data minute. */
  readonly gaps: readonly Span[];
  /** The gaps, in minutes: each run of consecutive null minutes. */
  readonly spells: readonly Span[];
  /** The columns drawn as a lone point: a valued run of one column and one value. */
  readonly lone: readonly number[];
}

/** The first minute of column c, of count columns over minutes. */
const columnStart = (c: number, minutes: number, count: number) =>
  Math.floor((c * minutes) / count);

/**
 * Reduces minute positions to at most maxColumns columns, in one pass.
 * With no more minutes than columns, each column is one minute.
 */
// @spec-link [[rule_no_data_never_looks_like_zero]]
export function reduce(values: readonly (number | null)[], maxColumns: number): Reduced {
  const minutes = values.length;
  const count = Math.max(1, Math.min(minutes, Math.floor(maxColumns)));
  const columns: (ColumnValues | null)[] = [];
  const gaps: Span[] = [];
  const spells: Span[] = [];
  let spellStart = -1;

  for (let c = 0; c < count && minutes > 0; c++) {
    const start = columnStart(c, minutes, count);
    const end = columnStart(c + 1, minutes, count);
    let min = Infinity;
    let max = -Infinity;
    let first = 0;
    let last = 0;
    let valued = false;
    let joined = false;
    let hasNull = false;
    for (let i = start; i < end; i++) {
      const v = values[i] ?? null;
      if (v === null) {
        hasNull = true;
        if (spellStart < 0) spellStart = i;
        continue;
      }
      if (spellStart >= 0) {
        spells.push({ from: spellStart, to: i - 1 });
        spellStart = -1;
      }
      if (!valued) {
        first = v;
        joined = i > 0 && values[i - 1] !== null && values[i - 1] !== undefined;
        valued = true;
      }
      last = v;
      if (v < min) min = v;
      if (v > max) max = v;
    }
    columns.push(valued ? { min, max, first, last, joined } : null);
    if (hasNull) {
      const previous = gaps[gaps.length - 1];
      if (previous !== undefined && previous.to === c - 1) {
        gaps[gaps.length - 1] = { from: previous.from, to: c };
      } else {
        gaps.push({ from: c, to: c });
      }
    }
  }
  if (spellStart >= 0) spells.push({ from: spellStart, to: minutes - 1 });

  const lone: number[] = [];
  for (let c = 0; c < columns.length; c++) {
    const col = columns[c];
    if (col === null || col === undefined || col.joined || col.min !== col.max) continue;
    if (columns[c + 1]?.joined === true) continue;
    lone.push(c);
  }
  return { minutes, count, columns, gaps, spells, lone };
}

/**
 * The series line as an SVG path, through x(column) and y(position): each
 * column a vertical stroke from its lowest to its highest minute, joined
 * to the previous column unless a gap lies between them.
 */
// @spec-link [[rule_no_data_never_looks_like_zero]]
export function linePath(r: Reduced, x: (c: number) => number, y: (v: number) => number): string {
  const parts: string[] = [];
  let open = false;
  for (let c = 0; c < r.columns.length; c++) {
    const col = r.columns[c];
    if (col === null || col === undefined) {
      open = false;
      continue;
    }
    const cx = x(c).toFixed(1);
    parts.push(`${open && col.joined ? "L" : "M"}${cx},${y(col.first).toFixed(1)}`);
    let at = col.first;
    for (const v of [col.min, col.max, col.last]) {
      if (v !== at) parts.push(`L${cx},${y(v).toFixed(1)}`);
      at = v;
    }
    open = true;
  }
  return parts.join("");
}

/** A y axis: its bottom and top positions and its step; below zero when bottom < 0. */
export interface Axis {
  readonly bottom: number;
  readonly top: number;
  readonly step: number;
}

/** The largest of 1, 2, 5, 10, 20, 50… at most limit, and never below 1. */
export function niceStep(limit: number): number {
  if (!(limit >= 1)) return 1;
  let power = 10 ** Math.floor(Math.log10(limit));
  if (power * 10 <= limit) power *= 10;
  for (const m of [5, 2, 1]) {
    if (m * power <= limit) return m * power;
  }
  return power;
}

/**
 * A count's or an amount's axis (screens/box-details, History Chart: Y
 * axis): from 0 to the larger of the highest sample and the highest
 * threshold, rounded up to a multiple of a step at most a fifth of it,
 * the top never below 1; from the lowest value, rounded down to a
 * multiple of the same step, when one is below zero. A percentage's axis
 * is always 0 to 100.
 */
export function axis(kind: "percent" | "count" | "money", positions: readonly number[]): Axis {
  if (kind === "percent") return { bottom: 0, top: 100, step: 20 };
  let highest = 0;
  let lowest = 0;
  for (const v of positions) {
    if (v > highest) highest = v;
    if (v < lowest) lowest = v;
  }
  const step = niceStep(highest / 5);
  const top = Math.max(1, Math.ceil(highest / step) * step);
  const bottom = lowest < 0 ? Math.floor(lowest / step) * step : 0;
  return { bottom, top, step };
}
