<script setup lang="ts">
// The briefing's in-game drawer (screens/briefing, In-game Drawer): the
// game's own scenario, from the player view's state, in the page's order
// without its start section. Non-modal, inside .layout-game-body. The game
// screen places it and its openers; opening it moves focus to its heading;
// Close or Escape in it emits close, and the game screen gives focus back
// to the opener. An Escape a term tip takes first does not reach it.
import { computed, onMounted, useId, useTemplateRef } from "vue";
import type { State } from "../api/types.gen";
import { messages } from "../messages";
import BriefingBody from "./BriefingBody.vue";
import ScenarioDates from "./ScenarioDates.vue";
import TermTip from "./TermTip.vue";

const props = defineProps<{
  /** The game's state, once first read; null until then. */
  game: State | null;
  /** Whether the game is running, by its last known status; null while unknown. */
  running: boolean | null;
}>();
const emit = defineEmits<{ close: [] }>();

const b = messages.briefing;
const headingId = useId();
const heading = useTemplateRef<HTMLHeadingElement>("heading");
// @spec-link [[rule_ui_reads_player_view_only]]
const scenario = computed(() =>
  props.game === null
    ? null
    : {
        start: props.game.start,
        end: props.game.end,
        currency: props.game.scenario.currency,
        segments: props.game.segments,
      },
);

onMounted(() => heading.value?.focus());
</script>

<!-- @spec-link [[specification_ui_v04_store_slices]] -->
<template>
  <div
    id="drawer-briefing"
    class="drawer"
    role="dialog"
    aria-modal="false"
    :aria-labelledby="headingId"
    @keydown.esc="emit('close')"
  >
    <div class="drawer-head">
      <h2 :id="headingId" ref="heading" class="section-title" tabindex="-1">
        <TermTip term="briefing">{{ b.briefingHeading }}</TermTip>
      </h2>
      <button
        type="button"
        class="btn btn-quiet btn-sm"
        :aria-label="b.closeLabel"
        @click="emit('close')"
      >
        {{ b.close }}
      </button>
    </div>
    <div v-if="game === null || scenario === null" class="stack-lg drawer-body">
      <div class="stack">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
      </div>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <div class="skeleton"></div>
    </div>
    <div v-else class="stack-lg drawer-body">
      <p v-if="running === true" class="ink-2">{{ b.running }}</p>
      <div class="stack">
        <h3 class="section-title">{{ game.scenario.title }}</h3>
        <ScenarioDates :start="game.start" :end="game.end" />
      </div>
      <BriefingBody
        part="text"
        :briefing="game.scenario.briefing"
        :objectives="game.objectives"
        :scenario="scenario"
      />
      <template v-if="game.segments.length > 0">
        <h3 class="caps ink-3">
          <TermTip term="customer">{{ b.customersHeading }}</TermTip>
        </h3>
        <BriefingBody
          part="customers"
          :briefing="game.scenario.briefing"
          :objectives="game.objectives"
          :scenario="scenario"
          :segments="game.segments"
        />
      </template>
      <template v-if="(game.sites ?? []).length > 0">
        <h3 class="caps ink-3">
          <TermTip term="site">{{ b.sitesHeading }}</TermTip>
        </h3>
        <BriefingBody
          part="sites"
          :briefing="game.scenario.briefing"
          :objectives="game.objectives"
          :scenario="scenario"
          :sites="game.sites ?? []"
          :started-at="game.player?.started_at ?? null"
        />
      </template>
      <h3 class="caps ink-3">
        <TermTip term="objective">{{ b.objectivesHeading }}</TermTip>
      </h3>
      <BriefingBody
        part="objectives"
        :briefing="game.scenario.briefing"
        :objectives="game.objectives"
        :scenario="scenario"
      />
    </div>
  </div>
</template>
