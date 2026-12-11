<script lang="ts">
// A box on the map (screens/game, Map: Box; ui_common.css 5.1): its kind,
// label and size, a gauge per metric its sensors grant with the frame's
// last value and band, the alert glyph of the player's rules on it, and
// the player's own action in progress. Nothing else of its state: a
// crashed box shows only "no data", as in the API. In a game with sites
// (Map: Site box accessible name; Array row; Reinstall row), its name says
// where it stands, and a site box's progress row says its array's known
// trouble, its rebuild or its reinstall, with room kept for it whether used
// or not; an unreachable box and a down one both show "no data", alike.
// @spec-link [[rule_ui_reads_player_view_only]]
// @spec-link [[rule_no_data_never_looks_like_zero]]
// @spec-link [[rule_gauge_shows_last_and_band]]
// @spec-link [[rule_absent_data_is_data]]
// @spec-link [[req_ui_sites_and_hardware]]
import type { State } from "../../api/types.gen";
import { clockTime, memory, shortTime } from "../../format";
import type { SiteArray } from "../../hardware";
import { fill, messages } from "../../messages";
import { gaugeSentence, type GaugeReading } from "../Gauge.vue";

export type MapBox = State["boxes"][number];

/** The player's rules firing on the box: on the box as a whole and per metric. */
export interface BoxAlerts {
  /** The box's mark: a rule firing unacknowledged, or every firing rule acknowledged. */
  readonly state: "firing" | "acknowledged" | null;
  /** The rule ids behind the mark, in the rules' order. */
  readonly rules: readonly string[];
  /** Per metric (cpu, mem): the mark of the rules on it, and whether one is a "no data" rule. */
  readonly metrics: Readonly<
    Record<string, { state: "firing" | "acknowledged"; nodata: boolean } | undefined>
  >;
}

/** The node's inner geometry, in the drawing's units (ui_common.css 1.9, 5.1). */
export interface NodeGeometry {
  readonly headH: number;
  readonly nodePad: number;
  readonly s1: number;
  readonly s2: number;
  readonly md: number;
  readonly xs: number;
  readonly lead: number;
  readonly focusOff: number;
  readonly attentionOff: number;
  readonly selectOff: number;
  readonly selectArm: number;
  readonly radiusSm: number;
  readonly radiusMd: number;
}

const m = messages.map;

/** The metric's short label: "CPU", "MEM". */
export const metricLabel = (metric: string) => metric.toUpperCase();

/** The action in progress in words: "Restarting", "Resizing to vm-2". */
export function actionWords(action: NonNullable<MapBox["action"]>): string {
  if (action.kind === "restart") return m.restarting;
  if (action.kind === "resize") return fill(m.resizing, { size: action.size?.id ?? "" }).trim();
  if (action.kind === "boot") return m.booting;
  return action.kind;
}

/** A site box's array row: its words, their Projection form, its end, its bar, and its sentence. */
export interface ArrayRow {
  readonly words: string;
  readonly short: string;
  /** "ends 18:20", never cut; null when the end is not known or there is none. */
  readonly end: string | null;
  /** The bar: an action's ticks, or the array's own progress in percent; null for none. */
  readonly bar: { readonly from: number; readonly to: number; readonly at: number } | null;
  readonly sentence: string;
}

/**
 * The array row (screens/game, Map: Array row; Reinstall row): a rebuild
 * or reinstall action, a known loss outranking a running rebuild, else the
 * inventory's array state; null when the row has nothing to say (another
 * action takes its place, or the array is ok or not known).
 */
export function arrayRow(
  action: MapBox["action"],
  array: SiteArray | undefined,
  clock: string,
  tick: number,
): ArrayRow | null {
  const state = array?.state ?? null;
  if (action !== null) return actionArrayRow(action, state, clock, tick);
  return stateArrayRow(array, clock);
}

/** The array row of a lost array. */
const lostArrayRow = (): ArrayRow => ({
  words: m.arrayLost,
  short: m.arrayLost,
  end: null,
  bar: null,
  sentence: m.arrayLostName,
});

/**
 * The array row while an action runs: a rebuild or reinstall action's, a
 * known loss outranking a running rebuild; null for any other action.
 */
function actionArrayRow(
  action: NonNullable<MapBox["action"]>,
  state: SiteArray["state"] | null,
  clock: string,
  tick: number,
): ArrayRow | null {
  if (action.kind !== "rebuild" && action.kind !== "reinstall") return null;
  if (action.kind === "rebuild" && state === "lost") return lostArrayRow();
  const time = clockTime(action.up_at, clock);
  const rebuild = action.kind === "rebuild";
  return {
    words: rebuild ? m.rebuilding : m.reinstalling,
    short: rebuild ? m.rebuildingShort : m.reinstallingShort,
    end: fill(m.ends, { time }),
    bar: { from: action.started_tick, to: action.done_tick, at: tick },
    sentence: fill(rebuild ? m.arrayRebuildingName : m.reinstallingName, { time }),
  };
}

