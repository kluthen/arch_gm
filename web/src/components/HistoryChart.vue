<script lang="ts">
// The history chart (screens/box-details, History Chart; ui_common.css 6):
// an observable's minute samples over the last 1 h, 6 h, 24 h or 14 d,
// read through the using screen's read function and followed as the game
// runs. A gap is drawn as a gap, hatched, never a line at zero; a coarse
// range keeps each pixel column's lowest and highest minute. The chart
// draws samples as they are and computes no game figure: its min, max and
// last are samples, picked. It changes at once, with no tween (motion.md).
// @spec-link [[req_ui_performance_targets]]
import type { HistorySample } from "../api/client";

export type ChartRange = "1h" | "6h" | "24h" | "14d";
export const CHART_RANGES: readonly ChartRange[] = ["1h", "6h", "24h", "14d"];
export const RANGE_MINUTES: Readonly<Record<ChartRange, number>> = {
  "1h": 60,
  "6h": 360,
  "24h": 1440,
  "14d": 20160,
};

/** A player's rule comparing this observable with a number. */
export interface ChartThreshold {
  readonly id: string;
  /** The rule's number: a percentage or count, or an amount's decimal string. */
  readonly value: number | string;
}

/** The samples whose minute starts at or after from (an RFC 3339 instant). */
export type HistoryRead = (from: string) => Promise<readonly HistorySample[]>;
</script>

<script setup lang="ts">
import {
  computed,
  onActivated,
  onBeforeUnmount,
  onDeactivated,
  onMounted,
  ref,
  useId,
  useTemplateRef,
  watch,
} from "vue";
import { axis, linePath, reduce } from "../chart/reduce";
import {
  amount,
  currencySymbol,
  decimalPosition,
  gameDate,
  gameInstant,
  percent,
  shortTime,
  wholeNumber,
} from "../format";
import { fill, messages } from "../messages";
import { tokenMs, tokenPx } from "../tokens";

defineOptions({ name: "HistoryChart" });

const props = withDefaults(
  defineProps<{
    /** The caption's words ("CPU utilisation"); the caption slot replaces them (a term). */
    caption: string;
    /** The history's name in the error sentence: "CPU utilisation", "cash", "customers in Bakeries". */
    subject: string;
    /** How its values are written. */
    kind: "percent" | "count" | "money";
    /** The scenario's currency, for money. */
    currency?: string;
    /** Reads the series; the using screen binds it to the game and observable. */
    read: HistoryRead;
    /** The game's current time, from its frames. */
    clock: string;
    /** The game's start. */
    start: string;
    /** The player's rules comparing this observable with a number. */
    thresholds?: readonly ChartThreshold[];
    /** The screen marks data as not current. */
    stale?: boolean;
    /**
     * A connection is on its way (screens/game, A Failed Part's Try
     * Again): the words its "Try again" waits with; no reads meanwhile.
     */
    wait?: string | null;
    /** The chart is on screen; a hidden one does not re-read. */
    active?: boolean;
  }>(),
  { currency: "USD", thresholds: () => [], stale: false, wait: null, active: true },
);

/** The range shown; each chart keeps its own while the game screen is open. */
const range = defineModel<ChartRange>("range", { default: "24h" });

const MINUTE = 60_000;
const iso = (ms: number) => new Date(ms).toISOString().replace(".000Z", "Z");
const minuteOf = (instant: string) => Math.floor(Date.parse(instant) / MINUTE) * MINUTE;

// ---- The series -------------------------------------------------------------

interface Point {
  readonly t: number;
  readonly time: string;
  readonly value: number | string | null;
}

const series = ref<readonly Point[] | null>(null);
const status = ref<"loading" | "ready" | "error">("loading");
/** A connection is on its way: it reads the chart (no reads meanwhile). */
const waiting = computed(() => props.wait !== null);
const showLoadingWords = ref(false);

let generation = 0;
let readMinute = -Infinity;
let following = false;
let followAgain = false;
let lastFollowAt = 0;
let followTimer: ReturnType<typeof setTimeout> | undefined;
let loadingTimer: ReturnType<typeof setTimeout> | undefined;

const points = (samples: readonly HistorySample[]): Point[] =>
  samples.map((s) => ({ t: Date.parse(s.time), time: s.time, value: s.value }));

