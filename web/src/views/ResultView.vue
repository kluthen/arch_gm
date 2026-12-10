<script setup lang="ts">
// The result at /games/{id}/result (screens/result; flows/game-end): won
// or lost and why, each objective's status, the customers by segment and
// the money at the end. At a live end it shows the result the end message
// brought, handed by the game screen, with no read; otherwise it reads the
// game's state, then, for an ended game, its result. Every figure is the
// result's: the page writes them, never computes one.
// @spec-link [[rule_ui_shows_result_at_end]]
// @spec-link [[rule_end_of_game_result]]
// @spec-link [[rule_customers_not_won_tracked]]
// @spec-link [[user_story_learner_resumes_a_game]]
// @spec-link [[rule_ui_reads_player_view_only]]
import { computed, nextTick, onMounted, onUnmounted, ref, useTemplateRef, watch } from "vue";
import * as api from "../api/client";
import { ApiError, Unreachable, requestError } from "../api/client";
import type { State } from "../api/types.gen";
import TermTip from "../components/TermTip.vue";
import Stat from "../components/Stat.vue";
import UnreachableBanner from "../components/UnreachableBanner.vue";
import WordsText from "../components/WordsText.vue";
import { amount, minuteInstant, oneDecimal, wholeNumber } from "../format";
import { useLateLoading } from "../loading";
import { fill, messages } from "../messages";
import { objectiveWords } from "../objectives";
import {
  isObjectiveStatus,
  outcomeLong,
  takeResult,
  type ResultGame,
  type ShownResult,
} from "../outcome";
import { followLink, pathOf, showWrongAddress } from "../router";
import { ServerWatch } from "../unreachable";

const props = defineProps<{ game: string }>();

const r = messages.result;

type Phase = "loading" | "shown" | "error" | "not-ended" | "not-found";

const handed = takeResult(props.game);
const phase = ref<Phase>(handed === undefined ? "loading" : "shown");
const state = ref<ResultGame | null>(handed?.state ?? null);
const result = ref<ShownResult | null>(handed?.result ?? null);
const late = useLateLoading(() => phase.value === "loading");

// --- Reading ----------------------------------------------------------------

/** A failed read: unreachable keeps the loading frame under the banner. */
function failed(err: unknown): void {
  const error = requestError(err);
  if (error instanceof Unreachable) {
    phase.value = "loading";
    server.lost();
    return;
  }
  if (error instanceof ApiError && error.code === "forbidden_origin") {
    showWrongAddress();
    return;
  }
  if (error instanceof ApiError && error.code === "no_such_game") {
    phase.value = "not-found";
    return;
  }
  phase.value = "error";
}

/** Reads the game's state, then, for an ended game, its result. */
async function load(): Promise<void> {
  phase.value = "loading";
  let read: State;
  try {
    read = await api.getGame(props.game);
  } catch (err) {
    state.value = null;
    failed(err);
    return;
  }
  state.value = read;
  if (read.status !== "ended") {
    phase.value = "not-ended";
    return;
  }
  try {
    const answer = await api.getResult(props.game);
    if (answer === null) {
      phase.value = "not-ended";
      return;
    }
    result.value = answer;
    phase.value = "shown";
  } catch (err) {
    failed(err);
  }
}

const server = new ServerWatch(
  async () => {
    try {
      await api.getGame(props.game);
      return true;
    } catch (err) {
      return !(requestError(err) instanceof Unreachable);
    }
  },
  // Back: a result not yet shown is read; one shown stays as it is.
  () => {
    if (phase.value !== "shown") void load();
  },
);

// --- What the page shows --------------------------------------------------------

const scenario = computed(() =>
  state.value === null
    ? null
    : {
        start: state.value.start,
        end: state.value.end,
        currency: state.value.scenario.currency,
        segments: state.value.segments,
      },
);

const reason = computed(() => {
  if (result.value === null || state.value === null || scenario.value === null) return [];
  return outcomeLong(result.value, { list: state.value.objectives, scenario: scenario.value });
});

const CHIP = {
  pending: "chip-neutral",
  met: "chip-ok",
  failed: "chip-crit",
  unresolved: "chip-neutral",
} as const;

