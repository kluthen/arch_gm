<script setup lang="ts">
// The lanes panel (screens/lanes, Lanes Panel; Lanes Through a Box; Focus
// and Keyboard; States): docked at the map region's left in the Lanes
// view, the lanes listed by traffic source (a segment's head row with its
// journeys, the workloads, the third parties' lanes), each with its
// swatch, its name, a "Show route" button and its reading slot, where a
// sensor's reading will stand and where every lane says "⊘ not monitored".
// One route is shown at a time, in words under its row (and on the map,
// the screen's). A box selected narrows the list to the lanes through it.
// It shows no number: a lane has none in the player's view. Showing a
// route, switching the colours or narrowing the list changes nothing in
// the game, so every control is there in every mode.
// @spec-link [[rule_lanes_exist_without_monitoring]]
// @spec-link [[rule_dots_decorative_until_monitored]]
// @spec-link [[rule_on_screen_definitions_from_lexicon]]
// @spec-link [[rule_watching_is_read_only]]
import { computed, useId } from "vue";
import { useLateLoading } from "../../loading";
import { fill, messages } from "../../messages";
import ControlTip from "../ControlTip.vue";
import TermTip from "../TermTip.vue";
import type { Lane } from "../../lanes";
import { callsOf, type GroupId, type GroupMode, type Row, type Rows } from "./lanesView";

defineOptions({ name: "LanesPanel" });

const props = defineProps<{
  lanes: readonly Lane[];
  /** Each lane's group, for the swatches. */
  groups: readonly GroupId[];
  rows: Rows;
  mode: GroupMode;
  /** The key of the row whose route is shown; null: none. */
  shown: string | null;
  /** The selected box and its label: the list narrows to its lanes. */
  box: { id: string; label: string } | null;
  /** The lanes through the selected box, by index. */
  through: ReadonlySet<number>;
  collapsed: boolean;
  /** A box's, a segment's or a third party's label, by id. */
  labelOf: (id: string) => string;
  /** The player view's lanes are loading, or could not be read. */
  loading: boolean;
  failed: boolean;
  /** Shown data is not current. */
  stale: boolean;
  /** What a failed part's Try again waits with; null: it reads. */
  wait: string | null;
}>();

const emit = defineEmits<{
  mode: [mode: GroupMode];
  show: [row: Row];
  collapse: [];
  showAll: [];
  hide: [];
  escape: [];
  tryAgain: [];
}>();

const m = messages.map.lanes;
const id = useId();
const late = useLateLoading(() => props.loading);

/** A row's swatch group: the segment's under "Colour by segment"; none on a head whose journeys carry theirs. */
function swatch(row: Row, journeys: readonly Row[] = []): GroupId | null {
  if (row.kind === "segment" && props.mode === "journey" && journeys.length > 0) return null;
  return props.groups[row.lanes[0] as number] ?? null;
}

function isShown(row: Row): boolean {
  return props.shown === row.key;
}

function outside(row: Row): boolean {
  return props.box !== null && !isShown(row) && !row.lanes.some((i) => props.through.has(i));
}

/** A segment's head stays when one of its journeys does (or its route is shown). */
function headOutside(entry: { head: Row; journeys: readonly Row[] }): boolean {
  if (props.box === null) return false;
  return (
    outside(entry.head) &&
    entry.journeys.every((j) => outside(j)) &&
    !entry.journeys.some((j) => isShown(j))
  );
}

const customersShown = computed(() => props.rows.customers.some((c) => !headOutside(c)));
const internalShown = computed(() => props.rows.internal.some((r) => !outside(r)));
const thirdShown = computed(() => props.rows.third.some((r) => !outside(r)));
const anyShown = computed(() => customersShown.value || internalShown.value || thirdShown.value);

/** The workloads' rows then the third parties', each group under its caption. */
const workloads = computed(() => [...props.rows.internal, ...props.rows.third]);

/** Whether a workload row opens its group's caption: the first of its kind, the group shown. */
function captioned(row: Row): boolean {
  const first = (row.kind === "internal" ? props.rows.internal : props.rows.third)[0];
  return first === row && (row.kind === "internal" ? internalShown.value : thirdShown.value);
}

function nameOf(row: Row): string {
  return fill(m.showRouteOf, { name: row.name });
}

