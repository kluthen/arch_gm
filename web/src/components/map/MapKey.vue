<script setup lang="ts">
// The map key (screens/game, Map: Map key): the bar under the drawing, a
// `div.map-bar` (ui_common.css 4.41): its legend on the left, the map's
// glyphs with their terms, and "↺ calls back" only on a map with a call
// back to an earlier column; its controls on the right, the view switch
// (Boxes, Lanes), the box form (Boxes view only) and the dots toggle. In
// the Lanes view the legend is the strands': "⊘ not monitored" first, then
// each group present, a swatch and its name.
// It is the map's only place for definitions. The toggle shows the
// player's choice; while the system asks for reduced motion it is
// unpressed and unavailable, with the reason as its tip and description
// (motion.md, Reduced Motion). It changes nothing in the game, so it is
// there in every mode. The legend lists what the map shows and nothing else.
import { messages } from "../../messages";
import type { MapViewName } from "../../gameScreen";
import ControlTip from "../ControlTip.vue";
import TermTip from "../TermTip.vue";
import type { GroupId } from "./lanesView";

defineOptions({ name: "MapKey" });

defineProps<{
  /** The map view drawn: its switch shows it pressed. */
  view: MapViewName;
  /** The Lanes view's legend: the groups present, in order, each with its name. */
  legend: readonly { id: GroupId; name: string }[];
  /** The player's choice: the dots move (pressed) or are stopped. */
  moving: boolean;
  /** The system asks for reduced motion: the dots never move. */
  reduced: boolean;
  /** The map has a call back to an earlier column: the legend says so. */
  callsBack: boolean;
  /** The box form drawn: its control shows it pressed. */
  form: "full" | "compact";
}>();

const emit = defineEmits<{
  toggle: [];
  form: [form: "full" | "compact"];
  view: [view: MapViewName];
}>();

const k = messages.map.key;
</script>

<!-- @spec-link [[rule_dots_decorative_until_monitored]] -->
<!-- @spec-link [[rule_on_screen_definitions_from_lexicon]] -->
<!-- @spec-link [[specification_ui_map_layout_inputs]] -->
<template>
  <div class="map-key map-bar">
    <p v-if="view === 'lanes'" class="map-bar-legend">
      {{ k.notMonitoredGlyph }} <TermTip term="not monitored">{{ k.notMonitored }}</TermTip>{{
        k.separator
      }}<template v-for="item in legend" :key="item.id"
        ><span class="legend-item" :data-group="item.id"
          ><svg class="lane-swatch" viewBox="0 0 24 8" aria-hidden="true">
            <path class="lane-strand" :data-group="item.id" d="M0 4H24" /></svg
          ><TermTip v-if="item.id === 'internal'" term="internal traffic">{{ item.name }}</TermTip
          ><TermTip v-else-if="item.id === 'third'" term="third party">{{ item.name }}</TermTip
          ><template v-else>{{ item.name }}</template></span
        ></template
      >
    </p>
    <p v-else class="map-bar-legend">
      {{ k.noDataGlyph }} <TermTip term="no data">{{ k.noData }}</TermTip>{{ k.separator
      }}{{ k.notMonitoredGlyph }} <TermTip term="not monitored">{{ k.notMonitored }}</TermTip>{{
        k.separator
      }}{{ k.firingGlyph }} <TermTip term="firing">{{ k.firing }}</TermTip>{{ k.separator
      }}{{ k.acknowledgedGlyph }}
      <TermTip term="acknowledge">{{ k.acknowledged }}</TermTip><template v-if="callsBack"
        >{{ k.separator }}{{ k.callsBackGlyph }}
        <TermTip term="circular dependency">{{ k.callsBack }}</TermTip></template
      >
    </p>
    <div class="map-bar-controls">
      <div class="view-switch seg-control" role="group" :aria-label="k.view">
        <button
          type="button"
          class="seg-option"
          :aria-pressed="view === 'boxes' ? 'true' : 'false'"
          @click="emit('view', 'boxes')"
        >
          {{ k.boxes }}
        </button>
        <button
          type="button"
          class="seg-option"
          :aria-pressed="view === 'lanes' ? 'true' : 'false'"
          @click="emit('view', 'lanes')"
        >
          {{ k.lanes }}
        </button>
      </div>
      <div
        v-if="view === 'boxes'"
        class="view-switch seg-control"
        role="group"
        :aria-label="k.form"
      >
        <button
          type="button"
          class="seg-option"
          :aria-pressed="form === 'full' ? 'true' : 'false'"
          @click="emit('form', 'full')"
        >
          {{ k.full }}
        </button>
        <button
          type="button"
          class="seg-option"
          :aria-pressed="form === 'compact' ? 'true' : 'false'"
          @click="emit('form', 'compact')"
        >
          {{ k.compact }}
        </button>
      </div>
      <ControlTip :text="reduced ? k.dotsReduced : ''">
        <template #default="{ describedBy }">
          <button
            type="button"
            class="btn btn-quiet btn-sm"
            :aria-pressed="!reduced && moving ? 'true' : 'false'"
            :aria-disabled="reduced ? 'true' : undefined"
            :aria-describedby="reduced ? describedBy : undefined"
            @click="!reduced && emit('toggle')"
          >
            {{ k.dots }}
          </button>
        </template>
      </ControlTip>
    </div>
  </div>
</template>