/** Keeps the range's minutes: the game's current minute and the range before it. */
function trimmed(all: readonly Point[]): readonly Point[] {
  const last = all[all.length - 1];
  if (last === undefined) return all;
  const left = last.t - RANGE_MINUTES[range.value] * MINUTE;
  let i = 0;
  while (i < all.length && (all[i] as Point).t < left) i++;
  return i === 0 ? all : all.slice(i);
}

/** Reads the whole range: on first show, a range change, Try again, a reconnection. */
async function readAll(): Promise<void> {
  const gen = ++generation;
  const now = minuteOf(props.clock);
  if (series.value === null || status.value === "error") {
    status.value = "loading";
    clearTimeout(loadingTimer);
    showLoadingWords.value = false;
    loadingTimer = setTimeout(() => {
      showLoadingWords.value = true;
    }, tokenMs("--skeleton-label-after"));
  }
  try {
    const got = await props.read(iso(now - RANGE_MINUTES[range.value] * MINUTE));
    if (gen !== generation) return;
    series.value = trimmed(points(got));
    status.value = "ready";
    readMinute = now;
  } catch {
    // A failed read is the chart's Error state; the using screen's
    // connection state says why.
    if (gen !== generation) return;
    status.value = "error";
  } finally {
    if (gen === generation) clearTimeout(loadingTimer);
  }
}

/** Reads from the series' last minute to the game's current minute. */
async function follow(): Promise<void> {
  if (following) {
    followAgain = true;
    return;
  }
  const current = series.value;
  const last = current?.[current.length - 1];
  if (current === null || last === undefined) {
    await readAll();
    return;
  }
  following = true;
  lastFollowAt = Date.now();
  const gen = generation;
  const now = minuteOf(props.clock);
  try {
    const got = points(await props.read(last.time));
    if (gen !== generation || series.value === null) return;
    const first = got[0];
    const kept = first === undefined ? series.value : series.value.filter((p) => p.t < first.t);
    series.value = trimmed([...kept, ...got]);
    readMinute = now;
  } catch {
    // A failed follow keeps the series shown; the next minute reads again.
  } finally {
    following = false;
    if (followAgain) {
      followAgain = false;
      scheduleFollow();
    }
  }
}

/** Follows the game at most once per real second, while shown and connected. */
function scheduleFollow(): void {
  if (!props.active || waiting.value || followTimer !== undefined) return;
  if (status.value !== "ready" || minuteOf(props.clock) <= readMinute) return;
  const wait = Math.max(0, lastFollowAt + 1000 - Date.now());
  followTimer = setTimeout(() => {
    followTimer = undefined;
    if (props.active && !waiting.value) void follow();
  }, wait);
}

watch(() => props.clock, scheduleFollow);
watch(range, () => void readAll());
watch(
  () => waiting.value,
  (now, before) => {
    // The chart is read again once the state has been.
    if (before && !now && props.active) void readAll();
  },
);
watch(
  () => props.active,
  (shown) => {
    if (shown) void (series.value === null ? readAll() : follow());
  },
);

onMounted(() => {
  if (props.active && !waiting.value) void readAll();
  observeSize();
});
onActivated(() => {
  if (series.value !== null && props.active) void follow();
});
onDeactivated(() => {
  clearTimeout(followTimer);
  followTimer = undefined;
});
onBeforeUnmount(() => {
  generation++;
  clearTimeout(followTimer);
  clearTimeout(loadingTimer);
  resizeObserver?.disconnect();
});

function retry(): void {
  if (!waiting.value) void readAll();
}

// ---- The domain: the minutes drawn ------------------------------------------

const toPosition = (v: number | string) => (typeof v === "string" ? decimalPosition(v) : v);

// @spec-link [[rule_no_data_never_looks_like_zero]]
const domain = computed(() => {
  const all = series.value ?? [];
  const first = all[0];
  const last = all[all.length - 1];
  if (first === undefined || last === undefined) return null;
  const rangeLeft = last.t - RANGE_MINUTES[range.value] * MINUTE;
  const left = Math.max(rangeLeft, first.t);
  const minutes = Math.round((last.t - left) / MINUTE) + 1;
  const samples: (Point | null)[] = new Array<Point | null>(minutes).fill(null);
  const positions: (number | null)[] = new Array<number | null>(minutes).fill(null);
  for (const p of all) {
    const i = Math.round((p.t - left) / MINUTE);
    if (i < 0 || i >= minutes) continue;
    samples[i] = p;
    positions[i] = p.value === null ? null : toPosition(p.value);
  }
  return { left, right: last.t, minutes, samples, positions, younger: first.t > rangeLeft };
});

