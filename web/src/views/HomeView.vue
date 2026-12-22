<script setup lang="ts">
// Home (screens/home; flows/home-to-game, From the Games List): the
// server's games, each with what may be done with it (resume, return to,
// watch, review, delete), and the scenarios, each one action from its
// briefing. The games are read again every 5 seconds while the page is
// visible, replaced in place so the page keeps still.
// @spec-link [[user_story_learner_resumes_a_game]]
// @spec-link [[rule_watching_is_read_only]]
import {
  computed,
  nextTick,
  onMounted,
  onUnmounted,
  reactive,
  ref,
  useTemplateRef,
  watch,
} from "vue";
import * as api from "../api/client";
import { ApiError, Unreachable, requestError, type GameSummary } from "../api/client";
import { briefingOpening } from "../briefingText";
import DeleteDialog from "../components/DeleteDialog.vue";
import ScenarioDates from "../components/ScenarioDates.vue";
import TermTip from "../components/TermTip.vue";
import UnreachableBanner from "../components/UnreachableBanner.vue";
import WordsText from "../components/WordsText.vue";
import { failedObjective, minuteInstant } from "../format";
import { useLateLoading } from "../loading";
import { fill, messages } from "../messages";
import {
  outcomeShort,
  type ObjectiveScenario,
  type ObjectiveSpec,
  type Words,
} from "../objectives";
import { fieldWords, type FieldWords, type RefusalContext } from "../refusals";
import { followLink, navigate, pathOf, shell, showWrongAddress } from "../router";
import { resumeGame } from "../start";
import { homeStore, type ListingStatus } from "../stores/home";
import { ServerWatch } from "../unreachable";

const h = messages.home;
const store = homeStore();
const model = store.model;

// --- The server unreachable -----------------------------------------------

const server = new ServerWatch(
  async () => {
    try {
      await api.listGames();
      return true;
    } catch (err) {
      return !(requestError(err) instanceof Unreachable);
    }
  },
  // Back: the unreachable row errors go, the page reads its data at once,
  // and the cycle starts again.
  () => {
    for (const [game, error] of rowErrors) {
      if (error === unreachableWords) rowErrors.delete(game);
    }
    store.enter();
  },
);
const down = computed(() => server.state.down);

function lost(): void {
  store.pause();
  server.lost();
}

const unreachable = (s: ListingStatus) => s.status === "failed" && s.error instanceof Unreachable;
const refused = (s: ListingStatus) => s.status === "failed" && s.error instanceof ApiError;
const wrongAddress = (s: ListingStatus) =>
  s.status === "failed" && s.error instanceof ApiError && s.error.code === "forbidden_origin";

// Only a read that has just failed counts: once the server is back, a
// listing still failed from before must not take the page down again.
watch(
  () => [model.gamesStatus, model.scenariosStatus] as const,
  (now, before) => {
    const fresh = now.filter((s, i) => s !== before[i]);
    if (fresh.some(wrongAddress)) {
      showWrongAddress();
    } else if (fresh.some(unreachable)) {
      lost();
    }
  },
);

// --- What the page shows --------------------------------------------------

const gamesLoading = computed(
  () =>
    !model.gamesRead && (model.gamesStatus.status === "loading" || unreachable(model.gamesStatus)),
);
const gamesNotLoaded = computed(() => !model.gamesRead && refused(model.gamesStatus));
const noGames = computed(() => model.gamesRead && model.games.length === 0);
const scenariosLoading = computed(
  () =>
    !model.scenariosRead &&
    (model.scenariosStatus.status === "loading" || unreachable(model.scenariosStatus)),
);
const scenariosNotLoaded = computed(() => !model.scenariosRead && refused(model.scenariosStatus));
const noScenarios = computed(() => model.scenariosRead && model.scenarios.length === 0);
const gamesLate = useLateLoading(gamesLoading);
const scenariosLate = useLateLoading(scenariosLoading);

