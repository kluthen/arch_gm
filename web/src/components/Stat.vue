<script setup lang="ts">
// A labelled figure (ui_common.css 4.6; screens/game, Rail: Summary): its
// label (a term, marked by the using screen in the label slot), its value
// as the screen's Formats wrote it, and an optional sub-line. A figure,
// never a button. No data is "⊘ no data", never a zero; while the data is
// not current the label gains " · last known". It reads in order as its
// label, value and sub-line: "Cash $800.00 overdraft $0.00".
import { computed, useId } from "vue";
import { messages } from "../messages";

defineOptions({ name: "DataStat" });

// @spec-link [[rule_no_data_never_looks_like_zero]]
const props = defineProps<{
  /** The label's words; the label slot replaces them (a term). */
  label?: string;
  /** The figure, already written by the Formats; null for no data. */
  value: string | null;
  /** The sub-line's words; the sub slot replaces them. */
  sub?: string;
  /** The screen marks data as not current (Reconnecting). */
  stale?: boolean;
  /** The result's large figure (.stat-lg). */
  large?: boolean;
}>();

const slots = defineSlots<{ label?(): unknown; sub?(): unknown }>();

const id = useId();
const hasSub = computed(() => props.sub !== undefined || slots.sub !== undefined);
// @spec-link [[rule_ui_accessibility]]
const labelledBy = computed(() =>
  [`${id}-label`, `${id}-value`, ...(hasSub.value ? [`${id}-sub`] : [])].join(" "),
);
</script>

<!-- @spec-link [[rule_no_data_never_looks_like_zero]] -->
<!-- @spec-link [[rule_ui_accessibility]] -->
<template>
  <div
    class="stat"
    :class="{ 'stat-lg': large }"
    role="group"
    :aria-labelledby="labelledBy"
    :data-stale="stale ? 'true' : undefined"
    :data-state="value === null ? 'nodata' : undefined"
  >
    <span :id="`${id}-label`" class="stat-label"
      ><slot name="label">{{ label }}</slot
      ><template v-if="stale">{{ messages.data.lastKnown }}</template></span
    >
    <span :id="`${id}-value`" class="stat-value">{{ value ?? messages.data.noData }}</span>
    <span v-if="hasSub" :id="`${id}-sub`" class="stat-sub"
      ><slot name="sub">{{ sub }}</slot></span
    >
  </div>
</template>
