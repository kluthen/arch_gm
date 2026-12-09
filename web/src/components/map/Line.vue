<script setup lang="ts">
// A line on the map (screens/game, Map: Line, Dots; ui_common.css 5.3):
// from the node a request leaves to the node it reaches, its arrow at the
// receiving end, the "⊘ not monitored" tag above its midpoint, and the
// decorative dots along it, placed at the phase the map's one loop gives.
// Not interactive, not focusable; the map's description reads it.
// @spec-link [[rule_dots_decorative_until_monitored]]
import { computed, onMounted, ref, useTemplateRef, watch } from "vue";
import { messages } from "../../messages";
import { dotDistances } from "./layout";

defineOptions({ name: "MapLine" });

const props = defineProps<{
  x0: number;
  y0: number;
  x1: number;
  y1: number;
  /** The arrow's length and half-width (--space-2, --space-1). */
  arrow: number;
  half: number;
  /** --map-tag-lift, and the tag background's reach beyond its text (--space-1). */
  lift: number;
  reach: number;
  /** --flow-dot-gap and --flow-dot-r. */
  dotGap: number;
  dotR: number;
  /** How far the first dot stands from the line's start. */
  phase: number;
}>();

const geometry = computed(() => {
  const dx = props.x1 - props.x0;
  const dy = props.y1 - props.y0;
  const len = Math.hypot(dx, dy) || 1;
  const ux = dx / len;
  const uy = dy / len;
  const bx = props.x1 - ux * props.arrow;
  const by = props.y1 - uy * props.arrow;
  return { ux, uy, bx, by, length: Math.max(0, len - props.arrow) };
});

const linePath = computed(() => {
  const { bx, by } = geometry.value;
  return `M${props.x0} ${props.y0}L${bx} ${by}`;
});

const arrowPath = computed(() => {
  const { ux, uy, bx, by } = geometry.value;
  const h = props.half;
  return `M${props.x1} ${props.y1}L${bx - uy * h} ${by + ux * h}L${bx + uy * h} ${by - ux * h}Z`;
});

const mid = computed(() => ({
  x: (props.x0 + geometry.value.bx) / 2,
  y: (props.y0 + geometry.value.by) / 2,
}));

// The tag's box, measured once drawn: its background's bottom
// --map-tag-lift above the line, --space-1 beyond the text on each side.
const tag = useTemplateRef<SVGTextElement>("tag");
const tagBox = ref({ width: 0, height: 0 });
function measureTag(): void {
  const el = tag.value;
  if (el === null || typeof el.getBBox !== "function") return;
  try {
    const b = el.getBBox();
    tagBox.value = { width: b.width, height: b.height + 2 };
  } catch {
    // Not rendered (a hidden map): the tag keeps its last size.
  }
}
onMounted(measureTag);
// Re-measured when the drawing changes (a breakpoint, Projection mode).
watch(() => [props.x0, props.x1, props.y0, props.dotR], measureTag, { flush: "post" });

const tagBottom = computed(() => mid.value.y - props.lift);
const tagBg = computed(() => ({
  x: mid.value.x - tagBox.value.width / 2 - props.reach,
  y: tagBottom.value - tagBox.value.height,
  width: tagBox.value.width + 2 * props.reach,
  height: tagBox.value.height,
}));

const dots = computed(() => {
  const { ux, uy, length } = geometry.value;
  return dotDistances(length, props.dotGap, props.phase).map((d) => ({
    cx: props.x0 + ux * d,
    cy: props.y0 + uy * d,
  }));
});
</script>

<template>
  <g aria-hidden="true">
    <path class="map-line" :d="linePath" />
    <path class="map-line-arrow" :d="arrowPath" />
    <rect
      class="map-line-tag-bg"
      :x="tagBg.x"
      :y="tagBg.y"
      :width="tagBg.width"
      :height="tagBg.height"
    />
    <text
      ref="tag"
      class="map-line-tag"
      :x="mid.x"
      :y="tagBottom - tagBox.height / 2"
      text-anchor="middle"
      dominant-baseline="central"
    >
      {{ messages.map.notMonitored }}
    </text>
    <circle v-for="(dot, i) in dots" :key="i" class="map-dot" :cx="dot.cx" :cy="dot.cy" :r="dotR" />
  </g>
</template>