/** The games message: what outlives a row, then a failed refresh. */
const message = ref("");
const refreshFailed = computed(() => model.gamesRead && refused(model.gamesStatus));
/**
 * Last game gone: with no game left, the section stays for the games
 * message (a kept message, or Refresh failed's sentence) until it clears.
 */
const gamesSection = computed(() => !noGames.value || message.value !== "" || refreshFailed.value);
const rowErrors = reactive(new Map<string, FieldWords>());
/** The row error activated while the server cannot be reached; it goes when the server answers. */
const unreachableWords: FieldWords = Object.freeze({ text: h.unreachable });
/** The row errors, said again through the games message's live region. */
const announcement = computed(() => [...rowErrors.values()].map((error) => error.text).join(" "));
const busy = reactive(new Set<string>());

/** The player's next action on home clears the kept message and row errors. */
function clearMessages(): void {
  message.value = "";
  rowErrors.clear();
}

// A refresh that removes a row takes its row error with it.
watch(
  () => model.games,
  (games) => {
    const listed = new Set(games.map((g) => g.id));
    for (const game of rowErrors.keys()) {
      if (!listed.has(game)) rowErrors.delete(game);
    }
  },
);

type Status = GameSummary["status"];
const chips: Record<Status | "won" | "lost", { cls: string; glyph: string; text: string }> = {
  stopped: { cls: "chip-neutral", glyph: "○", text: h.chipWaiting },
  running: { cls: "chip-info", glyph: "●", text: h.chipPlayed },
  ended: { cls: "chip-ok", glyph: "●", text: h.chipWon },
  won: { cls: "chip-ok", glyph: "●", text: h.chipWon },
  lost: { cls: "chip-crit", glyph: "◆", text: h.chipLost },
};

function chip(g: GameSummary) {
  return g.status === "ended" ? chips[g.outcome ?? "won"] : chips[g.status];
}

/** Whether this tab plays the game: it holds the game's lease, and a lease holds it. */
// @spec-link [[rule_tab_holds_its_game_by_lease]]
function mine(g: GameSummary): boolean {
  return g.status === "running" && g.leased && store.isMine(g.id);
}

// An ended game's objectives, read once per game whose reason names one,
// for the page's life: an ended game never changes.
const ended = reactive(
  new Map<string, { list: readonly ObjectiveSpec[]; scenario: ObjectiveScenario } | null>(),
);

function readObjectives(g: GameSummary): void {
  if (ended.has(g.id)) return;
  ended.set(g.id, null);
  api.getGame(g.id).then(
    (state) =>
      ended.set(g.id, {
        list: state.objectives,
        scenario: {
          start: state.start,
          end: state.end,
          currency: state.scenario.currency,
          segments: state.segments,
        },
      }),
    () => undefined, // the short form goes without the objective's words
  );
}

watch(
  () => model.games,
  (games) => {
    for (const g of games) {
      if (g.status === "ended" && g.reason !== null && failedObjective(g.reason) !== null) {
        readObjectives(g);
      }
    }
  },
  { immediate: true },
);

function statusLine(g: GameSummary): Words {
  switch (g.status) {
    case "stopped":
      return { text: h.lineWaiting };
    case "running":
      if (!g.leased) return { text: h.lineElsewhere };
      return { text: mine(g) ? h.lineThisTab : h.lineBrowser };
    case "ended":
      return outcomeShort(g.outcome ?? "lost", g.reason ?? "", ended.get(g.id) ?? undefined);
  }
}

// --- Refusals -----------------------------------------------------------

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

function rowError(game: string, error: FieldWords): void {
  rowErrors.set(game, error);
}

/** A game not found: the listing is read again, the row goes, home says so. */
async function gone(game: string): Promise<void> {
  await store.readGames();
  message.value = fill(h.gone, { game });
  await restoreFocus();
}

// --- Resume ---------------------------------------------------------------

