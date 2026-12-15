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
  /** --map-head-h-compact: the compact form's header band. */
  readonly headHCompact: number;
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

/** What a box says of itself beyond its readings: where it stands and what its storage costs. */
export interface BoxWords {
  /** The box stands on a site: object storage is then a NAS. */
  readonly onSite: boolean;
  /** Cloud object storage's price, "$0.023 per GB-month"; null where the costs do not give it. */
  readonly price: string | null;
}

/** A box's kind in words: object storage in the cloud, a NAS on a site; any other kind its id. */
export function kindWord(kind: string, onSite: boolean): string {
  if (kind !== "object_storage") return kind;
  return onSite ? m.nas : m.objectStorage;
}

/** A capacity in GB, "8 TB" from a terabyte up. */
export function capacityText(gb: number): string {
  if (gb < 1000) return fill(m.gigabytes, { n: gb });
  return fill(m.terabytes, { n: Math.round(gb / 100) / 10 });
}

/** A cloud object storage's price line: "$0.023 per GB-month". */
export function priceLine(symbol: string, price: string): string {
  return fill(m.pricePerGbMonth, { price: `${symbol}${price}` });
}

/** The box's size line: its size, vCPU and memory; object storage's price, or a NAS's size and capacity. */
export function sizeWords(box: MapBox, words: BoxWords): string {
  if (box.kind !== "object_storage") {
    return fill(m.sizeLine, {
      size: box.size.id,
      vcpu: box.size.vcpu,
      ram: memory(box.size.ram_mb),
    });
  }
  if (!words.onSite) return words.price ?? "";
  const capacity = box.capacity_gb === undefined ? "" : capacityText(box.capacity_gb);
  return capacity === "" ? box.size.id : `${box.size.id}${m.separator}${capacity}`;
}

/** An object storage box's first sentence: "Backups, object storage, in the cloud, $0.023 per GB-month." */
function storageName(box: MapBox, site: BoxSite | null, words: BoxWords): string {
  const bits = [box.label, kindWord(box.kind, words.onSite)];
  if (site !== null) bits.push(site.where);
  if (words.onSite) {
    bits.push(fill(m.sizeName, { size: box.size.id }));
    if (box.capacity_gb !== undefined) bits.push(capacityText(box.capacity_gb));
  } else if (words.price !== null) {
    bits.push(words.price);
  }
  return `${bits.join(", ")}.`;
}

/** The metric's short label: "CPU", "MEM", "DISK". */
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
  /** The row's words without their glyph, for the accessible name. */
  readonly said?: string;
  /** The end carries its own separator and never leaves one hanging (a restore row's). */
  readonly joined?: boolean;
}

/** A restore, a test or a partial restore writing into a box, as the map's row reads it. */
export interface RestoreRowInput {
  readonly kind: "restore" | "partial" | "test" | "image";
  readonly paused: boolean;
  /** The restore's reported progress, 0 to 1: never a share of time. */
  readonly progress: number;
  /** The server's expected end; none while paused or when not known. */
  readonly end: string | null;
}

/**
 * The restore row (screens/game, Map: Restore row): the backup tool's
 * report of the restore, its end the server's projection marked "≈"; a
 * paused restore says no end and never why. A bar of the restore's own
 * progress, never of time.
 */
