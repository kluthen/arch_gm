<script setup lang="ts">
// A briefing's text, its customers, its sites and its objectives, as the
// page and the drawer show them (screens/briefing, Briefing Text; The
// Customers Part; The Sites Part; Objective Wording). The text is plain:
// shown by interpolation only, one
// p per paragraph (blank lines part them), a single line break a space
// (briefingText).
// @spec-link [[rule_game_created_only_on_start]]
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[rule_scenarios_listing]]
import { computed } from "vue";
import { briefingParagraphs } from "../briefingText";
import { amount, span } from "../format";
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
  /** The sites part's sites, as the source gives them; a local time only where it has one. */
  sites?: readonly {
    readonly id: string;
    readonly label: string;
    readonly kind: string;
    readonly utc_offset?: string;
    readonly travel: { readonly time: number; readonly cost: string };
    readonly remote_hands: { readonly cost: string } | null;
    readonly contractor: { readonly cost: string } | null;
  }[];
  /** Where the player starts: a site's id, or null for elsewhere. */
  startedAt?: string | null;
  /** Where the part is: the page's follows an h2, the drawer's an h3. */
  part: "text" | "customers" | "sites" | "objectives";
}>();

const b = messages.briefing;
const kinds = messages.map.segmentKindNames;
const siteKinds = messages.map.siteKindNames;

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

// The source's sites, in its order (the scenario's): each figure as sent,
// a cost written by the Formats, a travel time as a span.
const sites = computed(() => {
  const money = (decimal: string) => amount(decimal, props.scenario.currency);
  const intervention = (doer: { readonly cost: string } | null) =>
    doer === null ? b.siteNone : fill(b.sitePerIntervention, { cost: money(doer.cost) });
  return (props.sites ?? []).map((s) => ({
    id: s.id,
    label: s.label,
    kind: siteKinds[s.kind],
    unknownKind: s.kind,
    offset: s.utc_offset,
    travel: fill(b.siteTravelValue, { time: span(s.travel.time), cost: money(s.travel.cost) }),
    remoteHands: intervention(s.remote_hands),
    contractor: intervention(s.contractor),
  }));
});

/** The site the player starts on, by its label; null when elsewhere. */
const startSite = computed(() => {
  const at = props.startedAt ?? null;
  if (at === null) return null;
  return props.sites?.find((s) => s.id === at)?.label ?? at;
});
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
  <template v-else-if="part === 'sites'">
    <p class="ink-2">
      {{ b.sitesLeadBefore }}<TermTip term="on site">{{ b.sitesLeadOnSite }}</TermTip
      >{{ b.sitesLeadAfter }}
    </p>
    <ul class="stack" data-part="site-list">
      <li v-for="(s, i) in sites" :key="s.id" class="stack">
        <p>
          <span class="ink-1">{{ s.label }}</span><span class="ink-2"
            >{{ b.siteLineSep }}<template v-if="s.kind !== undefined">{{ s.kind }}</template
            ><span v-else class="data">{{ s.unknownKind }}</span
            ><template v-if="s.offset !== undefined">{{
              fill(b.siteLineOffset, { offset: s.offset })
            }}</template></span
          >
        </p>
        <dl class="facts data">
          <dt>{{ b.siteTravel }}</dt>
          <dd>{{ s.travel }}</dd>
          <dt>
            <TermTip v-if="i === 0" term="remote hands">{{ b.siteRemoteHands }}</TermTip><template
              v-else
              >{{ b.siteRemoteHands }}</template
            >
          </dt>
          <dd>{{ s.remoteHands }}</dd>
          <dt>
            <TermTip v-if="i === 0" term="contractor">{{ b.siteContractor }}</TermTip><template
              v-else
              >{{ b.siteContractor }}</template
            >
          </dt>
          <dd>{{ s.contractor }}</dd>
        </dl>
      </li>
    </ul>
    <p data-part="start-place">
      <template v-if="startSite === null">{{ b.startElsewhere }}</template><template v-else
        >{{ b.startAtBefore }}<span class="ink-1">{{ startSite }}</span
        >{{ b.startAtAfter }}</template
      >
    </p>
  </template>
  <ol v-else class="stack list-numbered">
    <li v-for="o in objectives" :key="o.index" class="ink-1">
      <WordsText :words="objectiveWords(o, scenario)" />
    </li>
  </ol>
</template>
