<script setup lang="ts">
// The game screen's banners (screens/game, Banners): at most two, a
// connection banner (Reconnecting, Server unreachable or Game left) above
// a mode banner (Watching, Waiting for its player or Ended), each from the
// shared Banner. Join game and Join again join with a lease and play on
// the same screen; their refusal shows in the banner. The region is a
// polite live region: a banner's words are read when it appears, and
// "Connected again." when a lost connection is back.
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { readLease } from "../api/stream";
import { gameInstant } from "../format";
import { controlsPresent, useGameScreen } from "../gameScreen";
import { fill, messages } from "../messages";
import { takeJoined } from "../play";
import { fieldWords, type FieldWords } from "../refusals";
import { followLink, navigate, pathOf, showWrongAddress } from "../router";
import { resumeGame } from "../start";
import AppBanner from "./Banner.vue";
import TermTip from "./TermTip.vue";

const b = messages.banners;
const screen = useGameScreen();
const { model, mode, store, speed, stale } = screen;

// --- Which banners --------------------------------------------------------------

type Connection = "reconnecting" | "unreachable" | "left" | null;
// @spec-link [[rule_ui_shows_connection_loss]]
// @spec-link [[specification_game_screen_modes]]
const connection = computed<Connection>(() => {
  switch (model.connection) {
    case "reconnecting":
    case "unreachable":
    case "left":
      return model.connection;
    default:
      return null;
  }
});

type ModeBanner = "watching" | "waiting" | "ended" | null;
// @spec-link [[rule_watching_is_read_only]]
// @spec-link [[specification_game_screen_modes]]
const modeBanner = computed<ModeBanner>(() => {
  if (mode.value === "ended") return "ended";
  if (mode.value !== "watching" || model.lease !== null || model.state === null) return null;
  if (model.connection === "left") return null; // Game left says it
  if (model.status === "stopped") return "waiting";
  if (model.status === "running") return "watching";
  return null;
});

// The Waiting banner's words when it follows the watched game's player leaving.
const playerLeft = ref(false);
watch(
  () => model.status,
  (now, before) => {
    if (now === "stopped" && before === "running" && model.lease === null) playerLeft.value = true;
    if (now === "running") playerLeft.value = false;
  },
);

const outcome = computed(() => model.result?.outcome ?? model.state?.result?.outcome ?? null);

// --- Reconnecting and unreachable ---------------------------------------------

const lastInstant = computed(() => (model.state === null ? null : gameInstant(model.state.time)));
const now = ref(Date.now());
let ticker: ReturnType<typeof setInterval> | undefined;
watch(
  connection,
  (c) => {
    clearInterval(ticker);
    ticker = undefined;
    if (c === "unreachable") {
      now.value = Date.now();
      ticker = setInterval(() => (now.value = Date.now()), 1000);
    }
  },
  { immediate: true },
);
onBeforeUnmount(() => clearInterval(ticker));
const trying = computed(() => model.connection === "unreachable" && model.nextAttemptAt === null);
// @spec-link [[rule_ui_shows_connection_loss]]
const secondsLeft = computed(() =>
  model.nextAttemptAt === null
    ? 0
    : Math.max(0, Math.ceil((model.nextAttemptAt - now.value) / 1000)),
);
const unreachableText = computed(() =>
  fill(messages.unreachable.text, { address: window.location.host }),
);

// --- Back: "Connected again." -----------------------------------------------------

const announcement = ref("");
let droppedAt: string | null = null;
watch(
  () => model.connection,
  (c, before) => {
    if ((c === "reconnecting" || c === "unreachable") && before === "connected") {
      droppedAt = model.frame?.time ?? model.state?.time ?? null;
      announcement.value = "";
    }
    if (c === "connected" && (before === "reconnecting" || before === "unreachable")) {
      const since = droppedAt;
      const fired = (model.alerts?.alerts ?? []).filter(
        (r) =>
          r.state === "firing" &&
          !r.acknowledged &&
          since !== null &&
          Date.parse(r.since) > Date.parse(since),
      );
      const parts: string[] = [b.connectedAgain];
      if (fired.length === 1) parts.push(fill(b.firedWhileDown, { rule: fired[0]?.rule ?? "" }));
      else if (fired.length > 1) parts.push(fill(b.firedWhileDownMany, { n: fired.length }));
      announcement.value = parts.join(" ");
    }
  },
);

// --- Joining ------------------------------------------------------------------------

const joining = ref(false);
const refusal = ref<FieldWords | null>(null);
// An accepted join moves focus to the speed's x1 once the controls are in.
let toSpeed = false;

// @spec-link [[rule_tab_holds_its_game_by_lease]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
async function join(): Promise<void> {
  if (joining.value) return;
  joining.value = true;
  refusal.value = null;
  toSpeed = false;
  const outcome = await resumeGame(model.id);
  joining.value = false;
  switch (outcome.kind) {
    case "resumed": {
      const lease = readLease(model.id);
      if (lease === null) return;
      takeJoined(model.id);
      speed.joined();
      toSpeed = true;
      store.play(lease);
      return;
    }
    case "unreachable":
      refusal.value = { text: messages.briefing.unreachable };
      return;
    case "refused": {
      if (outcome.error.code === "game_ended") {
        navigate(pathOf({ name: "result", game: model.id }));
        return;
      }
      const words = fieldWords(outcome.error, { op: "join-game", game: model.id });
      if (words === "wrong-address") showWrongAddress();
      else refusal.value = words;
    }
  }
}