/** A shown row's route in words: one line per call, its depth the call's (screens/lanes, Route in words). */
function words(row: Row): { text: string; depth: number; kind: "source" | "journey" | "call" }[] {
  const out: { text: string; depth: number; kind: "source" | "journey" | "call" }[] = [];
  const first = props.lanes[row.lanes[0] as number] as Lane;
  if (first.source.kind !== "internal") {
    out.push({ text: fill(m.routeFrom, { source: first.source.label }), depth: 0, kind: "source" });
  }
  const journeys = row.kind === "segment" && row.lanes.length > 1;
  for (const lane of row.lanes) {
    const l = props.lanes[lane] as Lane;
    if (journeys) {
      out.push({ text: l.label ?? l.source.label, depth: 0, kind: "journey" });
    }
    for (const c of callsOf(props.lanes, [lane])) {
      const from = c.step.from;
      const sourceCall = from === undefined || from === l.source.id;
      out.push({
        text: sourceCall
          ? fill(m.routeStep, { n: c.place, box: props.labelOf(c.step.box) })
          : fill(m.routeStepFrom, {
              n: c.place,
              box: props.labelOf(c.step.box),
              from: props.labelOf(from),
            }),
        depth: c.step.depth,
        kind: "call",
      });
    }
  }
  return out;
}

/**
 * Escape on a pressed "Show route" hides the route, focus staying; in the
 * panel elsewhere the game screen's order applies: a selected box is
 * deselected, which clears the filter.
 */
function onKey(event: KeyboardEvent): void {
  if (event.key !== "Escape") return;
  const pressed =
    event.target instanceof Element && event.target.closest('.lane-show[aria-pressed="true"]');
  if (pressed) {
    event.preventDefault();
    event.stopPropagation();
    emit("hide");
  } else if (props.box !== null) {
    event.preventDefault();
    emit("escape");
  }
}
</script>