/** The array row with no action running: the inventory's array state; null when ok or not known. */
function stateArrayRow(array: SiteArray | undefined, clock: string): ArrayRow | null {
  const state = array?.state ?? null;
  if (state === "lost") return lostArrayRow();
  if (state === "degraded") {
    return {
      words: m.arrayDegraded,
      short: m.arrayDegraded,
      end: null,
      bar: null,
      sentence: m.arrayDegradedName,
    };
  }
  if (state === "rebuilding") {
    const r = array?.rebuild ?? null;
    const time = r === null ? null : clockTime(r.ends, clock);
    return {
      words: m.rebuilding,
      short: m.rebuildingShort,
      end: time === null ? null : fill(m.ends, { time }),
      bar: r === null ? null : { from: 0, to: 100, at: r.progress },
      sentence: time === null ? m.arrayRebuildingNoEnd : fill(m.arrayRebuildingName, { time }),
    };
  }
  return null;
}

/** Where a box stands, in a game with sites: on its site, or in the cloud. */
export interface BoxSite {
  /** "on The office" or "in the cloud". */
  readonly where: string;
  /** The box stands on a site: it keeps room for its array row. */
  readonly onSite: boolean;
  readonly array: SiteArray | undefined;
}

/** The box's accessible name (screens/game, Map: Box accessible name). */
export function boxName(
  box: MapBox,
  readings: Readonly<Record<string, GaugeReading | null>>,
  gaps: Readonly<Record<string, boolean>>,
  alerts: BoxAlerts,
  clock: string,
  stale: boolean,
  site: BoxSite | null = null,
  row: ArrayRow | null = null,
): string {
  const size = {
    label: box.label,
    kind: box.kind,
    size: box.size.id,
    vcpu: box.size.vcpu,
    ram: memory(box.size.ram_mb),
  };
  const parts = [
    site === null ? fill(m.boxName, size) : fill(m.boxNameSited, { ...size, where: site.where }),
  ];
  const metrics = Object.keys(box.metrics);
  if (metrics.length === 0) parts.push(m.notMonitoredName);
  for (const metric of metrics) {
    const sentence = gaugeSentence(metricLabel(metric), readings[metric] ?? null, {
      gap: gaps[metric] === true,
      stale,
    });
    parts.push(`${sentence}.`);
  }
  if (row !== null) {
    const said = row.sentence;
    parts.push(
      stale ? fill(m.lastKnown, { words: said.charAt(0).toLowerCase() + said.slice(1) }) : said,
    );
  }
  const rules = alerts.rules.join(", ");
  if (alerts.state === "firing") parts.push(fill(m.alertFiring, { rules }));
  else if (alerts.state === "acknowledged") parts.push(fill(m.alertAcknowledged, { rules }));
  else parts.push(m.noAlert);
  if (box.action !== null && row === null) {
    parts.push(
      fill(m.actionName, {
        action: actionWords(box.action),
        time: shortTime(box.action.up_at, clock),
      }),
    );
  }
  return parts.join(" ");
}
</script>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { display } from "../../display";
import MetricGauge from "../Gauge.vue";
import ProgressLine from "../Progress.vue";

// The listeners and attributes the map gives (click, keys, focus, the
// node's id) go to the button, not to the wrapping group.
defineOptions({ name: "MapBox", inheritAttrs: false });

const props = defineProps<{
  box: MapBox;
  /** Its top-left corner on the drawing, and its width. */
  x: number;
  y: number;
  w: number;
  geometry: NodeGeometry;
  /** Each metric's reading as the gauges hold it; null before any. */
  readings: Readonly<Record<string, GaugeReading | null>>;
  alerts: BoxAlerts;
  selected: boolean;
  /** The attention pulse of a live alert message. */
  attention: boolean;
  stale: boolean;
  /** The game's instant and tick, for the action's progress. */
  clock: string;
  tick: number;
  /** The roving tabindex: 0 on the map's one Tab stop, -1 elsewhere. */
  tabindex: number;
  /** Where it stands in a game with sites; null without sites. */
  site?: BoxSite | null;
}>();

const emit = defineEmits<{
  /** The gauges' stack's height without the progress row: what the layout sizes boxes by. */
  measured: [height: number];
}>();