// ---- Geometry ---------------------------------------------------------------

const svg = useTemplateRef<SVGSVGElement>("plot");
const size = ref({ width: 0, height: 0 });
let resizeObserver: ResizeObserver | undefined;

function measure(): void {
  const el = svg.value;
  if (el) size.value = { width: el.clientWidth, height: el.clientHeight };
}

function observeSize(): void {
  measure();
  if (typeof ResizeObserver === "undefined") return;
  resizeObserver = new ResizeObserver(measure);
  if (svg.value) resizeObserver.observe(svg.value);
}
watch(svg, (el) => {
  if (el) {
    resizeObserver?.observe(el);
    measure();
  }
});

const thresholdPositions = computed(() =>
  props.thresholds.map((t) => ({ id: t.id, position: toPosition(t.value) })),
);

const yAxis = computed(() => {
  const values: number[] = thresholdPositions.value.map((t) => t.position);
  for (const v of domain.value?.positions ?? []) if (v !== null) values.push(v);
  return axis(props.kind, values);
});

/** A value's words: "23%", "10", "−$12.00". */
function words(v: number | string): string {
  if (props.kind === "percent") return percent(toPosition(v));
  if (props.kind === "count") return wholeNumber(toPosition(v));
  return amount(typeof v === "string" ? v : v.toFixed(2), props.currency);
}

const axisWords = (v: number) => (props.kind === "money" ? words(v.toFixed(2)) : words(v));

const yLabels = computed(() => ({
  top: axisWords(yAxis.value.top),
  bottom: axisWords(yAxis.value.bottom),
}));

const geometry = computed(() => {
  // The plot's place in the svg (the design's specimen): the y labels in a
  // gutter at its left, as wide as the wider label, the x labels under it.
  const width = size.value.width || 300;
  const height = size.value.height || tokenPx("--chart-h") || 96;
  const charWidth = (tokenPx("--text-xs") || 11) * 0.6;
  const gap = tokenPx("--space-1") || 4;
  const chars = Math.max(yLabels.value.top.length, yLabels.value.bottom.length);
  const left = Math.ceil(chars * charWidth + gap);
  return {
    width,
    height,
    left,
    gap,
    top: height * 0.04,
    plotWidth: Math.max(1, width - left),
    plotHeight: height * 0.74,
    labelY: height * 0.97,
  };
});

const reduced = computed(() =>
  domain.value === null ? null : reduce(domain.value.positions, geometry.value.plotWidth),
);

/** A column's x: the plot's left to its right edge. */
function columnX(c: number): number {
  const g = geometry.value;
  const count = reduced.value?.count ?? 1;
  return g.left + (count > 1 ? (c / (count - 1)) * g.plotWidth : g.plotWidth / 2);
}

/** A minute's x. */
function minuteX(i: number): number {
  const g = geometry.value;
  const minutes = domain.value?.minutes ?? 1;
  return g.left + (minutes > 1 ? (i / (minutes - 1)) * g.plotWidth : g.plotWidth / 2);
}

function y(v: number): number {
  const g = geometry.value;
  const { bottom, top } = yAxis.value;
  return g.top + ((top - v) / (top - bottom)) * g.plotHeight;
}

const linePathD = computed(() =>
  reduced.value === null ? "" : linePath(reduced.value, columnX, y),
);

// @spec-link [[rule_no_data_never_looks_like_zero]]
const gapBands = computed(() => {
  const r = reduced.value;
  if (r === null) return [];
  const g = geometry.value;
  const half = r.count > 1 ? g.plotWidth / (r.count - 1) / 2 : g.plotWidth / 2;
  return r.gaps.map((s) => {
    const x0 = Math.max(g.left, columnX(s.from) - half);
    const x1 = Math.min(g.left + g.plotWidth, columnX(s.to) + half);
    return { key: s.from, x: x0, width: Math.max(1, x1 - x0) };
  });
});