async function resume(g: GameSummary): Promise<void> {
  if (busy.has(g.id)) return;
  clearMessages();
  if (down.value) {
    rowError(g.id, unreachableWords);
    return;
  }
  busy.add(g.id);
  const outcome = await resumeGame(g.id);
  busy.delete(g.id);
  if (outcome.kind === "resumed") {
    navigate(pathOf({ name: "game", game: g.id }));
    return;
  }
  if (outcome.kind === "unreachable") {
    rowError(g.id, unreachableWords);
    lost();
    return;
  }
  const { error } = outcome;
  if (error.code === "game_ended") {
    navigate(pathOf({ name: "result", game: g.id }));
  } else if (error.code === "no_such_game") {
    await gone(g.id);
  } else {
    const shown = words(error, { game: g.id });
    if (shown !== null) rowError(g.id, shown);
    if (error.code === "already_joined") await store.readGames();
  }
}

// --- Delete ---------------------------------------------------------------

interface Deleting {
  game: string;
  busy: boolean;
  blocked: boolean;
  error: FieldWords | null;
}
const deleting = ref<Deleting | null>(null);

function openDelete(g: GameSummary): void {
  clearMessages();
  if (down.value) {
    rowError(g.id, unreachableWords);
    return;
  }
  deleting.value = { game: g.id, busy: false, blocked: false, error: null };
}

async function cancelDelete(): Promise<void> {
  const game = deleting.value?.game;
  deleting.value = null;
  await nextTick();
  if (game !== undefined) rowControl(game, "delete")?.focus();
}

async function confirmDelete(): Promise<void> {
  const d = deleting.value;
  if (d === null) return;
  const game = d.game;
  d.busy = true;
  d.error = null;
  const shown = (s: Deleting | null) => s !== null && s.game === game;
  try {
    // Still deletable: a game now being played is never offered for deletion.
    const listing = await api.listGames();
    const now = listing.games.find((x) => x.id === game);
    if (now === undefined) {
      throw new ApiError(404, "no_such_game", "no such game");
    }
    if (now.status === "running") {
      if (shown(deleting.value)) {
        d.busy = false;
        d.blocked = true;
        d.error = { text: fill(messages.deleteDialog.nowPlayed, { game }) };
      }
      return;
    }
    await api.deleteGame(game);
    focusRecord.value = { game, index: model.games.findIndex((x) => x.id === game) };
    if (shown(deleting.value)) deleting.value = null;
    await store.readGames();
    message.value = fill(h.deleted, { game });
    await restoreFocus();
  } catch (err) {
    const error = requestError(err);
    if (error instanceof ApiError && error.code === "no_such_game") {
      focusRecord.value = { game, index: model.games.findIndex((x) => x.id === game) };
      if (shown(deleting.value)) deleting.value = null;
      await gone(game);
      return;
    }
    if (!shown(deleting.value)) return;
    d.busy = false;
    if (error instanceof ApiError) {
      d.error = words(error, { game });
    } else {
      d.error = { text: h.unreachable };
      lost();
    }
  }
}

// --- Focus ----------------------------------------------------------------

const h1 = useTemplateRef<HTMLHeadingElement>("h1");
const gamesHeading = useTemplateRef<HTMLHeadingElement>("gamesHeading");
const scenariosHeading = useTemplateRef<HTMLHeadingElement>("scenariosHeading");
const table = useTemplateRef<HTMLTableElement>("table");

/** The game row holding focus, and its place, kept across a refresh. */
const focusRecord = ref<{ game: string; index: number } | null>(null);

function rowControl(game: string, which: "main" | "delete"): HTMLElement | null {
  const row = table.value?.querySelector(`tr[data-game="${CSS.escape(game)}"]`);
  return row?.querySelector<HTMLElement>(`[data-action="${which}"]`) ?? null;
}

function onFocusIn(event: FocusEvent): void {
  const row = (event.target as Element).closest("tr[data-game]");
  const game = row?.getAttribute("data-game");
  if (game != null) {
    focusRecord.value = { game, index: model.games.findIndex((g) => g.id === game) };
  }
}

function onFocusOut(event: FocusEvent): void {
  const target = event.target as Element;
  const record = focusRecord.value;
  setTimeout(() => {
    // Focus moved away on purpose; a control a refresh removed keeps its record.
    if (target.isConnected && focusRecord.value === record) focusRecord.value = null;
  });
}

