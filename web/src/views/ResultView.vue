<script setup lang="ts">
// The result at /games/{id}/result (screens/result; flows/game-end): won
// or lost and why, each objective's status, the customers by segment and
// the money at the end. At a live end it shows the result the end message
// brought, handed by the game screen, with no read; otherwise it reads the
// game's state, then, for an ended game, its result. Every figure is the
// result's: the page writes them, never computes one.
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
// @spec-link [[rule_ui_shows_result_at_end]]
// @spec-link [[rule_end_of_game_result]]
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

// The owned hardware's four totals, as the result gives them, in a game
// whose state lists a site; none otherwise.
// @spec-link [[rule_end_of_game_result]]
// @spec-link [[rule_hardware_ledger_entry_kinds]]
const hardwareCosts = computed(() =>
  (state.value?.sites?.length ?? 0) > 0 ? (result.value?.hardware_costs ?? null) : null,
);

// The objectives' names: each segment's label from the game's state, its
// accounts from the result's segment first (a lost one included), then the
// state's.
const scenario = computed(() => {
  if (state.value === null) return null;
  const ended = result.value?.segments ?? [];
  return {
    start: state.value.start,
    end: state.value.end,
    currency: state.value.scenario.currency,
    segments: state.value.segments.map((s) => {
      const first = ended.find((x) => x.id === s.id)?.accounts ?? [];
      const rest = (s.accounts ?? []).filter((a) => !first.some((x) => x.id === a.id));
      return { id: s.id, label: s.label, kind: s.kind, accounts: [...first, ...rest] };
    }),
  };
});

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

// Each segment of the result, in its order: its label from the game's
// state, its kind in words (the first self-serve and the first contract
// column mark theirs as a term).
const segments = computed(() => {
  const list = result.value?.segments ?? [];
  const firstOf = (kind: string) => list.find((s) => s.kind === kind)?.id;
  return list.map((s) => ({
    ...s,
    name: state.value?.segments.find((x) => x.id === s.id)?.label ?? s.id,
    kindWords:
      s.kind === "self_serve"
        ? {
            text: r.kindSelfServe,
            after: "",
            term: firstOf("self_serve") === s.id ? "self-serve" : undefined,
          }
        : s.kind === "contract"
          ? {
              text: r.kindContract,
              after: r.kindContractAfter,
              term: firstOf("contract") === s.id ? "contract segment" : undefined,
            }
          : undefined,
  }));
});

/** A row label's parts, some marked as a term. */
type LabelPart = { readonly text: string; readonly term?: string };

type ResultSegment = NonNullable<ShownResult>["segments"][number];

// @spec-link [[rule_customers_not_won_tracked]]
const rows = computed(() => {
  if (scenario.value === null) return [];
  const { currency } = scenario.value;
  const money = (decimal: string) => amount(decimal, currency);
  const list = segments.value;
  // A count the result's segment carries, or null where it carries none
  // (not applicable): the UI goes by the fields given, never by the kind.
  const counted = (get: (s: ResultSegment) => number | undefined) =>
    list.map((s) => {
      const n = get(s);
      return n === undefined ? null : wholeNumber(n);
    });
  const row = (key: string, label: LabelPart[], values: (string | null)[]) => ({
    key,
    label,
    values,
  });
  return [
    row(
      "start",
      [{ text: r.atStart }],
      counted((s) => s.customers_start),
    ),
    row(
      "end",
      [{ text: r.atEnd }],
      counted((s) => s.customers_end),
    ),
    row(
      "won",
      [{ text: r.rowWon, term: "customers won" }],
      counted((s) => s.won),
    ),
    row(
      "acquisition",
      [{ text: r.wonAcquisitionBefore }, { text: r.wonAcquisitionTerm, term: "acquisition" }],
      counted((s) => s.won_acquisition),
    ),
    row(
      "push",
      [{ text: r.wonPushBefore }, { text: r.wonPushTerm, term: "marketing push" }],
      counted((s) => s.won_push),
    ),
    row(
      "offer",
      [{ text: r.wonOfferBefore }, { text: r.wonOfferTerm, term: "offer" }],
      counted((s) => s.won_offer),
    ),
    row(
      "unhappy",
      [{ text: r.lostUnhappy }],
      counted((s) => s.lost_unhappy),
    ),
    row(
      "other",
      [{ text: r.lostOther }],
      counted((s) => s.lost_other),
    ),
    row(
      "notwon",
      [{ text: r.notWon, term: "customers not won" }],
      list.map((s) => oneDecimal(s.not_won)),
    ),
    row(
      "renewed",
      [
        { text: r.accountsRenewedTerm, term: "account" },
        { text: r.accountsRenewedMiddle },
        { text: r.accountsRenewedRenewal, term: "renewal" },
      ],
      counted((s) => s.renewed),
    ),
    row(
      "lostaccounts",
      [{ text: r.accountsLost }],
      counted((s) => s.lost_accounts),
    ),
    row(
      "pending",
      [{ text: r.accountsPending }],
      counted((s) => s.pending),
    ),
    row(
      "mrrstart",
      [{ text: r.mrrStart, term: "MRR" }],
      list.map((s) => money(s.mrr_start)),
    ),
    row(
      "mrrend",
      [{ text: r.mrrEnd }],
      list.map((s) => money(s.mrr_end)),
    ),
  ];
});