const lonePoints = computed(() => {
  const r = reduced.value;
  if (r === null) return [];
  return r.lone.map((c) => ({
    key: c,
    x: columnX(c),
    y: y((r.columns[c] as { min: number }).min),
  }));
});

const pointRadius = computed(() => ((tokenPx("--stroke-chart") || 1.5) * 5) / 3);

const thresholdLines = computed(() =>
  thresholdPositions.value.map((t) => ({ id: t.id, y: y(t.position) })),
);

const zeroLine = computed(() => (yAxis.value.bottom < 0 ? y(0) : null));
const zeroLabel = computed(() => `${currencySymbol(props.currency)}0`);

const hatchId = `hatch-${useId()}`;
const hatchFill = { fill: `url(#${hatchId})` };
const hatchStroke = { fill: "var(--color-unknown)" };
const skeletonSize = { height: "var(--chart-h)" };

// ---- Words ------------------------------------------------------------------

function timeWords(t: number): string {
  return range.value === "14d" ? gameDate(iso(t)) : shortTime(iso(t), props.clock);
}

const xLabels = computed(() => {
  const d = domain.value;
  if (d === null) return null;
  return { left: d.younger ? messages.chart.start : timeWords(d.left), right: timeWords(d.right) };
});

// @spec-link [[rule_no_data_never_looks_like_zero]]
const valueWords = (p: Point | null | undefined) =>
  p === null || p === undefined || p.value === null ? messages.chart.noData : words(p.value);

// @spec-link [[rule_ui_holds_no_rule]]
const summary = computed(() => {
  const d = domain.value;
  const r = reduced.value;
  if (d === null || r === null) return "";
  // Min and max are samples of the series, picked by their position.
  let min: Point | null = null;
  let max: Point | null = null;
  let low = Infinity;
  let high = -Infinity;
  for (let i = 0; i < d.minutes; i++) {
    const v = d.positions[i];
    if (v === null || v === undefined) continue;
    if (v < low) [low, min] = [v, d.samples[i] ?? null];
    if (v > high) [high, max] = [v, d.samples[i] ?? null];
  }
  const values = {
    min: valueWords(min),
    max: valueWords(max),
    last: valueWords(d.samples[d.minutes - 1]),
  };
  const parts = [
    d.younger
      ? fill(messages.chart.summarySince, { instant: gameInstant(props.start), ...values })
      : fill(messages.chart.summary, {
          range: messages.chart.ranges[range.value],
          time: shortTime(iso(d.right), props.clock),
          ...values,
        }),
  ];
  const newest = [...r.spells].reverse();
  for (const s of newest.slice(0, 5)) {
    parts.push(
      fill(messages.chart.spell, {
        from: shortTime(iso(d.left + s.from * MINUTE), props.clock),
        to: shortTime(iso(d.left + s.to * MINUTE), props.clock),
      }),
    );
  }
  const more = newest.length - 5;
  if (more === 1) parts.push(messages.chart.moreSpell);
  if (more > 1) parts.push(fill(messages.chart.moreSpells, { n: more }));
  if (props.stale) parts.push(messages.chart.notCurrent);
  return parts.join(" ");
});

const emptyWords = computed(() =>
  fill(messages.chart.empty, {
    time: shortTime(iso(Date.parse(props.start) + MINUTE), props.clock),
  }),
);

// ---- The cursor -------------------------------------------------------------

const hoverMinute = ref<number | null>(null);
const keyCursor = ref<{ t: number; onLast: boolean } | null>(null);

/** The keyboard cursor's minute: the last stays last; one leaving the range goes to the first. */
const keyMinute = computed(() => {
  const d = domain.value;
  const k = keyCursor.value;
  if (d === null || k === null) return null;
  if (k.onLast || k.t > d.right) return d.minutes - 1;
  if (k.t < d.left) return 0;
  return Math.round((k.t - d.left) / MINUTE);
});

const cursorMinute = computed(() => hoverMinute.value ?? keyMinute.value);

function readoutAt(i: number): string {
  const d = domain.value;
  if (d === null) return "";
  return fill(messages.chart.readout, {
    time: shortTime(iso(d.left + i * MINUTE), props.clock),
    value: valueWords(d.samples[i]),
  });
}