const objectives = computed(() => {
  if (result.value === null || scenario.value === null) return [];
  const specs = state.value?.objectives ?? [];
  const at = scenario.value;
  return result.value.objectives.map((o) => {
    const spec = specs.find((s) => s.index === o.index) ?? {
      index: o.index,
      kind: o.kind,
      params: {},
    };
    // A status this version does not know shows as its code, neutral.
    const known = isObjectiveStatus(o.status) ? o.status : null;
    return {
      key: o.index,
      words: objectiveWords(spec, at),
      chip: known === null ? "chip-neutral" : CHIP[known],
      status: known === null ? o.status : messages.game.objectiveStatus[known],
      unresolved: known === "unresolved",
    };
  });
});

const segments = computed(() =>
  (result.value?.segments ?? []).map((s) => ({
    ...s,
    name: state.value?.segments.find((x) => x.id === s.id)?.label ?? s.id,
  })),
);

const rows = computed(() => {
  if (scenario.value === null) return [];
  const { currency } = scenario.value;
  const money = (decimal: string) => amount(decimal, currency);
  const list = segments.value;
  return [
    { key: "start", label: r.atStart, values: list.map((s) => wholeNumber(s.customers_start)) },
    { key: "end", label: r.atEnd, values: list.map((s) => wholeNumber(s.customers_end)) },
    {
      key: "won",
      label: r.rowWon,
      term: "customers won",
      values: list.map((s) => wholeNumber(s.won)),
    },
    { key: "unhappy", label: r.lostUnhappy, values: list.map((s) => wholeNumber(s.lost_unhappy)) },
    { key: "other", label: r.lostOther, values: list.map((s) => wholeNumber(s.lost_other)) },
    {
      key: "notwon",
      label: r.notWon,
      term: "customers not won",
      values: list.map((s) => oneDecimal(s.not_won)),
    },
    {
      key: "mrrstart",
      label: r.mrrStart,
      term: "MRR",
      values: list.map((s) => money(s.mrr_start)),
    },
    { key: "mrrend", label: r.mrrEnd, values: list.map((s) => money(s.mrr_end)) },
  ];
});

const won = computed(() => result.value?.outcome === "won");
const outcomeWord = computed(() => (won.value ? r.won : r.lost));

// --- Title and focus -------------------------------------------------------------

const h1 = useTemplateRef<HTMLHeadingElement>("h1");

watch(
  phase,
  async (now) => {
    document.title =
      now === "shown"
        ? fill(r.title, { outcome: outcomeWord.value, game: props.game })
        : messages.app.name;
    if (now === "shown") {
      // On entering, focus goes to the outcome: it is announced first.
      await nextTick();
      h1.value?.focus();
    }
  },
  { immediate: true },
);

onMounted(() => {
  if (phase.value === "loading") void load();
});

onUnmounted(() => server.stop());

const home = "/";
const gamePath = computed(() => pathOf({ name: "game", game: props.game }));
</script>

