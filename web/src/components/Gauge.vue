<script lang="ts">
// A box's metric as the stream gives it (ui_common.css 4.7; screens/game,
// Gauge Values): the fill from 0 to the frame's last value, the whisker
// from its minimum to its maximum, "⊘ no data" on a hatched track for no
// data, never 0%. It changes at once, with no tween (motion.md, Never
// Animated).
import { fill, messages } from "../messages";
import { percent, percentRange } from "../format";

/** An observable's reading in a frame (the stream's frame.observables). */
export interface GaugeReading {
  readonly last: number | null;
  readonly min: number | null;
  readonly max: number | null;
  /** The samples taken in the frame's span; 0 repeats the latest sample. */
  readonly samples: number;
  /** The span's minutes whose sample was no data. */
  readonly nodata_minutes: number;
}

/**
 * The gauge's sentence, as the box's accessible name says it (screens/game,
 * Box accessible name): "CPU 23%, range 18 to 31%", "CPU no data", with
 * ", with minutes of no data" for a gap in the span, and opened by "Last
 * known" while the data is not current.
 */
export function gaugeSentence(
  label: string,
  reading: GaugeReading | null,
  options: { gap?: boolean; stale?: boolean } = {},
): string {
  let sentence: string;
  if (reading === null || reading.last === null) {
    sentence = fill(messages.data.gaugeNoData, { label });
  } else {
    sentence = fill(messages.data.gaugeValue, { label, value: percent(reading.last) });
    if (reading.min !== null && reading.max !== null) {
      sentence += fill(messages.data.gaugeRange, {
        range: percentRange(reading.min, reading.max),
      });
    }
    if (options.gap === true) sentence += messages.data.gaugeGap;
  }
  return options.stale === true ? fill(messages.data.gaugeLastKnown, { sentence }) : sentence;
}
</script>

<script setup lang="ts">
import { computed, ref, watch } from "vue";

defineOptions({ name: "MetricGauge" });

const props = defineProps<{
  /** The metric's short label: "CPU", "MEM". */
  label: string;
  /** The frame's reading; null before any frame. */
  reading: GaugeReading | null;
  /** A rule on this observable is firing: unacknowledged or acknowledged. */
  alert?: "firing" | "acknowledged" | null;
  /** The rule firing on it is a "no data" rule (its condition =nodata). */
  nodataAlert?: boolean;
  /** The screen marks data as not current (Reconnecting). */
  stale?: boolean;
  /** The compact form's gauge: its label and track, without its value. */
  mini?: boolean;
}>();

const clamp = (v: number) => Math.min(100, Math.max(0, v));

// @spec-link [[rule_no_data_never_looks_like_zero]]
const noData = computed(() => props.reading === null || props.reading.last === null);

// Held value: a frame with no new sample (samples 0) repeats the latest
// sample, so the gap mark stays as the last frame with a sample left it.
const heldGap = ref(false);
watch(
  () => props.reading,
  (reading) => {
    if (reading === null) heldGap.value = false;
    else if (reading.samples > 0) heldGap.value = reading.nodata_minutes > 0;
  },
  { immediate: true },
);
const gap = computed(() => !noData.value && heldGap.value);

const state = computed(() => {
  if (noData.value) return "nodata";
  return props.alert ? "alert" : undefined;
});

const glyph = computed(() => {
  if (noData.value || !props.alert) return "";
  return props.alert === "firing" ? messages.data.alertFiring : messages.data.alertAcknowledged;
});

// @spec-link [[rule_no_data_never_looks_like_zero]]
const value = computed(() => {
  const last = props.reading?.last ?? null;
  if (last === null) return messages.data.noData;
  return glyph.value === "" ? percent(last) : `${glyph.value} ${percent(last)}`;
});

// @spec-link [[rule_gauge_shows_last_and_band]]
const fillStyle = computed(() => ({ width: `${clamp(props.reading?.last ?? 0)}%` }));

// @spec-link [[rule_gauge_shows_last_and_band]]
const whiskerStyle = computed(() => {
  const min = clamp(props.reading?.min ?? 0);
  const max = clamp(props.reading?.max ?? min);
  return { left: `${min}%`, width: `${Math.max(0, max - min)}%` };
});

// @spec-link [[rule_ui_accessibility]]
const name = computed(() =>
  gaugeSentence(props.label, props.reading, { gap: gap.value, stale: props.stale === true }),
);
</script>

<template>
  <div
    class="gauge"
    :class="{ 'gauge-mini': mini === true }"
    role="img"
    :aria-label="name"
    :data-state="state"
    :data-alert="noData && nodataAlert ? 'true' : undefined"
    :data-gap="gap ? 'true' : undefined"
    :data-stale="stale ? 'true' : undefined"
  >
    <span class="gauge-label" aria-hidden="true">{{ label }}</span>
    <span class="gauge-track" aria-hidden="true">
      <span v-if="!noData" class="gauge-fill" :style="fillStyle"></span>
      <span v-if="!noData" class="gauge-whisker" :style="whiskerStyle"></span>
    </span>
    <span class="gauge-value" aria-hidden="true">{{ value }}</span>
  </div>
</template>
