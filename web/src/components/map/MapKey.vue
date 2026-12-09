<script setup lang="ts">
// The map key (screens/game, Map: Map key): one line under the drawing,
// the map's glyphs with their terms, then the dots toggle. It is the map's
// only place for definitions. The toggle shows the player's choice; while
// the system asks for reduced motion it is unpressed and unavailable, with
// the reason as its tip and description (motion.md, Reduced Motion). It
// changes nothing in the game, so it is there in every mode.
// @spec-link [[rule_dots_decorative_until_monitored]]
// @spec-link [[rule_on_screen_definitions_from_lexicon]]
import { messages } from "../../messages";
import ControlTip from "../ControlTip.vue";
import TermTip from "../TermTip.vue";

defineOptions({ name: "MapKey" });

defineProps<{
  /** The player's choice: the dots move (pressed) or are stopped. */
  moving: boolean;
  /** The system asks for reduced motion: the dots never move. */
  reduced: boolean;
}>();

const emit = defineEmits<{ toggle: [] }>();

const k = messages.map.key;
</script>

<template>
  <p class="map-key text-sm ink-2 nowrap">
    {{ k.noDataGlyph }} <TermTip term="no data">{{ k.noData }}</TermTip>{{ k.separator
    }}{{ k.notMonitoredGlyph }} <TermTip term="not monitored">{{ k.notMonitored }}</TermTip>{{
      k.separator
    }}{{ k.firingGlyph }} <TermTip term="firing">{{ k.firing }}</TermTip>{{ k.separator
    }}{{ k.acknowledgedGlyph }}
    <TermTip term="acknowledge">{{ k.acknowledged }}</TermTip>
    <ControlTip :text="reduced ? k.dotsReduced : ''">
      <template #default="{ describedBy }">
        <button
          type="button"
          class="btn btn-quiet btn-sm ml-2"
          :aria-pressed="!reduced && moving ? 'true' : 'false'"
          :aria-disabled="reduced ? 'true' : undefined"
          :aria-describedby="reduced ? describedBy : undefined"
          @click="!reduced && emit('toggle')"
        >
          {{ k.dots }}
        </button>
      </template>
    </ControlTip>
  </p>
</template>
