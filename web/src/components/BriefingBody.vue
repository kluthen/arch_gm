<script setup lang="ts">
// A briefing's text, its customers and its objectives, as the page and the
// drawer show them (screens/briefing, Briefing Text; The Customers Part;
// Objective Wording). The text is plain: shown by interpolation only, one
// p per paragraph (blank lines part them), a single line break a space
// (briefingText).
// @spec-link [[rule_game_created_only_on_start]]
// @spec-link [[rule_objective_on_or_during]]
import { computed } from "vue";
import { briefingParagraphs } from "../briefingText";
import { fill, messages } from "../messages";
import { objectiveWords, type ObjectiveScenario, type ObjectiveSpec } from "../objectives";
import TermTip from "./TermTip.vue";
import WordsText from "./WordsText.vue";

const props = defineProps<{
  briefing: string;
  objectives: readonly ObjectiveSpec[];
  scenario: ObjectiveScenario;
  /** The customers part's segments, as the source gives them. */
  segments?: readonly {
    readonly id: string;
    readonly label: string;
    readonly kind: string;
    readonly utc_offset: string;
  }[];
  /** Where the part is: the page's follows an h2, the drawer's an h3. */
  part: "text" | "customers" | "objectives";
}>();

const b = messages.briefing;
const kinds = messages.map.segmentKindNames;

const paragraphs = computed(() => briefingParagraphs(props.briefing));

// The source's segments, in its order: the listing's active at the start,
// or the game's state's active ones. A kind this version does not know
// shows as given, in .data.
const segments = computed(() =>
  (props.segments ?? []).map((s) => ({
    id: s.id,
    label: s.label,
    kind: kinds[s.kind],
    unknownKind: s.kind,
    offset: s.utc_offset,
  })),
);
</script>

<template>
  <div v-if="part === 'text'" class="prose">
    <p v-for="(p, i) in paragraphs" :key="i">{{ p }}</p>
  </div>
  <template v-else-if="part === 'customers'">
    <p class="ink-2">
      {{ b.customersLeadBefore }}<TermTip term="segment">{{ b.customersLeadSegment }}</TermTip
      >{{ b.customersLeadMiddle }}<TermTip term="local time">{{ b.customersLeadLocalTime }}</TermTip
      >{{ b.customersLeadAfter }}
    </p>
    <ul class="stack" data-part="segment-list">
      <li v-for="s in segments" :key="s.id">
        <span class="ink-1">{{ s.label }}</span>
        <span v-if="s.kind !== undefined" class="ink-2">{{
          fill(b.segmentLine, { kind: s.kind, offset: s.offset })
        }}</span>
        <span v-else class="ink-2"
          >{{ ": " }}<span class="data">{{ s.unknownKind }}</span
          >{{ fill(b.segmentLineUnknownKind, { offset: s.offset }) }}</span
        >
      </li>
    </ul>
  </template>
  <ol v-else class="stack list-numbered">
    <li v-for="o in objectives" :key="o.index" class="ink-1">
      <WordsText :words="objectiveWords(o, scenario)" />
    </li>
  </ol>
</template>