const OUTCOME_CHIP: Readonly<Record<string, { glyph: string; chip: string }>> = {
  renewed: { glyph: "●", chip: "chip-ok" },
  lost: { glyph: "◆", chip: "chip-crit" },
  pending: { glyph: "–", chip: "chip-neutral" },
  in_term: { glyph: "–", chip: "chip-neutral" },
};

// One list per segment whose result holds accounts, in the table's order:
// each account's label, a lost one's cause, and its outcome's chip (an
// outcome this version does not know, as sent, in .data, with no chip).
const accountLists = computed(() =>
  segments.value
    .filter((s) => (s.accounts ?? []).length > 0)
    .map((s) => ({
      id: s.id,
      heading: fill(r.accountsIn, { segment: s.name }),
      accounts: (s.accounts ?? []).map((a) => {
        const word = r.accountOutcomes[a.outcome];
        const chip = OUTCOME_CHIP[a.outcome];
        return {
          id: a.id,
          label: a.label,
          cause: a.outcome === "lost" && a.cause !== undefined ? r.causes[a.cause] : undefined,
          outcome: word === undefined || chip === undefined ? undefined : { word, ...chip },
          raw: a.outcome,
        };
      }),
    })),
);

// The table's wrapper is a tab stop only while the table is wider than it:
// checked on render and when the window is resized.
const tableScroll = useTemplateRef<HTMLDivElement>("tableScroll");
const overflows = ref(false);

function measureTable(): void {
  const el = tableScroll.value;
  overflows.value = el !== null && el.scrollWidth > el.clientWidth;
}

watch(
  [segments, phase],
  async () => {
    await nextTick();
    measureTable();
  },
  { immediate: true },
);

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
  window.addEventListener("resize", measureTable);
});

onUnmounted(() => {
  server.stop();
  window.removeEventListener("resize", measureTable);
});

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
        <div
          ref="tableScroll"
          class="table-scroll"
          role="region"
          aria-labelledby="result-customers-heading"
          :tabindex="overflows ? 0 : undefined"
        >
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
                  {{ s.name }}<span class="visually-hidden">{{ r.headSeparator }}</span
                  ><br />
                  <span v-if="s.kindWords"
                    ><TermTip v-if="s.kindWords.term" :term="s.kindWords.term">{{
                      s.kindWords.text
                    }}</TermTip
                    ><template v-else>{{ s.kindWords.text }}</template
                    >{{ s.kindWords.after }}</span
                  >
                  <span v-else class="data">{{ s.kind }}</span>
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in rows" :key="row.key">
                <th scope="row">
                  <template v-for="(part, i) in row.label" :key="i"
                    ><TermTip v-if="part.term" :term="part.term">{{ part.text }}</TermTip
                    ><template v-else>{{ part.text }}</template></template
                  >
                </th>
                <td v-for="(value, i) in row.values" :key="i" class="num">
                  <template v-if="value !== null">{{ value }}</template>
                  <template v-else
                    ><span class="ink-3" aria-hidden="true">{{ r.notApplicableMark }}</span
                    ><span class="visually-hidden">{{ r.notApplicable }}</span></template
                  >
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-for="list in accountLists" :key="list.id" class="stack">
          <h3 class="caps ink-3">{{ list.heading }}</h3>
          <ul class="account-list">
            <li v-for="a in list.accounts" :key="a.id" class="account-item">
              <div class="spread">
                <span
                  ><span class="account-name">{{ a.label }}</span
                  ><span v-if="a.cause" class="ink-2">{{ a.cause }}</span></span
                >
                <span v-if="a.outcome" class="chip" :class="a.outcome.chip"
                  ><span aria-hidden="true">{{ a.outcome.glyph }}</span
                  >{{ ` ${a.outcome.word}` }}</span
                >
                <span v-else class="data">{{ a.raw }}</span>
              </div>
            </li>
          </ul>
        </div>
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
          <template v-if="hardwareCosts">
            <Stat :value="amount(hardwareCosts.purchases, state.scenario.currency)" large>
              <template #label
                ><TermTip term="hardware purchase">{{ r.hardwarePurchases }}</TermTip></template
              >
            </Stat>
            <Stat :value="amount(hardwareCosts.travel, state.scenario.currency)" large>
              <template #label
                ><TermTip term="travel cost">{{ r.travel }}</TermTip></template
              >
            </Stat>
            <Stat :value="amount(hardwareCosts.interventions, state.scenario.currency)" large>
              <template #label
                ><TermTip term="remote hands">{{ r.interventionsRemoteHands }}</TermTip
                >{{ r.interventionsMiddle
                }}<TermTip term="contractor">{{ r.interventionsContractor }}</TermTip
                >{{ r.interventionsAfter }}</template
              >
            </Stat>
            <Stat :value="amount(hardwareCosts.service_fees, state.scenario.currency)" large>
              <template #label
                ><TermTip term="service fee">{{ r.serviceFees }}</TermTip></template
              >
            </Stat>
          </template>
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
