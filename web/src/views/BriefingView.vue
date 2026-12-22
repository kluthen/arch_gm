<script setup lang="ts">
// The briefing page (screens/briefing; flows/home-to-game, Starting a
// Game): a scenario's title, dates, briefing and objectives, and Start the
// game, which creates the game and joins it with a lease in one step for
// the player. Backing out leaves no game: nothing is created before Start.
// @spec-link [[rule_scenarios_listing]]
import { computed, nextTick, onMounted, onUnmounted, ref, useTemplateRef, watch } from "vue";
import * as api from "../api/client";
import { ApiError, Unreachable, requestError } from "../api/client";
import BriefingBody from "../components/BriefingBody.vue";
import ScenarioDates from "../components/ScenarioDates.vue";
import TermTip from "../components/TermTip.vue";
import UnreachableBanner from "../components/UnreachableBanner.vue";
import { useLateLoading } from "../loading";
import { fill, messages } from "../messages";
import { listingSegments } from "../objectives";
import { fieldWords, type FieldWords, type RefusalContext } from "../refusals";
import { followLink, navigate, pathOf, shell, showWrongAddress } from "../router";
import { startGame } from "../start";
import { homeStore } from "../stores/home";
import { ServerWatch } from "../unreachable";

const props = defineProps<{ scenario: string }>();

const b = messages.briefing;
const store = homeStore();
const model = store.model;

const found = computed(() => model.scenarios.find((s) => s.id === props.scenario));
/** The objectives' scenario: its dates, currency, and the segments they may name. */
// @spec-link [[rule_ui_reads_player_view_only]]
const objectiveScenario = computed(() =>
  found.value === undefined
    ? undefined
    : {
        start: found.value.start,
        end: found.value.end,
        currency: found.value.currency,
        segments: listingSegments(found.value.segments),
      },
);
const status = computed(() => model.scenariosStatus);
const unreachable = computed(
  () => status.value.status === "failed" && status.value.error instanceof Unreachable,
);
const loading = computed(
  () => found.value === undefined && (status.value.status === "loading" || unreachable.value),
);
const notLoaded = computed(
  () =>
    found.value === undefined &&
    status.value.status === "failed" &&
    status.value.error instanceof ApiError,
);
const late = useLateLoading(loading);

// --- The server unreachable -----------------------------------------------

const server = new ServerWatch(
  async () => {
    try {
      await api.listScenarios();
      return true;
    } catch (err) {
      return !(requestError(err) instanceof Unreachable);
    }
  },
  // Back: a briefing not yet shown is read at once.
  () => {
    if (found.value === undefined) void store.readScenarios();
  },
);
const down = computed(() => server.state.down);

watch(unreachable, (now) => {
  if (now) server.lost();
});

watch(status, (now) => {
  if (now.status === "failed" && now.error instanceof ApiError) {
    if (now.error.code === "forbidden_origin") showWrongAddress();
  }
});

// --- Starting -------------------------------------------------------------

const starting = ref(false);
const startError = ref<FieldWords | null>(null);
/** A refused start found the scenario gone: Scenario not found opens with its words. */
const goneOnStart = ref<string | null>(null);
const startButton = useTemplateRef<HTMLButtonElement>("startButton");
const backToGames = useTemplateRef<HTMLAnchorElement>("backToGames");

/** A refusal's words; a forbidden_origin gives way to Wrong address. */
// @spec-link [[rule_ui_shows_refusals_in_words]]
function words(err: ApiError, context: RefusalContext): FieldWords | null {
  const shown = fieldWords(err, context);
  if (shown === "wrong-address") {
    showWrongAddress();
    return null;
  }
  return shown;
}

// @spec-link [[rule_game_created_only_on_start]]
async function start(): Promise<void> {
  if (starting.value) return;
  startError.value = null;
  if (down.value) {
    startError.value = { text: b.unreachable };
    return;
  }
  starting.value = true;
  const outcome = await startGame(props.scenario);
  if (outcome.kind === "started") {
    navigate(pathOf({ name: "game", game: outcome.game }));
    return;
  }
  starting.value = false;
  switch (outcome.kind) {
    case "unreachable":
      startError.value = { text: b.unreachable };
      server.lost();
      break;
    case "joined-first":
      startError.value = { text: fill(b.joinedFirst, { game: outcome.game }) };
      break;
    case "left-behind": {
      const reason = outcome.error === undefined ? null : words(outcome.error, {});
      startError.value = {
        text: [fill(b.leftBehind, { game: outcome.game }), reason?.text ?? ""]
          .filter((x) => x !== "")
          .join(" "),
        ...(reason?.codeText === undefined ? {} : { codeText: reason.codeText }),
      };
      break;
    }
    case "join-refused":
      startError.value = words(outcome.error, { game: outcome.game });
      break;
    case "create-refused": {
      const { error } = outcome;
      startError.value = words(error, { op: "create" });
      const scenarioGone =
        (error.code === "invalid_params" && error.path === "scenario") ||
        error.code === "internal_error";
      if (scenarioGone) {
        // A read, not a retry: is the scenario still listed?
        await store.readScenarios();
        if (found.value === undefined && model.scenariosStatus.status === "loaded") {
          goneOnStart.value = startError.value?.text ?? null;
          startError.value = null;
          await nextTick();
          backToGames.value?.focus();
          return;
        }
      }
      break;
    }
  }
  startButton.value?.focus();
}