const g = computed(() => props.geometry);
const metrics = computed(() => Object.keys(props.box.metrics));
const busy = computed(() => props.box.action !== null);
const onSite = computed(() => props.site?.onSite === true);
const row = computed(() =>
  onSite.value ? arrayRow(props.box.action, props.site?.array, props.clock, props.tick) : null,
);
const projection = computed(() => display.value === "projection");
// A site box's row keeps room for its words' second line and its bar,
// used or not, so the layout never moves with a state (Map: Array row).
const twoLines = { minHeight: "calc(2 * var(--text-xs) * var(--leading-tight))" };
const unused = { visibility: "hidden" } as const;

// Gap in span, held as the gauge holds it (screens/game, Gauge Values:
// Held value): set by the last frame with a new sample.
const gaps = ref<Record<string, boolean>>({});
watch(
  () => props.readings,
  (readings) => {
    const next = { ...gaps.value };
    for (const metric of metrics.value) {
      const r = readings[metric] ?? null;
      if (r === null || r.last === null) next[metric] = false;
      else if (r.samples > 0) next[metric] = r.nodata_minutes > 0;
    }
    gaps.value = next;
  },
  { immediate: true },
);

// Vertical places: the header band, the label, the size line, then the
// stack of gauges and progress (ui_common.css 5.1).
const labelTop = computed(() => g.value.headH + g.value.s2);
const subTop = computed(() => labelTop.value + g.value.md * g.value.lead + g.value.s1);
const stackTop = computed(() => subTop.value + g.value.xs * g.value.lead + g.value.s2);
const baseline = (top: number, size: number) => top + size * 0.85;

const stack = useTemplateRef<HTMLElement>("stack");
const progress = useTemplateRef<HTMLElement>("progress");
const stackH = ref(0);
let observer: ResizeObserver | undefined;

function measure(): void {
  const el = stack.value;
  if (el === null) return;
  const h = el.getBoundingClientRect().height / scaleOf(el);
  stackH.value = h;
  // A site box keeps its progress row's room, used or not.
  const p = onSite.value ? null : progress.value;
  const rest = p === null ? h : h - p.getBoundingClientRect().height / scaleOf(el) - g.value.s2;
  emit("measured", Math.max(0, rest));
}

/** The drawing's scale on screen: a measured height is in screen pixels. */
function scaleOf(el: HTMLElement): number {
  const svg = el.closest("svg");
  if (svg === null) return 1;
  const box = svg.viewBox.baseVal;
  const shown = svg.getBoundingClientRect().width;
  return box === null || box.width === 0 || shown === 0 ? 1 : shown / box.width;
}

onMounted(() => {
  measure();
  if (typeof ResizeObserver !== "undefined" && stack.value !== null) {
    observer = new ResizeObserver(() => measure());
    observer.observe(stack.value);
  }
});
onBeforeUnmount(() => observer?.disconnect());
watch(busy, () => queueMicrotask(measure), { flush: "post" });

const notMonitoredH = computed(() => g.value.xs * g.value.lead);
/** The plain "not monitored" line, in place of the stack: a box off any site, idle, with no metric. */
const plainNotMonitored = computed(
  () => metrics.value.length === 0 && !busy.value && !onSite.value,
);
const height = computed(() => {
  const body = plainNotMonitored.value ? notMonitoredH.value : stackH.value;
  return Math.round(stackTop.value + body + g.value.nodePad);
});

const selectPath = computed(() => {
  const o = g.value.selectOff;
  const L = g.value.selectArm;
  const x0 = -o;
  const y0 = -o;
  const x1 = props.w + o;
  const y1 = height.value + o;
  return (
    `M${x0} ${y0 + L}V${y0}H${x0 + L}M${x1 - L} ${y0}H${x1}V${y0 + L}` +
    `M${x1} ${y1 - L}V${y1}H${x1 - L}M${x0 + L} ${y1}H${x0}V${y1 - L}`
  );
});

const glyph = computed(() => {
  if (props.alerts.state === "firing") return messages.data.alertFiring;
  if (props.alerts.state === "acknowledged") return messages.data.alertAcknowledged;
  return "";
});

const name = computed(() =>
  boxName(
    props.box,
    props.readings,
    gaps.value,
    props.alerts,
    props.clock,
    props.stale,
    props.site ?? null,
    row.value,
  ),
);

const sizeLine = computed(() =>
  fill(m.sizeLine, {
    size: props.box.size.id,
    vcpu: props.box.size.vcpu,
    ram: memory(props.box.size.ram_mb),
  }),
);

const progressName = computed(() =>
  props.box.action === null
    ? ""
    : fill(m.progressName, { action: actionWords(props.box.action), label: props.box.label }),
);
const progressText = computed(() =>
  props.box.action === null
    ? ""
    : fill(m.upAt, { time: shortTime(props.box.action.up_at, props.clock) }),
);
</script>