/** After a refresh: focus lost with its row's control goes to the right place. */
async function restoreFocus(): Promise<void> {
  await nextTick();
  const record = focusRecord.value;
  const active = document.activeElement;
  if (record === null || (active !== null && active !== document.body && active.isConnected)) {
    return;
  }
  const games = model.games;
  const at = games.findIndex((g) => g.id === record.game);
  const target =
    at >= 0
      ? games[at]
      : (games[Math.max(record.index, 0)] ?? games[Math.max(record.index, 0) - 1]);
  const control =
    (target !== undefined ? rowControl(target.id, "main") : null) ??
    gamesHeading.value ??
    scenariosHeading.value;
  control?.focus();
}

watch(() => model.games, restoreFocus, { flush: "post" });

// --- Lifecycle ----------------------------------------------------------

onMounted(() => {
  document.title = h.title;
  if (shell.moved) h1.value?.focus();
  store.enter();
});

onUnmounted(() => {
  store.leave();
  server.stop();
});

const gamePath = (g: GameSummary) =>
  pathOf(g.status === "ended" ? { name: "result", game: g.id } : { name: "game", game: g.id });
const briefingPath = (id: string) => pathOf({ name: "briefing", scenario: id });
</script>

<template>
  <UnreachableBanner :watch="server.state" @retry="server.retryNow()" />
  <main class="layout-page">
    <header class="stack">
      <h1 ref="h1" class="page-title" tabindex="-1">{{ messages.app.name }}</h1>
      <p class="ink-2">{{ h.tagline }}</p>
    </header>

    <section v-if="gamesSection" class="stack-lg" aria-labelledby="home-games">
      <h2 id="home-games" ref="gamesHeading" class="caps ink-3" tabindex="-1">
        {{ h.gamesHeading }}
      </h2>
      <p role="status" class="ink-2 text-sm">
        {{ [message, refreshFailed ? h.refreshFailed : ""].filter((x) => x !== "").join(" ")
        }}<span class="visually-hidden">{{ announcement }}</span>
      </p>
      <p v-if="gamesNotLoaded" class="load-error">
        {{ h.gamesNotLoaded }}
        <button type="button" class="btn" @click="(clearMessages(), store.readGames())">
          {{ messages.tryAgain }}
        </button>
      </p>
      <table
        v-else-if="!noGames"
        ref="table"
        class="data-table"
        @focusin="onFocusIn"
        @focusout="onFocusOut"
      >
        <thead>
          <tr>
            <th scope="col">{{ h.columnScenario }}</th>
            <th scope="col">{{ h.columnGame }}</th>
            <th scope="col">
              <TermTip term="game status">{{ h.columnStatus }}</TermTip>
            </th>
            <th scope="col" class="num">
              <TermTip term="game time">{{ h.columnTime }}</TermTip>
            </th>
            <th scope="col">
              <span class="visually-hidden">{{ h.columnActions }}</span>
            </th>
          </tr>
        </thead>
        <tbody v-if="gamesLoading">
          <tr v-for="i in 3" :key="i">
            <td colspan="5"><div class="skeleton"></div></td>
          </tr>
        </tbody>
        <tbody v-else>
          <tr v-for="g in model.games" :key="g.id" :data-game="g.id">
            <td>{{ g.scenario.title }}</td>
            <td class="data nowrap">{{ g.id }}</td>
            <td>
              <div class="stack">
                <span class="chip" :class="chip(g).cls"
                  ><span aria-hidden="true">{{ chip(g).glyph }}</span> {{ chip(g).text }}</span
                >
                <p class="ink-2 text-sm"><WordsText :words="statusLine(g)" /></p>
              </div>
            </td>
            <td class="num nowrap">
              <span class="data">{{ minuteInstant(g.time) }}</span>
            </td>
            <td>
              <div class="stack">
                <div class="cluster">
                  <button
                    v-if="g.status === 'stopped'"
                    type="button"
                    class="btn btn-sm"
                    data-action="main"
                    :aria-label="fill(h.resumeLabel, { game: g.id })"
                    :aria-busy="busy.has(g.id) ? 'true' : undefined"
                    :aria-disabled="down ? 'true' : undefined"
                    @click="resume(g)"
                  >
                    {{ h.resume }}
                  </button>
                  <a
                    v-else
                    class="btn btn-sm"
                    data-action="main"
                    :href="gamePath(g)"
                    :aria-label="
                      fill(
                        g.status === 'ended'
                          ? h.reviewLabel
                          : mine(g)
                            ? h.returnLabel
                            : h.watchLabel,
                        { game: g.id },
                      )
                    "
                    @click="followLink($event, gamePath(g))"
                    >{{ g.status === "ended" ? h.review : mine(g) ? h.returnToGame : h.watch }}</a
                  >
                  <button
                    v-if="g.status !== 'running'"
                    type="button"
                    class="btn btn-sm btn-danger"
                    data-action="delete"
                    :aria-label="fill(h.deleteLabel, { game: g.id })"
                    :aria-disabled="down ? 'true' : undefined"
                    @click="openDelete(g)"
                  >
                    {{ h.delete }}
                  </button>
                </div>
                <p v-if="rowErrors.has(g.id)" class="field-error">
                  {{ rowErrors.get(g.id)?.text }}
                  <span v-if="rowErrors.get(g.id)?.codeText" class="data">{{
                    rowErrors.get(g.id)?.codeText
                  }}</span>
                </p>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-if="gamesLoading && gamesLate" class="loading-line">{{ messages.loading }}</p>
    </section>

    <section class="stack-lg" aria-labelledby="home-scenarios">
      <h2 id="home-scenarios" ref="scenariosHeading" class="caps ink-3" tabindex="-1">
        <TermTip term="scenario">{{ h.scenariosHeading }}</TermTip>
      </h2>
      <p v-if="noGames && !noScenarios" class="ink-2">{{ h.firstGame }}</p>
      <template v-if="scenariosLoading">
        <ul class="stack">
          <li v-for="i in 2" :key="i" class="panel stack">
            <div class="skeleton"></div>
            <div class="skeleton"></div>
          </li>
        </ul>
        <p v-if="scenariosLate" class="loading-line">{{ messages.loading }}</p>
      </template>
      <p v-else-if="scenariosNotLoaded" class="load-error">
        {{ h.scenariosNotLoaded }}
        <button type="button" class="btn" @click="(clearMessages(), store.readScenarios())">
          {{ messages.tryAgain }}
        </button>
      </p>
      <div v-else-if="noScenarios" class="stack">
        <p class="empty-state">{{ h.noScenarios }}</p>
        <p class="ink-2 text-sm">
          {{ h.noScenariosHintBefore }}<span class="data">{{ h.noScenariosFolder }}</span
          >{{ h.noScenariosHintMiddle }}<span class="data">{{ h.noScenariosFlag }}</span
          >{{ h.noScenariosHintAfter }}<span class="data">{{ h.noScenariosCommand }}</span
          >{{ h.noScenariosHintEnd }}
        </p>
      </div>
      <ul v-else class="stack">
        <li v-for="s in model.scenarios" :key="s.id">
          <article class="panel stack">
            <h3 class="section-title">{{ s.title }}</h3>
            <ScenarioDates :start="s.start" :end="s.end" />
            <p class="line-clamp-3 pre-line ink-1">{{ briefingOpening(s.briefing) }}</p>
            <p>
              <a
                class="btn"
                :href="briefingPath(s.id)"
                :aria-label="fill(h.readBriefingLabel, { title: s.title })"
                @click="followLink($event, briefingPath(s.id))"
                >{{ h.readBriefing }}</a
              >
            </p>
          </article>
        </li>
      </ul>
    </section>
  </main>
  <DeleteDialog
    v-if="deleting"
    :game="deleting.game"
    :busy="deleting.busy"
    :blocked="deleting.blocked"
    :error="deleting.error"
    @cancel="cancelDelete"
    @confirm="confirmDelete"
  />
</template>
