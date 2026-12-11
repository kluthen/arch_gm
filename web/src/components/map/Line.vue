<script setup lang="ts">
// A line on the map (screens/game, Map: Line, Dots; ui_common.css 5.3):
// from the node a request leaves to the node it reaches, its arrow at the
// receiving end, the "⊘ not monitored" tag above its midpoint, and the
// decorative dots along it, placed at the phase the map's one loop gives.
// A fanned line (Map: Fan-in) runs through its points to the trunk and
// along its last stretch; only the fan's marked line draws the arrow and
// the tag, and its dots stand where the fan's other lines put theirs. In a
// game with sites, the tag centres on the line's stretch outside every
// frame (Map: Lines across frames).
// Not interactive, not focusable; the map's description reads it.
// @spec-link [[rule_dots_decorative_until_monitored]]
import { computed, onMounted, ref, useTemplateRef, watch } from "vue";
import { messages } from "../../messages";
import {
  dotDistances,
  dotDistancesToEnd,
  pathLength,
  pointAt,
  shortened,
  type Point,
} from "./layout";

defineOptions({ name: "MapLine" });

const props = defineProps<{
  /** The line's points, from the node a request leaves to the node it reaches. */
  points: readonly Point[];
  /** A fanned line (data-fan), its dots counted from its end. */
  fan: boolean;
  /** It draws the arrow and the tag: every straight line, one line per fan. */
  marked: boolean;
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
  /** Where the tag centres along x, on the last stretch; absent: its midpoint. */
  tagX?: number | undefined;
}>();

const origin = { x: 0, y: 0 };

const geometry = computed(() => {
  const pts = props.points;
  const end = pts[pts.length - 1] ?? origin;
  const before = pts[pts.length - 2] ?? end;
  const dx = end.x - before.x;
  const dy = end.y - before.y;
  const len = Math.hypot(dx, dy) || 1;
  // The drawn line stops at the arrow's base, every line of a fan alike.
  const drawn = shortened(pts, props.arrow);
  const base = drawn[drawn.length - 1] ?? end;
  const last = drawn[drawn.length - 2] ?? base;
  return {
    ux: dx / len,
    uy: dy / len,
    end,
    base,
    drawn,
    length: pathLength(drawn),
    // The tag stands over the last stretch's midpoint, or at the x given,
    // on that stretch.
    mid: tagPoint(last, base, props.tagX),
  };
});

function tagPoint(a: Point, b: Point, x: number | undefined): Point {
  if (x === undefined || b.x === a.x) return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
  return { x, y: a.y + ((b.y - a.y) * (x - a.x)) / (b.x - a.x) };
}

const linePath = computed(() =>
  geometry.value.drawn.map((p, i) => `${i === 0 ? "M" : "L"}${p.x} ${p.y}`).join(""),
);

const arrowPath = computed(() => {
  const { ux, uy, end, base } = geometry.value;
  const h = props.half;
  return `M${end.x} ${end.y}L${base.x - uy * h} ${base.y + ux * h}L${base.x + uy * h} ${base.y - ux * h}Z`;
});

const mid = computed(() => geometry.value.mid);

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
watch(() => [mid.value.x, mid.value.y, props.dotR, props.marked], measureTag, { flush: "post" });

const tagBottom = computed(() => mid.value.y - props.lift);
const tagBg = computed(() => ({
  x: mid.value.x - tagBox.value.width / 2 - props.reach,
  y: tagBottom.value - tagBox.value.height,
  width: tagBox.value.width + 2 * props.reach,
  height: tagBox.value.height,
}));

const dots = computed(() => {
  const { drawn, length } = geometry.value;
  const at = props.fan ? dotDistancesToEnd : dotDistances;
  return at(length, props.dotGap, props.phase).map((d) => {
    const p = pointAt(drawn, d);
    return { cx: p.x, cy: p.y };
  });
});
</script>

<template>
  <g aria-hidden="true">
    <path class="map-line" :d="linePath" :data-fan="fan ? 'true' : undefined" />
    <path v-if="marked" class="map-line-arrow" :d="arrowPath" />
    <rect
      v-if="marked"
      class="map-line-tag-bg"
      :x="tagBg.x"
      :y="tagBg.y"
      :width="tagBg.width"
      :height="tagBg.height"
    />
    <text
      v-if="marked"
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
