<script setup lang="ts">
// A line on the map (screens/game, Map: Line, Dots; ui_common.css 5.3):
// from the node a request leaves to the node it reaches, its arrow at the
// receiving end, the "⊘ not monitored" tag above its midpoint, and the
// decorative dots along it, placed at the phase the map's one loop gives.
// A fanned line (Map: Fan-in) runs through its points to the trunk and
// along its last stretch; only the fan's marked line draws the arrow and
// the tag, and its dots stand where the fan's other lines put theirs. In a
// game with sites, the tag centres on the line's stretch outside every
// frame (Map: Lines across frames). A routed line (Map: Waypoints) turns
// with its corners rounded; a line used both ways has an arrow at each
// end; a back line (Map: Back line) is an arc, its tag "↺ ⊘ not monitored"
// at the arc's top, and the tag of a line a cycle runs over has the "↺" too.
// The map draws every line twice over: the lines layer (path, arrows, dots),
// then, after all of them, the labels layer (the tags), so no line is drawn
// over a tag. The compact form draws no tag: the map key and the description say it.
// Not interactive, not focusable; the map's description reads it.
import { computed, onMounted, ref, useTemplateRef, watch } from "vue";
import { messages } from "../../messages";
import { arrowPath, dotsOn, lineShape, roundedPath, tagPoint, type Point } from "./layout";

defineOptions({ name: "MapLine" });

const props = defineProps<{
  /** What this draws: the line itself, or its tag (drawn after every line). */
  layer: "lines" | "labels";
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
  /** Where the tag stands on the line (a routed or a back line); it wins over tagX. */
  tagAt?: Point | undefined;
  /** A back line (data-back). */
  back?: boolean;
  /** Calls run both ways: an arrow at each end. */
  both?: boolean;
  /** The tag carries "↺": a circular dependency's call runs over it. */
  cycle?: boolean;
  /** --map-line-radius: the rounded turn of a routed line. */
  radius?: number;
  /** The Lanes view: its strands replace the line's path and dots; the arrows stay. */
  strands?: boolean;
  /** The compact form: no tag. */
  bare?: boolean;
}>();

const geometry = computed(() => {
  const shape = lineShape(props.points, props.arrow, props.both === true);
  const [a, b] = shape.last;
  // The tag stands over the last stretch's midpoint, or at the x given, on that stretch.
  return { ...shape, mid: props.tagAt ?? tagPoint(a, b, props.tagX) };
});

const linePath = computed(() =>
  roundedPath(geometry.value.drawn, props.fan ? 0 : (props.radius ?? 0)),
);
const arrowD = computed(() => arrowPath(geometry.value.end, geometry.value.base, props.half));
const startArrowD = computed(() =>
  arrowPath(geometry.value.start, geometry.value.startBase, props.half),
);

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

// @spec-link [[rule_dots_decorative_until_monitored]]
const dots = computed(() =>
  dotsOn(geometry.value, props.dotGap, props.phase, props.fan, props.both === true).map((p) => ({
    cx: p.x,
    cy: p.y,
  })),
);
</script>

<!-- @spec-link [[rule_dots_decorative_until_monitored]] -->
<template>
  <g aria-hidden="true">
    <path
      v-if="layer === 'lines' && !strands"
      class="map-line"
      :d="linePath"
      :data-fan="fan ? 'true' : undefined"
      :data-back="back ? 'true' : undefined"
    />
    <path v-if="layer === 'lines' && marked" class="map-line-arrow" :d="arrowD" />
    <path
      v-if="layer === 'lines' && both"
      class="map-line-arrow"
      data-end="start"
      :d="startArrowD"
    />
    <rect
      v-if="layer === 'labels' && marked && !bare"
      class="map-line-tag-bg"
      :x="tagBg.x"
      :y="tagBg.y"
      :width="tagBg.width"
      :height="tagBg.height"
    />
    <text
      v-if="layer === 'labels' && marked && !bare"
      ref="tag"
      class="map-line-tag"
      :x="mid.x"
      :y="tagBottom - tagBox.height / 2"
      text-anchor="middle"
      dominant-baseline="central"
    >
      <tspan v-if="back || cycle" class="map-line-tag-back"
        >{{ messages.map.callsBackGlyph }} </tspan>{{ messages.map.notMonitored }}
    </text>
    <circle
      v-for="(dot, i) in layer === 'lines' && !strands ? dots : []"
      :key="i"
      class="map-dot"
      :cx="dot.cx"
      :cy="dot.cy"
      :r="dotR"
    />
  </g>
</template>
