<script setup lang="ts">
// A third party on the map (screens/game, Map: Third party; ui_common.css
// 5.5): a node of the first column under the segments, drawn as a segment
// with a dotted outline, its words "THIRD PARTY", its label and "Inbound
// events". It is not a button and takes no focus: the player has nothing
// to do with it; its name is in the map's description and the lanes panel.
// @spec-link [[specification_ui_map_layout_inputs]]
import { messages } from "../../messages";

defineOptions({ name: "MapThirdParty" });

defineProps<{
  label: string;
  /** Its top-left corner on the drawing, and its size. */
  x: number;
  y: number;
  w: number;
  h: number;
  /** The inner geometry (ui_common.css 1.9): padding, text sizes, the gap. */
  nodePad: number;
  xs: number;
  md: number;
  s1: number;
  lead: number;
  radius: number;
}>();

const m = messages.map;
const baseline = (top: number, size: number) => top + size * 0.85;
</script>

<!-- @spec-link [[rule_map_nodes_and_lines]] -->
<template>
  <g class="map-third-party-node" aria-hidden="true" :transform="`translate(${x} ${y})`">
    <rect class="map-third-party" :width="w" :height="h" :rx="radius" />
    <text class="map-kind" :x="nodePad" :y="baseline(nodePad, xs)">{{ m.thirdKind }}</text>
    <text class="map-name" :x="nodePad" :y="baseline(nodePad + xs * lead + s1, md)">
      {{ label }}
    </text>
    <text class="map-sub" :x="nodePad" :y="baseline(nodePad + xs * lead + s1 + md * lead + s1, xs)">
      {{ m.thirdSub }}
    </text>
  </g>
</template>