<!-- The button holds the box's shapes; its words and gauges are drawn
     over it in a sibling group, hidden from assistive technology, so the
     button's visible text is none and its name is the accessible name
     alone (WCAG 2.5.3 counts visible text inside a named button). -->
<template>
  <g :data-box="box.id" :transform="`translate(${x} ${y})`">
    <g
      v-bind="$attrs"
      class="map-box-hit"
      role="button"
      :tabindex="tabindex"
      :aria-label="name"
      :aria-pressed="selected ? 'true' : 'false'"
      :data-selected="selected ? 'true' : undefined"
      :data-alert="alerts.state ?? undefined"
      :data-new="attention ? 'true' : undefined"
      :data-busy="busy ? 'true' : undefined"
      :data-stale="stale ? 'true' : undefined"
    >
      <rect
        class="map-attention"
        :x="-geometry.attentionOff"
        :y="-geometry.attentionOff"
        :width="w + 2 * geometry.attentionOff"
        :height="height + 2 * geometry.attentionOff"
        :rx="geometry.radiusSm"
      />
      <rect
        class="map-focus"
        :x="-geometry.focusOff"
        :y="-geometry.focusOff"
        :width="w + 2 * geometry.focusOff"
        :height="height + 2 * geometry.focusOff"
        :rx="geometry.radiusMd"
      />
      <path class="map-select" :d="selectPath" />
      <rect class="map-box" :width="w" :height="height" :rx="geometry.radiusSm" />
      <rect class="map-box-head" x="1" y="1" :width="w - 2" :height="geometry.headH - 1" />
    </g>
    <g aria-hidden="true" pointer-events="none">
      <text
        class="map-kind"
        :x="geometry.nodePad"
        :y="geometry.headH / 2"
        dominant-baseline="central"
        aria-hidden="true"
      >
        {{ box.kind.toUpperCase() }}
      </text>
      <text
        v-if="glyph"
        class="map-glyph-alert"
        :x="w - geometry.nodePad"
        :y="geometry.headH / 2"
        text-anchor="end"
        dominant-baseline="central"
        aria-hidden="true"
      >
        {{ glyph }}
      </text>
      <text
        class="map-name"
        :x="geometry.nodePad"
        :y="baseline(labelTop, geometry.md)"
        aria-hidden="true"
      >
        {{ box.label }}
      </text>
      <text
        class="map-sub"
        :x="geometry.nodePad"
        :y="baseline(subTop, geometry.xs)"
        aria-hidden="true"
      >
        {{ sizeLine }}
      </text>
      <text
        v-if="plainNotMonitored"
        class="map-sub"
        :x="geometry.nodePad"
        :y="baseline(stackTop, geometry.xs)"
        aria-hidden="true"
      >
        {{ m.notMonitored }}
      </text>
      <foreignObject
        v-else
        :x="geometry.nodePad"
        :y="stackTop"
        :width="Math.max(0, w - 2 * geometry.nodePad)"
        :height="Math.max(stackH, 1)"
      >
        <div ref="stack" class="stack">
          <span v-if="metrics.length === 0 && onSite" class="map-progress-label">{{
            m.notMonitored
          }}</span>
          <MetricGauge
            v-for="metric in metrics"
            :key="metric"
            :label="metricLabel(metric)"
            :reading="readings[metric] ?? null"
            :alert="alerts.metrics[metric]?.state ?? null"
            :nodata-alert="alerts.metrics[metric]?.nodata === true"
            :stale="stale"
            aria-hidden="true"
          />
          <div v-if="row !== null" class="map-progress" aria-hidden="true">
            <span class="map-progress-label" data-row="array" :style="twoLines"
              >{{ projection ? row.short : row.words }}{{ row.end === null ? "" : m.separator
              }}<span v-if="row.end !== null" class="map-progress-end">{{ row.end }}</span></span
            >
            <ProgressLine
              v-if="row.bar !== null"
              :from="row.bar.from"
              :to="row.bar.to"
              :at="row.bar.at"
              :label="progressName"
              :value-text="row.sentence"
            />
            <div v-else class="progress" :style="unused"></div>
          </div>
          <div
            v-else-if="box.action !== null"
            ref="progress"
            class="map-progress"
            aria-hidden="true"
          >
            <span class="map-progress-label" :style="onSite ? twoLines : undefined">{{
              actionWords(box.action)
            }}</span>
            <ProgressLine
              :from="box.action.started_tick"
              :to="box.action.done_tick"
              :at="tick"
              :label="progressName"
              :value-text="progressText"
            />
          </div>
          <div v-else-if="onSite" class="map-progress" aria-hidden="true">
            <span class="map-progress-label" data-row="array" :style="twoLines"></span>
            <div class="progress" :style="unused"></div>
          </div>
        </div>
      </foreignObject>
    </g>
  </g>
</template>
