<script setup lang="ts">
// The Lanes view's strands (screens/lanes, Strands; Route on the Map;
// ui_common.css 5.8), in place of each line's path: one strand per group
// of traffic sources crossing a line, side by side and centred on the
// line's path, each at the same width (nothing in the player's view says
// how much a lane carries), with the decorative dots of motion.md's Lane
// dots travelling along them. A workload's lane starts at a box, so its
// strand has a stub into the box's left edge. While a route is shown,
// every strand not on it is dimmed and the route is drawn over them, one
// path per call, with its places on the boxes it reaches; while a box
// filters the lanes, the strands of groups with no lane through it are
// dimmed. Not interactive: the panel and the map's description say what
// it shows.
import { computed } from "vue";
import type { Lane } from "../../lanes";
import {
  dotDistances,
  dotDistancesToEnd,
  lineShape,
  pathLength,
  pointAt,
  roundedPath,
  type PlacedLine,
  type PlacedNode,
  type Point,
} from "./layout";
import {
  callsOf,
  offsetPath,
  offsetsOf,
  placesOf,
  strandsOf,
  throughBox,
  type GroupId,
} from "./lanesView";

defineOptions({ name: "MapStrands" });

const props = defineProps<{
  /** The map's lines, as drawn. */
  lines: readonly PlacedLine[];
  /** The player view's lanes, and each one's group. */
  lanes: readonly Lane[];
  groups: readonly GroupId[];
  /** The placed boxes, by id. */
  placed: ReadonlyMap<string, PlacedNode>;
  /** The lanes whose route is shown, by index; none: no route. */
  shown: readonly number[];
  /** The selected box, which filters the lanes; null: none. */
  box: string | null;
  /** The distance between two strands' centres (--lane-w + --lane-gap). */
  step: number;
  /** An entry stub's length (--space-4). */
  stub: number;
  /** The arrow's length (--space-2), --map-line-radius, and the order mark's type (--text-xs, --space-1). */
  arrow: number;
  radius: number;
  xs: number;
  s1: number;
  /** --flow-dot-gap and --flow-dot-r, and how far the first dot stands from the line's start. */
  dotGap: number;
  dotR: number;
  phase: number;
}>();

const through = computed(() => new Set(throughBox(props.lanes, props.box ?? "")));
const throughGroups = computed(() => new Set([...through.value].map((i) => props.groups[i])));
const shownSet = computed(() => new Set(props.shown));
const routing = computed(() => props.shown.length > 0);

/** Whether a strand of these lanes and this group is dimmed. */
function dimmed(group: GroupId, lanes: readonly number[]): boolean {
  if (routing.value) return !lanes.some((i) => shownSet.value.has(i));
  if (props.box !== null) return !throughGroups.value.has(group);
  return false;
}

// @spec-link [[rule_lanes_exist_without_monitoring]]
const drawn = computed(() =>
  props.lines.map((line) => {
    const shape = lineShape(line.points, props.arrow, line.both === true);
    const strands = strandsOf(props.lanes, props.groups, line);
    const offsets = offsetsOf(strands.length, props.step);
    return {
      key: `${line.from}>${line.to}`,
      strands: strands.map((s, i) => {
        const points = offsetPath(shape.drawn, offsets[i] ?? 0);
        const dim = dimmed(s.group, s.lanes);
        return {
          group: s.group,
          dim,
          d: roundedPath(points, line.fan ? 0 : props.radius),
          dots: routing.value && !dim ? [] : dotsOf(points, line.fan, s.forward, s.backward, dim),
        };
      }),
    };
  }),
);

/** A strand's dots: its lanes' own direction, a second train when it is used both ways. */
// @spec-link [[rule_dots_decorative_until_monitored]]
function dotsOf(
  points: readonly Point[],
  fan: boolean,
  forward: boolean,
  backward: boolean,
  still: boolean,
): Point[] {
  const length = pathLength(points);
  const phase = still ? 0 : props.phase;
  const at = fan ? dotDistancesToEnd : dotDistances;
  const along = (offset: number) => at(length, props.dotGap, offset);
  const out: Point[] = [];
  if (forward) out.push(...along(phase).map((d) => pointAt(points, d)));
  if (backward) {
    const second = forward ? (phase + props.dotGap / 2) % props.dotGap : phase;
    out.push(...along(second).map((d) => pointAt(points, length - d)));
  }
  return out;
}