<template>
  <div
    class="lanes-panel"
    :data-collapsed="collapsed ? 'true' : undefined"
    :data-stale="stale ? 'true' : undefined"
    @keydown="onKey"
  >
    <div class="lanes-head">
      <h2 class="caps">
        <TermTip term="lane">{{ m.head }}</TermTip>
      </h2>
      <ControlTip class="contents" :text="collapsed ? m.head : m.collapse">
        <template #default="{ describedBy }">
          <button
            type="button"
            class="btn btn-quiet btn-sm"
            :aria-label="collapsed ? m.expandLabel : m.collapseLabel"
            :aria-expanded="collapsed ? 'false' : 'true'"
            :aria-controls="`${id}-list`"
            :aria-describedby="describedBy"
            @click="emit('collapse')"
          >
            {{ collapsed ? "›" : "‹" }}
          </button>
        </template>
      </ControlTip>
      <div class="view-switch seg-control" role="group" :aria-label="m.colourBy">
        <button
          type="button"
          class="seg-option"
          :aria-pressed="mode === 'segment' ? 'true' : 'false'"
          @click="emit('mode', 'segment')"
        >
          {{ m.bySegment }}
        </button>
        <button
          type="button"
          class="seg-option"
          :aria-pressed="mode === 'journey' ? 'true' : 'false'"
          @click="emit('mode', 'journey')"
        >
          {{ m.byJourney }}
        </button>
      </div>
    </div>
    <div v-if="box !== null" class="lanes-filter">
      <span>{{ fill(m.through, { box: box.label }) }}</span>
      <button type="button" class="btn btn-quiet btn-sm" @click="emit('showAll')">
        {{ m.showAll }}
      </button>
    </div>
    <div v-if="loading" :id="`${id}-list`" class="stack lanes-loading">
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <p v-if="late" class="loading-line">{{ messages.loading }}</p>
    </div>
    <div v-else-if="failed" :id="`${id}-list`" class="load-error">
      <p>{{ m.loadError }}</p>
      <button
        type="button"
        class="btn"
        :aria-disabled="wait !== null ? 'true' : undefined"
        :aria-describedby="wait !== null ? `${id}-wait` : undefined"
        @click="wait === null && emit('tryAgain')"
      >
        {{ messages.tryAgain }}
      </button>
      <p v-if="wait !== null" :id="`${id}-wait`" class="field-hint">{{ wait }}</p>
    </div>
    <ol v-else :id="`${id}-list`" class="lanes-list" :aria-label="m.listLabel">
      <li v-if="lanes.length === 0" class="lanes-empty">{{ m.empty }}</li>
      <li v-else-if="!anyShown" class="lanes-empty">
        {{ fill(m.noneThrough, { box: box?.label ?? "" }) }}
      </li>
      <template v-else>
        <li v-if="customersShown" class="lanes-group-caption">{{ m.captionCustomers }}</li>
        <template v-for="entry in rows.customers" :key="entry.head.key">
          <li
            class="lane-row"
            :data-key="entry.head.key"
            :data-outside="headOutside(entry) ? 'true' : undefined"
            :data-stale="stale ? 'true' : undefined"
          >
            <svg
              v-if="swatch(entry.head, entry.journeys) !== null"
              class="lane-swatch"
              viewBox="0 0 24 8"
              aria-hidden="true"
            >
              <path
                class="lane-strand"
                :data-group="swatch(entry.head, entry.journeys)"
                d="M0 4H24"
              />
            </svg>
            <span v-else class="lane-swatch" aria-hidden="true"></span>
            <span class="lane-name">{{ entry.head.label }}</span>
            <button
              type="button"
              class="btn btn-quiet btn-sm lane-show"
              :aria-pressed="isShown(entry.head) ? 'true' : 'false'"
              :aria-label="nameOf(entry.head)"
              @click="emit('show', entry.head)"
            >
              {{ m.showRoute }}
            </button>
            <div class="lane-reading">{{ messages.map.notMonitored }}</div>
            <ol v-if="isShown(entry.head)" class="lane-route-words">
              <li
                v-for="(w, i) in words(entry.head)"
                :key="i"
                :data-depth="w.depth"
                :data-kind="w.kind"
              >
                {{ w.text }}
              </li>
            </ol>
          </li>
          <li
            v-for="j in entry.journeys"
            :key="j.key"
            class="lane-row"
            data-depth="1"
            :data-key="j.key"
            :data-outside="outside(j) || headOutside(entry) ? 'true' : undefined"
            :data-stale="stale ? 'true' : undefined"
          >
            <svg
              v-if="swatch(j) !== null"
              class="lane-swatch"
              viewBox="0 0 24 8"
              aria-hidden="true"
            >
              <path class="lane-strand" :data-group="swatch(j)" d="M0 4H24" />
            </svg>
            <span class="lane-name">{{ j.label }}</span>
            <button
              type="button"
              class="btn btn-quiet btn-sm lane-show"
              :aria-pressed="isShown(j) ? 'true' : 'false'"
              :aria-label="nameOf(j)"
              @click="emit('show', j)"
            >
              {{ m.showRoute }}
            </button>
            <div class="lane-reading">{{ messages.map.notMonitored }}</div>
            <ol v-if="isShown(j)" class="lane-route-words">
              <li v-for="(w, i) in words(j)" :key="i" :data-depth="w.depth" :data-kind="w.kind">
                {{ w.text }}
              </li>
            </ol>
          </li>
        </template>
        <template v-for="r in workloads" :key="r.key">
          <li v-if="captioned(r)" class="lanes-group-caption">
            {{ r.kind === "internal" ? m.captionInternal : m.captionThird }}
          </li>
          <li
            class="lane-row"
            :data-key="r.key"
            :data-outside="outside(r) ? 'true' : undefined"
            :data-stale="stale ? 'true' : undefined"
          >
            <svg class="lane-swatch" viewBox="0 0 24 8" aria-hidden="true">
              <path class="lane-strand" :data-group="swatch(r)" d="M0 4H24" />
            </svg>
            <span class="lane-name">{{ r.label }}</span>
            <button
              type="button"
              class="btn btn-quiet btn-sm lane-show"
              :aria-pressed="isShown(r) ? 'true' : 'false'"
              :aria-label="nameOf(r)"
              @click="emit('show', r)"
            >
              {{ m.showRoute }}
            </button>
            <div class="lane-reading">{{ messages.map.notMonitored }}</div>
            <ol v-if="isShown(r)" class="lane-route-words">
              <li v-for="(w, i) in words(r)" :key="i" :data-depth="w.depth" :data-kind="w.kind">
                {{ w.text }}
              </li>
            </ol>
          </li>
        </template>
      </template>
    </ol>
  </div>
</template>