export function restoreRow(restore: RestoreRowInput, clock: string): ArrayRow {
  const kinds = {
    restore: {
      words: m.restoring,
      short: m.restoringShort,
      paused: m.restorePaused,
      said: m.restoringSaid,
      saidPaused: m.restorePausedSaid,
    },
    image: {
      words: m.restoring,
      short: m.restoringShort,
      paused: m.restorePaused,
      said: m.restoringSaid,
      saidPaused: m.restorePausedSaid,
    },
    partial: {
      words: m.partialRestore,
      short: m.partialShort,
      paused: m.partialPaused,
      said: m.partialSaid,
      saidPaused: m.partialPausedSaid,
    },
    test: {
      words: m.testingCopy,
      short: m.testingShort,
      paused: m.testPaused,
      said: m.testingSaid,
      saidPaused: m.testPausedSaid,
    },
  }[restore.kind];
  const percent = Math.round(restore.progress * 100);
  const time = restore.paused || restore.end === null ? null : clockTime(restore.end, clock);
  const words = restore.paused ? kinds.paused : kinds.words;
  const said = restore.paused ? kinds.saidPaused : kinds.said;
  return {
    said,
    words,
    short: restore.paused ? kinds.paused : kinds.short,
    end: time === null ? null : `${m.separator}${fill(m.endsApprox, { time })}`,
    joined: true,
    bar: { from: 0, to: 1, at: restore.progress },
    sentence:
      time === null
        ? fill(m.restoreName, { words: said, percent })
        : fill(m.restoreNameEnd, { words: said, percent, time }),
  };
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
  words: BoxWords = { onSite: false, price: null },
): string {
  const size = {
    label: box.label,
    kind: box.kind,
    size: box.size.id,
    vcpu: box.size.vcpu,
    ram: memory(box.size.ram_mb),
  };
  const parts = [
    box.kind === "object_storage"
      ? storageName(box, site, words)
      : site === null
        ? fill(m.boxName, size)
        : fill(m.boxNameSited, { ...size, where: site.where }),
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
  /** Cloud object storage's price line, from the costs block; null where it gives none. */
  price?: string | null;
  /** A restore or a test writing into this box, from the state or the latest frame. */
  restore?: RestoreRowInput | null;
  /** The compact form (Map: Compact form): kind tag and glyph, label, one mini gauge per metric, a bar. */
  compact?: boolean;
  /** A durability game's server or database keeps room for a restore's row. */
  restoreRoom?: boolean;
}>();

const emit = defineEmits<{
  /** The gauges' stack's height without the progress row: what the layout sizes boxes by. */
  measured: [height: number];
}>();

const g = computed(() => props.geometry);
const onSite = computed(() => props.site?.onSite === true);
const keepsRow = computed(() => onSite.value || props.restoreRoom === true);
const words = computed<BoxWords>(() => ({ onSite: onSite.value, price: props.price ?? null }));
/**
 * The box as the map reads it, whatever the state's metrics hold (Map:
 * Gauges): cloud object storage has no capacity to fill, and no basic
 * sensor gives its disk's busy share, so it is always "not monitored"; a
 * NAS has no CPU queue and no memory model, so it keeps DISK alone.
 */
const shown = computed<MapBox>(() => {
  if (props.box.kind !== "object_storage") return props.box;
  if (!onSite.value) return { ...props.box, metrics: {} };
  const { disk } = props.box.metrics;
  return { ...props.box, metrics: disk === undefined ? {} : { disk } };
});
const metrics = computed(() => Object.keys(shown.value.metrics));
const busy = computed(() => props.box.action !== null || props.restore != null);
// A restore's row takes the place of the array row and of the box's own
// action; a reinstall by the restore button is the reinstall row, unchanged.
const restoreShown = computed(
  () =>
    props.restore != null &&
    props.box.action?.kind !== "reinstall" &&
    props.box.action?.kind !== "boot",
);
const row = computed(() => {
  if (restoreShown.value && props.restore != null) return restoreRow(props.restore, props.clock);
  if (props.box.encrypted === true && props.box.action === null) {
    return {
      words: m.encrypted,
      short: m.encrypted,
      end: null,
      bar: null,
      sentence: m.encryptedName,
      said: "Encrypted",
    } satisfies ArrayRow;
  }
  return onSite.value
    ? arrayRow(props.box.action, props.site?.array, props.clock, props.tick)
    : null;
});
const barPaused = computed(() => restoreShown.value && props.restore?.paused === true);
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
const headH = computed(() => (props.compact === true ? g.value.headHCompact : g.value.headH));
const labelTop = computed(() => headH.value + g.value.s2);
const subTop = computed(() => labelTop.value + g.value.md * g.value.lead + g.value.s1);
const stackTop = computed(() =>
  props.compact === true
    ? labelTop.value + g.value.md * g.value.lead + g.value.s2
    : subTop.value + g.value.xs * g.value.lead + g.value.s2,
);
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
  // The compact form keeps its bar's room, used or not: all of it is at rest.
  if (props.compact === true) {
    emit("measured", Math.max(0, h));
    return;
  }
  // A site box keeps its progress row's room, used or not.
  const p = keepsRow.value ? null : progress.value;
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
// A form change swaps the stack's element: observe the new one.
watch(
  () => props.compact,
  () => {
    observer?.disconnect();
    if (stack.value !== null) observer?.observe(stack.value);
    measure();
  },
  { flush: "post" },
);

const notMonitoredH = computed(() => g.value.xs * g.value.lead);
/** The plain "not monitored" line, in place of the stack: a box off any site, idle, with no metric. */
const plainNotMonitored = computed(
  () => props.compact !== true && metrics.value.length === 0 && !busy.value && !onSite.value,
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
    shown.value,
    props.readings,
    gaps.value,
    props.alerts,
    props.clock,
    props.stale,
    props.site ?? null,
    row.value,
    words.value,
  ),
);

