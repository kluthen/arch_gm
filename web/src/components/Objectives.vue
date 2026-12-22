<script setup lang="ts">
// The objectives (screens/game, Rail: Objectives), always on screen: each
// in the briefing's words, numbered as on the briefing, with its status
// as the frames give it, in a chip with its glyph and word.
// @spec-link [[req_ui_game_screen]]
import { computed } from "vue";
import { useGameScreen } from "../gameScreen";
import { fill, messages } from "../messages";
import { objectiveWords } from "../objectives";
import TermTip from "./TermTip.vue";
import WordsText from "./WordsText.vue";

defineOptions({ name: "GameObjectives" });

const g = messages.game;
const { model } = useGameScreen();

const CHIP = {
  pending: "chip-neutral",
  met: "chip-ok",
  failed: "chip-crit",
  unresolved: "chip-neutral",
} as const;

// @spec-link [[rule_ui_reads_player_view_only]]
const rows = computed(() => {
  const state = model.state;
  if (state === null) return null;
  const scenario = {
    start: state.start,
    end: state.end,
    currency: state.scenario.currency,
    segments: state.segments,
  };
  return state.objectives.map((o, i) => {
    const words = objectiveWords(o, scenario);
    return {
      key: o.index,
      words,
      chip: CHIP[o.status],
      status: g.objectiveStatus[o.status],
      name: fill(g.objectiveName, {
        n: i + 1,
        objective: `${words.text}${words.data ?? ""}${words.tail ?? ""}`,
        status: g.objectiveStatusWord[o.status],
      }),
    };
  });
});
</script>

<template>
  <section class="panel" data-region="rail-objectives" aria-labelledby="rail-objectives-heading">
    <h2 id="rail-objectives-heading" class="panel-head">
      <TermTip term="objective">{{ g.objectivesHeading }}</TermTip>
    </h2>
    <ol v-if="rows" class="stack list-numbered">
      <li v-for="row in rows" :key="row.key" :aria-label="row.name">
        <div class="spread">
          <span class="text-sm ink-1"><WordsText :words="row.words" /></span>
          <span class="chip" :class="row.chip">{{ row.status }}</span>
        </div>
      </li>
    </ol>
    <div v-else class="stack">
      <div class="skeleton"></div>
      <div class="skeleton"></div>
    </div>
  </section>
</template>