<template>
  <UnreachableBanner :watch="server.state" @retry="server.retryNow()" />
  <main class="layout-page">
    <template v-if="phase === 'shown' && result && state">
      <header class="stack" data-region="result-context">
        <p class="caps ink-3">
          <TermTip term="result">{{ r.eyebrow }}</TermTip>
        </p>
        <p class="ink-2">
          {{ state.scenario.title }}{{ r.separator }}<span class="data">{{ game }}</span
          >{{ r.separator }}{{ r.ended }}<span class="data">{{ minuteInstant(result.end) }}</span>
        </p>
      </header>
      <section class="stack" data-region="outcome" aria-labelledby="result-outcome">
        <h1
          id="result-outcome"
          ref="h1"
          class="hero-title"
          :class="won ? 'text-ok' : 'text-crit'"
          tabindex="-1"
        >
          <span aria-hidden="true">{{ won ? "● " : "◆ " }}</span>{{ outcomeWord }}
        </h1>
        <p class="text-lg ink-1">
          <template v-for="(part, i) in reason" :key="i"><WordsText :words="part" /></template>
        </p>
      </section>
      <section
        class="stack"
        data-region="result-objectives"
        aria-labelledby="result-objectives-heading"
      >
        <h2 id="result-objectives-heading" class="caps ink-3">
          <TermTip term="objective">{{ r.objectivesHeading }}</TermTip>
        </h2>
        <ol class="stack list-numbered">
          <li v-for="row in objectives" :key="row.key">
            <div class="spread">
              <div class="stack">
                <span class="text-md"><WordsText :words="row.words" /></span>
                <p v-if="row.unresolved" class="ink-2 text-sm">{{ r.unresolvedNote }}</p>
              </div>
              <span class="chip" :class="row.chip">{{ row.status }}</span>
            </div>
          </li>
        </ol>
      </section>
      <section
        class="stack"
        data-region="result-customers"
        aria-labelledby="result-customers-heading"
      >
        <h2 id="result-customers-heading" class="caps ink-3">{{ r.customersHeading }}</h2>
        <table class="data-table" data-region="customers-table">
          <caption class="visually-hidden">
            {{
              r.customersCaption
            }}
          </caption>
          <thead>
            <tr>
              <td></td>
              <!-- Right-aligned over its figures: ui_common.css aligns td.num only. -->
              <th v-for="s in segments" :key="s.id" scope="col" class="num">
                {{ s.name }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows" :key="row.key">
              <th scope="row">
                <TermTip v-if="row.term" :term="row.term">{{ row.label }}</TermTip>
                <template v-else>{{ row.label }}</template>
              </th>
              <td v-for="(value, i) in row.values" :key="i" class="num">{{ value }}</td>
            </tr>
          </tbody>
        </table>
      </section>
      <section class="stack" data-region="result-money" aria-labelledby="result-money-heading">
        <h2 id="result-money-heading" class="caps ink-3">{{ r.moneyHeading }}</h2>
        <div class="cluster">
          <Stat :value="amount(result.cash, state.scenario.currency)" large>
            <template #label
              ><TermTip term="cash">{{ r.cash }}</TermTip></template
            >
          </Stat>
          <Stat
            :label="r.lowest"
            :value="amount(result.lowest_balance, state.scenario.currency)"
            large
          />
          <Stat :value="amount(result.unbilled, state.scenario.currency)" large>
            <template #label
              ><TermTip term="unbilled hosting">{{ r.unbilled }}</TermTip></template
            >
          </Stat>
          <Stat :label="r.mrr" :value="amount(result.mrr, state.scenario.currency)" large />
        </div>
      </section>
      <div class="cluster" data-region="result-actions">
        <a class="btn btn-primary" :href="gamePath" @click="followLink($event, gamePath)">{{
          r.seeFinal
        }}</a>
        <a class="btn" :href="home" @click="followLink($event, home)">{{ r.backToGames }}</a>
      </div>
    </template>

    <template v-else-if="phase === 'loading'">
      <header class="stack">
        <p class="caps ink-3">
          <TermTip term="result">{{ r.eyebrow }}</TermTip>
        </p>
        <div class="skeleton"></div>
      </header>
      <p v-if="late" class="loading-line">{{ messages.loading }}</p>
      <div class="skeleton"></div>
      <div class="stack">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
      </div>
      <div class="stack">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
      </div>
      <div class="stack">
        <div class="skeleton"></div>
      </div>
    </template>

    <template v-else-if="phase === 'error'">
      <header v-if="state" class="stack" data-region="result-context">
        <p class="caps ink-3">
          <TermTip term="result">{{ r.eyebrow }}</TermTip>
        </p>
        <p class="ink-2">
          {{ state.scenario.title }}{{ r.separator }}<span class="data">{{ game }}</span>
        </p>
      </header>
      <p class="load-error">
        {{ r.notLoaded }}
        <button type="button" class="btn" @click="load()">{{ messages.tryAgain }}</button>
      </p>
      <div class="cluster" data-region="result-actions">
        <a class="btn" :href="home" @click="followLink($event, home)">{{ r.backToGames }}</a>
      </div>
    </template>

    <template v-else-if="phase === 'not-ended'">
      <p class="empty-state">{{ r.notEnded }}</p>
      <div class="cluster" data-region="result-actions">
        <a class="btn" :href="gamePath" @click="followLink($event, gamePath)">{{ r.openGame }}</a>
        <a class="btn" :href="home" @click="followLink($event, home)">{{ r.backToGames }}</a>
      </div>
    </template>

    <template v-else>
      <p class="empty-state">{{ fill(messages.refusals.noSuchGame, { game }) }}</p>
      <div class="cluster" data-region="result-actions">
        <a class="btn" :href="home" @click="followLink($event, home)">{{ r.backToGames }}</a>
      </div>
    </template>
  </main>
</template>