const readout = computed(() => (cursorMinute.value === null ? "" : readoutAt(cursorMinute.value)));
const valueText = computed(() => readoutAt(keyMinute.value ?? (domain.value?.minutes ?? 1) - 1));

function setKeyMinute(i: number): void {
  const d = domain.value;
  if (d === null) return;
  const at = Math.min(d.minutes - 1, Math.max(0, i));
  keyCursor.value = { t: d.left + at * MINUTE, onLast: at === d.minutes - 1 };
}

function onFocus(): void {
  const d = domain.value;
  if (d !== null) setKeyMinute(d.minutes - 1);
}

function onBlur(): void {
  keyCursor.value = null;
}

// @spec-link [[rule_ui_accessibility]]
function onKey(event: KeyboardEvent): void {
  const d = domain.value;
  if (d === null) return;
  const at = keyMinute.value ?? d.minutes - 1;
  const step = event.shiftKey ? 60 : 1;
  const moves: Record<string, number> = {
    ArrowLeft: at - step,
    ArrowRight: at + step,
    Home: 0,
    End: d.minutes - 1,
  };
  const next = moves[event.key];
  if (next === undefined) return;
  event.preventDefault();
  setKeyMinute(next);
}

function onPointer(event: PointerEvent): void {
  const d = domain.value;
  const el = svg.value;
  if (d === null || el === null) return;
  const g = geometry.value;
  const x = event.clientX - el.getBoundingClientRect().left - g.left;
  const share = Math.min(1, Math.max(0, x / g.plotWidth));
  hoverMinute.value = Math.round(share * (d.minutes - 1));
}

function onLeave(): void {
  hoverMinute.value = null;
}

// ---- The range toolbar ------------------------------------------------------

const toolbar = useTemplateRef<HTMLElement>("toolbar");
const focusedOption = ref<ChartRange | null>(null);
const tabStop = computed(() => focusedOption.value ?? range.value);

// @spec-link [[rule_ui_accessibility]]
function onToolbarKey(event: KeyboardEvent): void {
  const delta = event.key === "ArrowRight" ? 1 : event.key === "ArrowLeft" ? -1 : 0;
  if (delta === 0) return;
  event.preventDefault();
  const at = CHART_RANGES.indexOf(tabStop.value);
  const next = CHART_RANGES[(at + delta + CHART_RANGES.length) % CHART_RANGES.length] as ChartRange;
  focusedOption.value = next;
  toolbar.value?.querySelector<HTMLButtonElement>(`[data-range="${next}"]`)?.focus();
}

const ids = { caption: useId(), summary: useId(), wait: useId() };
const plotState = computed(() => {
  if (status.value === "error") return "error";
  if (series.value === null) return "loading";
  return series.value.length === 0 ? "empty" : "plot";
});
</script>

