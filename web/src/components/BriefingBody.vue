<script setup lang="ts">
// A briefing's text and its objectives, as the page and the drawer show
// them (screens/briefing, Briefing Text; Objective Wording). The text is
// plain: shown by interpolation only, one p per paragraph (blank lines
// part them), a single line break kept.
// @spec-link [[rule_game_created_only_on_start]]
import { computed } from "vue";
import { objectiveWords, type ObjectiveScenario, type ObjectiveSpec } from "../objectives";
import WordsText from "./WordsText.vue";

const props = defineProps<{
  briefing: string;
  objectives: readonly ObjectiveSpec[];
  scenario: ObjectiveScenario;
  /** Where the list is: the page's ol follows an h2, the drawer's an h3. */
  part: "text" | "objectives";
}>();

const paragraphs = computed(() =>
  props.briefing
    .split(/\r?\n[ \t]*(?:\r?\n[ \t]*)+/)
    .map((p) => p.trim())
    .filter((p) => p !== ""),
);
</script>

<template>
  <div v-if="part === 'text'" class="prose">
    <p v-for="(p, i) in paragraphs" :key="i" class="pre-line">{{ p }}</p>
  </div>
  <ol v-else class="stack list-numbered">
    <li v-for="o in objectives" :key="o.index" class="ink-1">
      <WordsText :words="objectiveWords(o, scenario)" />
    </li>
  </ol>
</template>