// @spec-link [[rule_game_created_only_on_start]]
function back(event: MouseEvent): void {
  if (starting.value) {
    // No leaving between the create and the join.
    event.preventDefault();
    return;
  }
  followLink(event, "/");
}

// --- Title and focus --------------------------------------------------------

const h1 = useTemplateRef<HTMLHeadingElement>("h1");

watch(
  found,
  async (scenario, before) => {
    document.title =
      scenario === undefined ? messages.app.name : fill(b.title, { title: scenario.title });
    if (scenario !== undefined && before === undefined && shell.moved) {
      await nextTick();
      h1.value?.focus();
    }
  },
  { immediate: true },
);

onMounted(() => {
  // Reached from home, the scenario home read is shown at once.
  if (found.value === undefined) void store.readScenarios();
});

onUnmounted(() => server.stop());
</script>

<template>
  <UnreachableBanner :watch="server.state" @retry="server.retryNow()" />
  <main class="layout-page">
    <template v-if="found && objectiveScenario">
      <header class="stack">
        <p class="caps ink-3">
          <TermTip term="scenario">{{ b.eyebrow }}</TermTip>
        </p>
        <h1 ref="h1" class="page-title" tabindex="-1">{{ found.title }}</h1>
        <ScenarioDates :start="found.start" :end="found.end" />
      </header>
      <section class="stack" aria-labelledby="briefing-text">
        <h2 id="briefing-text" class="caps ink-3">
          <TermTip term="briefing">{{ b.briefingHeading }}</TermTip>
        </h2>
        <BriefingBody
          part="text"
          :briefing="found.briefing"
          :objectives="found.objectives"
          :scenario="objectiveScenario"
        />
      </section>
      <section v-if="found.segments.length > 0" class="stack" aria-labelledby="briefing-customers">
        <h2 id="briefing-customers" class="caps ink-3">
          <TermTip term="customer">{{ b.customersHeading }}</TermTip>
        </h2>
        <BriefingBody
          part="customers"
          :briefing="found.briefing"
          :objectives="found.objectives"
          :scenario="objectiveScenario"
          :segments="found.segments"
        />
      </section>
      <section
        v-if="found.sites !== undefined && found.sites.length > 0"
        class="stack"
        aria-labelledby="briefing-sites"
      >
        <h2 id="briefing-sites" class="caps ink-3">
          <TermTip term="site">{{ b.sitesHeading }}</TermTip>
        </h2>
        <BriefingBody
          part="sites"
          :briefing="found.briefing"
          :objectives="found.objectives"
          :scenario="objectiveScenario"
          :sites="found.sites"
          :started-at="found.player_at ?? null"
        />
      </section>
      <section class="stack" aria-labelledby="briefing-objectives">
        <h2 id="briefing-objectives" class="caps ink-3">
          <TermTip term="objective">{{ b.objectivesHeading }}</TermTip>
        </h2>
        <BriefingBody
          part="objectives"
          :briefing="found.briefing"
          :objectives="found.objectives"
          :scenario="objectiveScenario"
        />
      </section>
      <section class="stack-lg">
        <p>{{ b.start }}</p>
        <div class="cluster">
          <button
            ref="startButton"
            type="button"
            class="btn btn-primary"
            :aria-busy="starting ? 'true' : undefined"
            :aria-disabled="down && !starting ? 'true' : undefined"
            @click="start"
          >
            {{ b.startButton }}
          </button>
          <a class="btn" href="/" :aria-disabled="starting ? 'true' : undefined" @click="back">{{
            b.back
          }}</a>
        </div>
        <p v-if="startError" class="field-error" role="alert">
          {{ startError.text }}
          <span v-if="startError.codeText" class="data">{{ startError.codeText }}</span>
        </p>
      </section>
    </template>

    <template v-else-if="loading">
      <header class="stack">
        <div class="skeleton"></div>
      </header>
      <div class="stack">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <div class="skeleton"></div>
      </div>
      <div class="stack">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
      </div>
      <div class="stack">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
      </div>
      <p v-if="late" class="loading-line">{{ messages.loading }}</p>
    </template>

    <p v-else-if="notLoaded" class="load-error">
      {{ b.notLoaded }}
      <button type="button" class="btn" @click="store.readScenarios()">
        {{ messages.tryAgain }}
      </button>
    </p>

    <div v-else class="stack">
      <p class="empty-state">
        <template v-if="goneOnStart">{{ goneOnStart }}{{ " " }}</template
        >{{ fill(b.notFound, { scenario }) }}
      </p>
      <p>
        <a ref="backToGames" class="btn" href="/" @click="followLink($event, '/')">{{
          b.backToGames
        }}</a>
      </p>
    </div>
  </main>
</template>