<template>
  <figure class="stack" :aria-labelledby="ids.caption">
    <figcaption class="chart-head">
      <span :id="ids.caption" data-part="caption">
        <slot name="caption">{{ caption }}</slot>
      </span>
      <div
        ref="toolbar"
        class="seg-control view-switch"
        role="toolbar"
        :aria-label="fill(messages.chart.rangeLabel, { caption })"
        @keydown="onToolbarKey"
        @focusout="focusedOption = null"
      >
        <button
          v-for="r in CHART_RANGES"
          :key="r"
          type="button"
          class="seg-option"
          :data-range="r"
          :aria-pressed="range === r ? 'true' : 'false'"
          :tabindex="tabStop === r ? 0 : -1"
          @focus="focusedOption = r"
          @click="range = r"
        >
          {{ messages.chart.ranges[r] }}
        </button>
      </div>
    </figcaption>

    <p v-if="readout !== ''" class="data ink-2" data-part="readout">{{ readout }}</p>

    <div v-if="plotState === 'loading'" class="skeleton" :style="skeletonSize"></div>
    <div v-else-if="plotState === 'error'" class="chart-message">
      <p class="ink-1">{{ fill(messages.chart.error, { subject }) }}</p>
      <button
        type="button"
        class="btn btn-sm"
        :aria-disabled="waiting ? 'true' : undefined"
        :aria-describedby="waiting ? ids.wait : undefined"
        @click="retry"
      >
        {{ messages.chart.tryAgain }}
      </button>
      <p v-if="waiting" :id="ids.wait" class="field-hint">{{ wait }}</p>
    </div>
    <div v-else-if="plotState === 'empty'" class="chart-message">
      <p>{{ emptyWords }}</p>
    </div>
    <svg
      v-else
      ref="plot"
      class="chart"
      tabindex="0"
      role="slider"
      :aria-labelledby="ids.caption"
      :aria-describedby="ids.summary"
      aria-valuemin="0"
      :aria-valuemax="(domain?.minutes ?? 1) - 1"
      :aria-valuenow="keyMinute ?? (domain?.minutes ?? 1) - 1"
      :aria-valuetext="valueText"
      :data-stale="stale ? 'true' : undefined"
      @focus="onFocus"
      @blur="onBlur"
      @keydown="onKey"
      @pointermove="onPointer"
      @pointerleave="onLeave"
    >
      <defs>
        <pattern
          :id="hatchId"
          patternUnits="userSpaceOnUse"
          width="5"
          height="5"
          patternTransform="rotate(45)"
        >
          <rect width="2" height="5" :style="hatchStroke" />
        </pattern>
      </defs>
      <text
        class="chart-axis-label"
        :x="geometry.left - geometry.gap"
        :y="geometry.top"
        text-anchor="end"
        dominant-baseline="hanging"
      >
        {{ yLabels.top }}
      </text>
      <text
        class="chart-axis-label"
        :x="geometry.left - geometry.gap"
        :y="geometry.top + geometry.plotHeight"
        text-anchor="end"
      >
        {{ yLabels.bottom }}
      </text>
      <template v-if="xLabels">
        <text class="chart-axis-label" :x="geometry.left" :y="geometry.labelY">
          {{ xLabels.left }}
        </text>
        <text class="chart-axis-label" :x="geometry.width" :y="geometry.labelY" text-anchor="end">
          {{ xLabels.right }}
        </text>
      </template>
      <rect
        class="chart-plot"
        :x="geometry.left"
        :y="geometry.top"
        :width="geometry.plotWidth"
        :height="geometry.plotHeight"
      />
      <line
        class="chart-gridline"
        :x1="geometry.left"
        :x2="geometry.width"
        :y1="geometry.top"
        :y2="geometry.top"
      />
      <line
        class="chart-gridline"
        :x1="geometry.left"
        :x2="geometry.width"
        :y1="geometry.top + geometry.plotHeight"
        :y2="geometry.top + geometry.plotHeight"
      />
      <template v-if="zeroLine !== null">
        <line
          class="chart-zero"
          :x1="geometry.left"
          :x2="geometry.width"
          :y1="zeroLine"
          :y2="zeroLine"
        />
        <text
          class="chart-axis-label"
          :x="geometry.left - geometry.gap"
          :y="zeroLine"
          text-anchor="end"
          dominant-baseline="middle"
        >
          {{ zeroLabel }}
        </text>
      </template>
      <rect
        v-for="band in gapBands"
        :key="band.key"
        class="chart-gap"
        :style="hatchFill"
        :x="band.x"
        :y="geometry.top"
        :width="band.width"
        :height="geometry.plotHeight"
      />
      <path class="chart-line" :d="linePathD" />
      <circle
        v-for="p in lonePoints"
        :key="p.key"
        class="chart-point"
        :cx="p.x"
        :cy="p.y"
        :r="pointRadius"
      />
      <template v-for="t in thresholdLines" :key="t.id">
        <line
          class="chart-threshold"
          :x1="geometry.left"
          :x2="geometry.width"
          :y1="t.y"
          :y2="t.y"
        />
        <text
          class="chart-threshold-label"
          :x="geometry.width - 2"
          :y="t.y"
          dy="-3"
          text-anchor="end"
        >
          {{ t.id }}
        </text>
      </template>
      <line
        v-if="cursorMinute !== null"
        class="chart-cursor"
        :x1="minuteX(cursorMinute)"
        :x2="minuteX(cursorMinute)"
        :y1="geometry.top"
        :y2="geometry.top + geometry.plotHeight"
      />
    </svg>

    <p :id="ids.summary" class="chart-summary">
      {{ plotState === "loading" ? (showLoadingWords ? messages.chart.loading : "") : summary }}
    </p>
  </figure>
</template>