// A lease lost before the controls came in: the banners' rule again.
watch(
  () => model.lease,
  (lease) => {
    if (lease === null) toSpeed = false;
  },
);

// A refusal stays with the banners until the next join or a mode change.
watch(mode, () => {
  if (mode.value !== "watching") refusal.value = null;
});

// --- Focus ------------------------------------------------------------------------

// When the mode changes while focus was on a control now absent, focus
// moves to the new banner's first action; after an accepted join, to the
// speed control's pressed option, x1, once the controls are in.
const region = ref<HTMLElement | null>(null);
let focused: Element | null = null;
const shown = computed(() => `${connection.value}/${modeBanner.value}`);
watch(
  shown,
  () => {
    focused = document.activeElement;
  },
  { flush: "pre" },
);
watch(shown, async () => {
  const before = focused;
  focused = null;
  await nextTick();
  if (toSpeed || before === null || before === document.body || before.isConnected) return;
  region.value?.querySelector<HTMLElement>(".banner-actions a, .banner-actions button")?.focus();
});
watch(
  mode,
  (now) => {
    if (!toSpeed || now === "watching") return;
    toSpeed = false;
    if (controlsPresent(now)) {
      document.querySelector<HTMLElement>('.topbar-speed [data-speed="1"]')?.focus();
    }
  },
  { flush: "post" },
);
</script>

<template>
  <div ref="region" class="layout-game-banners" data-region="banners" aria-live="polite">
    <AppBanner v-if="connection === 'reconnecting'" tone="warn">
      <template #glyph><span class="spinner"></span></template>
      <template #lead>{{ b.reconnectingLead }}</template>
      {{ b.reconnecting }}
      <template v-if="model.lease !== null"> {{ b.reconnectingPlaying }}</template>
      <template v-if="stale && lastInstant">
        {{ fill(b.reconnectingStale, { instant: lastInstant }) }}</template
      >
    </AppBanner>
    <AppBanner
      v-else-if="connection === 'unreachable'"
      tone="crit"
      glyph="◆"
      :lead="messages.unreachable.lead"
    >
      {{ unreachableText }}
      {{
        trying
          ? messages.unreachable.trying
          : fill(messages.unreachable.next, { seconds: secondsLeft })
      }}
      <template #actions>
        <button
          type="button"
          class="btn btn-sm"
          :aria-busy="trying ? 'true' : undefined"
          @click="store.retryNow()"
        >
          {{ messages.unreachable.retry }}
        </button>
      </template>
    </AppBanner>
    <AppBanner
      v-else-if="connection === 'left'"
      tone="info"
      glyph="○"
      :lead="b.leftLead"
      :refusal="refusal"
    >
      {{ b.left }}
      <template #actions>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          :aria-busy="joining ? 'true' : undefined"
          @click="join"
        >
          {{ b.joinAgain }}
        </button>
        <a class="btn btn-quiet btn-sm" href="/" @click="followLink($event, '/')">{{
          b.backToGames
        }}</a>
      </template>
    </AppBanner>

    <AppBanner v-if="modeBanner === 'watching'" tone="info" glyph="○" :refusal="refusal">
      <template #lead
        ><TermTip term="watching">{{ b.watchingTerm }}</TermTip
        >.</template
      >
      {{ b.watching }}
      <template #actions>
        <a class="btn btn-quiet btn-sm" href="/" @click="followLink($event, '/')">{{
          b.backToGames
        }}</a>
      </template>
    </AppBanner>
    <AppBanner
      v-else-if="modeBanner === 'waiting'"
      tone="info"
      glyph="○"
      :lead="b.waitingLead"
      :refusal="refusal"
    >
      {{ playerLeft ? b.waitingLeft : b.waiting }}
      <template #actions>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          :aria-busy="joining ? 'true' : undefined"
          @click="join"
        >
          {{ b.join }}
        </button>
        <a class="btn btn-quiet btn-sm" href="/" @click="followLink($event, '/')">{{
          b.backToGames
        }}</a>
      </template>
    </AppBanner>
    <AppBanner
      v-else-if="modeBanner === 'ended'"
      tone="ended"
      :glyph="outcome === 'won' ? '●' : '◆'"
      :lead="outcome === 'won' ? b.endedWon : b.endedLost"
    >
      {{ b.ended }}
      <template #actions>
        <a
          class="btn btn-quiet btn-sm"
          :href="pathOf({ name: 'result', game: model.id })"
          @click="followLink($event, pathOf({ name: 'result', game: model.id }))"
          >{{ b.seeResult }}</a
        >
      </template>
    </AppBanner>
    <p class="visually-hidden">{{ announcement }}</p>
  </div>
</template>