/** The kind tag: object storage's "OBJECT STORAGE" in the cloud, a NAS's "NAS" on a site. */
const kindTag = computed(() => kindWord(props.box.kind, onSite.value).toUpperCase());

/** The label cut with an ellipsis where it does not fit the compact box's width. */
const compactLabel = computed(() => {
  const room = Math.max(1, Math.floor((props.w - 2 * g.value.nodePad) / (g.value.md * 0.6)));
  const label = props.box.label;
  return label.length <= room ? label : `${label.slice(0, Math.max(1, room - 1))}…`;
});

/** The compact box's bar: a running action's, or a site box's array row's. */
const compactBar = computed(() => {
  if (row.value?.bar != null) return row.value.bar;
  const a = props.box.action;
  return a === null ? null : { from: a.started_tick, to: a.done_tick, at: props.tick };
});

const sizeLine = computed(() => sizeWords(props.box, words.value));

const progressName = computed(() => {
  if (restoreShown.value) {
    return fill(m.progressName, {
      action: row.value?.said ?? row.value?.words ?? "",
      label: props.box.label,
    });
  }
  return props.box.action === null
    ? ""
    : fill(m.progressName, { action: actionWords(props.box.action), label: props.box.label });
});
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
      :data-form="compact === true ? 'compact' : undefined"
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
      <rect class="map-box-head" x="1" y="1" :width="w - 2" :height="headH - 1" />
    </g>
    <g aria-hidden="true" pointer-events="none">
      <text
        class="map-kind"
        :x="geometry.nodePad"
        :y="headH / 2"
        dominant-baseline="central"
        aria-hidden="true"
      >
        {{ kindTag }}
      </text>
      <text
        v-if="glyph"
        class="map-glyph-alert"
        :x="w - geometry.nodePad"
        :y="headH / 2"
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
        {{ compact === true ? compactLabel : box.label }}
      </text>
      <foreignObject
        v-if="compact === true"
        :x="geometry.nodePad"
        :y="stackTop"
        :width="Math.max(0, w - 2 * geometry.nodePad)"
        :height="Math.max(stackH, 1)"
      >
        <div ref="stack" class="stack">
          <div class="gauge-mini-row">
            <span v-if="metrics.length === 0" class="map-progress-label">{{ m.notMonitored }}</span>
            <MetricGauge
              v-for="metric in metrics"
              :key="metric"
              mini
              :label="metricLabel(metric)"
              :reading="readings[metric] ?? null"
              :alert="alerts.metrics[metric]?.state ?? null"
              :nodata-alert="alerts.metrics[metric]?.nodata === true"
              :stale="stale"
              aria-hidden="true"
            />
          </div>
          <div class="map-progress" aria-hidden="true">
            <ProgressLine
              v-if="compactBar !== null"
              :from="compactBar.from"
              :to="compactBar.to"
              :at="compactBar.at"
              :label="progressName"
              :value-text="row?.sentence ?? progressText"
            />
            <div v-else class="progress" :style="unused"></div>
          </div>
        </div>
      </foreignObject>
      <text
        v-if="compact !== true"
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
        v-else-if="compact !== true"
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
          <div v-if="row !== null" ref="progress" class="map-progress" aria-hidden="true">
            <span class="map-progress-label" data-row="array" :style="twoLines"
              >{{ projection ? row.short : row.words
              }}{{ row.end === null || row.joined === true ? "" : m.separator
              }}<span v-if="row.end !== null" class="map-progress-end">{{ row.end }}</span></span
            >
            <ProgressLine
              v-if="row.bar !== null"
              :from="row.bar.from"
              :to="row.bar.to"
              :at="row.bar.at"
              :label="progressName"
              :value-text="row.sentence"
              :paused="barPaused"
            />
            <div v-else class="progress" :style="unused"></div>
          </div>
          <div
            v-else-if="box.action !== null"
            ref="progress"
            class="map-progress"
            aria-hidden="true"
          >
            <span class="map-progress-label" :style="keepsRow ? twoLines : undefined">{{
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
          <div v-else-if="keepsRow" class="map-progress" aria-hidden="true">
            <span class="map-progress-label" data-row="array" :style="twoLines"></span>
            <div class="progress" :style="unused"></div>
          </div>
        </div>
      </foreignObject>
    </g>
  </g>
</template>