/** The boxes some lane starts at, with no one calling them: their entry stub. */
const stubs = computed(() => {
  const seen = new Map<string, number[]>();
  props.lanes.forEach((lane, i) => {
    const first = lane.route[0];
    if (first === undefined || first.from !== undefined) return;
    seen.set(first.box, [...(seen.get(first.box) ?? []), i]);
  });
  return [...seen.entries()].flatMap(([box, lanes]) => {
    const at = props.placed.get(box);
    if (at === undefined) return [];
    const y = at.y + at.h / 2;
    return [
      {
        box,
        d: `M${at.x - props.stub} ${y}L${at.x} ${y}`,
        group: props.groups[lanes[0] as number] as GroupId,
        dim: dimmed(props.groups[lanes[0] as number] as GroupId, lanes),
      },
    ];
  });
});

const calls = computed(() => callsOf(props.lanes, props.shown));

/** One path per call of the shown route: its line's points, or the box's stub. */
// @spec-link [[rule_lanes_exist_without_monitoring]]
const route = computed(() =>
  calls.value.flatMap((c, i) => {
    const step = c.step;
    if (step.from === undefined) {
      const at = props.placed.get(step.box);
      if (at === undefined) return [];
      const y = at.y + at.h / 2;
      return [{ key: i, d: `M${at.x - props.stub} ${y}L${at.x} ${y}` }];
    }
    const line = props.lines.find(
      (l) =>
        (l.from === step.from && l.to === step.box) || (l.from === step.box && l.to === step.from),
    );
    return line === undefined
      ? []
      : [{ key: i, d: roundedPath(line.points, line.fan ? 0 : props.radius) }];
  }),
);

/** The order marks: each box the route reaches, its call places, at its top left corner. */
const orders = computed(() =>
  [...placesOf(calls.value).entries()].flatMap(([box, text]) => {
    const at = props.placed.get(box);
    if (at === undefined) return [];
    const w = text.length * 0.62 * props.xs + 2 * props.s1;
    const h = props.xs * 1.3 + props.s1;
    return [{ box, text, x: at.x - w, y: at.y - h, w, h }];
  }),
);
</script>

<template>
  <g aria-hidden="true" class="lane-strands">
    <g v-for="l in drawn" :key="l.key" class="lane-line">
      <path
        v-for="s in l.strands"
        :key="s.group"
        class="lane-strand"
        :data-group="s.group"
        :data-dim="s.dim ? 'true' : undefined"
        :d="s.d"
      />
    </g>
    <path
      v-for="s in stubs"
      :key="`stub-${s.box}`"
      class="lane-strand"
      :data-group="s.group"
      :data-dim="s.dim ? 'true' : undefined"
      :d="s.d"
    />
    <template v-for="l in drawn" :key="`dots-${l.key}`">
      <template v-for="s in l.strands" :key="s.group">
        <circle
          v-for="(p, i) in s.dots"
          :key="i"
          class="lane-dot"
          :data-group="s.group"
          :data-dim="s.dim ? 'true' : undefined"
          :cx="p.x"
          :cy="p.y"
          :r="dotR"
        />
      </template>
    </template>
    <path
      v-for="r in route"
      :key="`route-${r.key}`"
      class="lane-strand"
      data-route="true"
      :d="r.d"
    />
    <g
      v-for="o in orders"
      :key="`order-${o.box}`"
      class="lane-order"
      :data-box="o.box"
      :transform="`translate(${o.x} ${o.y})`"
    >
      <rect :width="o.w" :height="o.h" :rx="s1" />
      <text
        class="lane-order-text"
        :x="o.w / 2"
        :y="o.h / 2"
        text-anchor="middle"
        dominant-baseline="central"
      >
        {{ o.text }}
      </text>
    </g>
  </g>
</template>
