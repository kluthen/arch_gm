<script setup lang="ts">
// A progress line (ui_common.css 4.8): an action's progress from its start
// to its "up at" tick (screens/box-details, Progress bar), or the clock's
// game progress from start to end (.progress-neutral, screens/game, Top
// Bar: Clock). Its fill is the share of game time elapsed between two
// server instants: presentation, drawn, never written. It moves only as
// game time moves, with no animation of its own (motion.md).
import { computed } from "vue";

defineOptions({ name: "ProgressLine" });

// @spec-link [[rule_ui_accessibility]]
const props = defineProps<{
  /** Where it starts, in game time (a tick, or an instant's milliseconds). */
  from: number;
  /** Where it ends, in the same unit. */
  to: number;
  /** The game time now, in the same unit. */
  at: number;
  /** Its accessible name ("Restarting App server"). */
  label: string;
  /** Its words for assistive technology ("Up at 10:42:30 UTC"). */
  valueText?: string;
  /** The clock's game progress: not a state (.progress-neutral). */
  neutral?: boolean;
  /** A restore waiting for a line or its copy's destination: the bar is held where it stopped. */
  paused?: boolean;
}>();

const share = computed(() => {
  const span = props.to - props.from;
  if (span <= 0) return props.at >= props.to ? 1 : 0;
  return Math.min(1, Math.max(0, (props.at - props.from) / span));
});

const fillStyle = computed(() => ({ width: `${share.value * 100}%` }));
</script>

<!-- @spec-link [[rule_ui_accessibility]] -->
<template>
  <div
    class="progress"
    :class="{ 'progress-neutral': neutral }"
    :data-paused="paused === true ? 'true' : undefined"
    role="progressbar"
    :aria-label="label"
    aria-valuemin="0"
    aria-valuemax="100"
    :aria-valuenow="Math.round(share * 100)"
    :aria-valuetext="valueText"
  >
    <div class="progress-fill" :style="fillStyle"></div>
  </div>
</template>
