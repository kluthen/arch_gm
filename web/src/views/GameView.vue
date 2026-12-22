<script setup lang="ts">
// The game screen at /games/{id} (screens/game; ui_game_screen_regions):
// it lays out the regions, each a data-region, mounts one component in
// each, owns which rail tab is shown and which drawer is open, and gives
// every component the game's store and the one mode they all read
// (specification_game_screen_modes).
// @spec-link [[req_ui_game_screen]]
// @spec-link [[rule_ui_reads_player_view_only]]
import { isUnacknowledged } from "../acknowledge";
import {
  computed,
  nextTick,
  onMounted,
  onUnmounted,
  provide,
  ref,
  useTemplateRef,
  watch,
} from "vue";
import AlertStrip from "../components/AlertStrip.vue";
import BriefingDrawer from "../components/BriefingDrawer.vue";
import GameBanners from "../components/GameBanners.vue";
import GlossaryDrawer from "../components/GlossaryDrawer.vue";
import MapView from "../components/map/MapView.vue";
import NoticesStrip from "../components/NoticesStrip.vue";
import GameRail from "../components/Rail.vue";
import SuppliersDrawer from "../components/SuppliersDrawer.vue";
import TopBar from "../components/TopBar.vue";
import {
  TABS,
  controlsPresent,
  gameMode,
  gameScreenKey,
  tryAgainWait,
  type Drawer,
  type GameScreen,
  type SuppliersRequest,
  type Tab,
  type TabRequest,
} from "../gameScreen";
import { useLateLoading } from "../loading";
import { fill, messages } from "../messages";
import { openCount } from "../offers";
import { handResult } from "../outcome";
import { leaveGame, takeJoined } from "../play";
import { followLink, navigate, pathOf, setLeaveGuard, shell, showWrongAddress } from "../router";
import { SpeedTracker } from "../speed";
import { GameStore } from "../stores/game";
import { tokenMs } from "../tokens";

const props = defineProps<{ game: string }>();

const g = messages.game;
const store = new GameStore(props.game);
const speed = new SpeedTracker(store);
if (takeJoined(props.game)) speed.joined();
const model = store.model;
// @spec-link [[specification_game_screen_modes]]
const mode = computed(() => gameMode(model));
// @spec-link [[specification_game_screen_modes]]
const wait = computed(() => tryAgainWait(model));

// --- Drawers -------------------------------------------------------------------

const drawer = ref<Drawer | null>(null);
let opener: HTMLElement | null = null;

// The Suppliers drawer's target: the button opens it at its top.
const suppliers = ref<SuppliersRequest>({ at: "top" });

// @spec-link [[specification_ui_v04_screen_slots]]
function toggleDrawer(which: Drawer, from: HTMLElement | null): void {
  if (drawer.value === which) {
    closeDrawer();
    return;
  }
  if (which === "suppliers") suppliers.value = { at: "top" };
  drawer.value = which;
  opener = from;
}

// @spec-link [[specification_ui_v04_screen_slots]]
function openSuppliers(request: SuppliersRequest, from: HTMLElement | null): void {
  suppliers.value = request;
  if (drawer.value === "suppliers") return;
  drawer.value = "suppliers";
  opener = from;
}

// @spec-link [[specification_ui_v04_screen_slots]]
function closeDrawer(): void {
  const was = drawer.value;
  drawer.value = null;
  const back = opener;
  opener = null;
  void nextTick(() => {
    if (back?.isConnected === true || was !== "suppliers") {
      back?.focus();
      return;
    }
    // The Suppliers drawer's opener is gone (a notice scrolled out, a part
    // row no longer offering its action): the Suppliers button, or View
    // while the top bar is folded (screens/suppliers, Focus and Keyboard).
    const shown = (selector: string) => {
      const el = document.querySelector<HTMLElement>(selector);
      return el !== null && el.getClientRects().length > 0 ? el : null;
    };
    (
      shown('.topbar-unfolded[aria-controls="drawer-suppliers"]') ??
      shown('.topbar-folded[aria-haspopup="menu"]')
    )?.focus();
  });
}

// --- Tabs ------------------------------------------------------------------------

// The shown tab is kept for the tab's session and restored on a reload;
// on entering a game, the Offers tab while an offer is open, otherwise
// the Alerts tab while it has no alert rule, the Customers tab otherwise
// (screens/game, Tab Switching: Initial tab). An open offer is known from
// the state, so the choice waits for it, unless its read failed.
const tabKey = `archgm.tab.${props.game}`;

function storedTab(): Tab | null {
  let stored: string | null = null;
  try {
    stored = sessionStorage.getItem(tabKey);
  } catch {
    // Storage refused: the initial tab.
  }
  return (TABS as readonly string[]).includes(stored ?? "") ? (stored as Tab) : null;
}

const restored = storedTab();
const tabRequest = ref<TabRequest>({ tab: restored ?? "customers" });
let chosen = restored !== null;

function showTab(request: TabRequest): void {
  chosen = true;
  tabRequest.value = request;
  try {
    sessionStorage.setItem(tabKey, request.tab);
  } catch {
    // Storage refused: the tab holds for this page.
  }
}

watch(
  [() => model.state, () => model.alerts, () => model.parts.state.status],
  ([state, alerts, stateRead]) => {
    if (chosen) return;
    if (openCount(state) > 0) {
      chosen = true;
      tabRequest.value = { tab: "offers" };
      return;
    }
    if (alerts === null || (state === null && stateRead !== "failed")) return;
    chosen = true;
    tabRequest.value = { tab: alerts.alerts.length === 0 ? "alerts" : "customers" };
  },
  { immediate: true },
);

// --- Leaving ---------------------------------------------------------------------

// Any move inside the app away from a game this tab plays sends leave
// first (flows/leave-and-watch, Leaving: In-app navigation).
let removeGuard: (() => void) | null = null;
watch(
  mode,
  (now) => {
    removeGuard?.();
    removeGuard = null;
    if (controlsPresent(now)) {
      removeGuard = setLeaveGuard(async () => {
        await leaveGame(model.id);
      });
    }
  },
  { immediate: true },
);

async function leave(): Promise<void> {
  removeGuard?.();
  removeGuard = null;
  const outcome = await leaveGame(model.id);
  navigate(outcome === "ended" ? pathOf({ name: "result", game: model.id }) : "/");
}

// --- The end -----------------------------------------------------------------------

// The result replaces the screen, in the history too (flows/game-end,
// Routing Rules): at the end message, playing or watching, with the result
// it brought; or, read by the result, when the game is found ended by a
// tab that held its lease or by a reconnection. A game opened ended with
// no lease, by a link or the result's button, stays here in its Ended
// state. The move waits for the store to end the connection (which
// forgets the lease): a frame can say ended before the end message comes.
// @spec-link [[rule_ui_shows_result_at_end]]
let heldLease = model.lease !== null;
// @spec-link [[rule_ui_shows_result_at_end]]
let wasConnected = false;
watch(
  () => model.lease,
  (lease) => {
    if (lease !== null) heldLease = true;
  },
);
watch(
  () => model.connection,
  (now) => {
    if (now === "connected") wasConnected = true;
    if (now !== "ended") return;
    if (model.result === null && !heldLease && !wasConnected) return;
    removeGuard?.();
    removeGuard = null;
    if (model.result !== null && model.state !== null) {
      handResult(model.id, { result: model.result, state: model.state });
    }
    navigate(pathOf({ name: "result", game: model.id }), { replace: true });
  },
);

// --- Not current ------------------------------------------------------------------

const stale = ref(false);
let staleTimer: ReturnType<typeof setTimeout> | undefined;
watch(
  () => model.connection === "reconnecting" || model.connection === "unreachable",
  (down) => {
    clearTimeout(staleTimer);
    if (!down) {
      stale.value = false;
      return;
    }
    staleTimer = setTimeout(() => (stale.value = true), tokenMs("--stale-after"));
  },
);

const screen: GameScreen = {
  store,
  model,
  mode,
  wait,
  stale,
  speed,
  drawer,
  suppliers,
  showTab,
  toggleDrawer,
  openSuppliers,
  leave,
};
provide(gameScreenKey, screen);

// --- States ------------------------------------------------------------------------

const loading = computed(
  () =>
    model.state === null &&
    model.connection !== "not_found" &&
    model.parts.state.status !== "failed",
);
const late = useLateLoading(loading);
const loadFailed = computed(() => model.state === null && model.parts.state.status === "failed");
const notFound = computed(() => model.connection === "not_found");
const running = computed(() => (model.status === null ? null : model.status === "running"));

// Without a game (screens/game, Without a Game): Game not found, on any
// read, and the opening read's Error show the bare frame: no rail, notices
// strip, banners or alert strip, the top bar with the product mark only,
// the message's first line the page's only h1. Reached while the game was
// shown, every drawer closes, without returning focus to its opener; the
// top bar closes its View menu, and the term tips close with the parts
// they belong to. Focus moves to the h1, except after the Loading of a
// full page load.
// @spec-link [[ui_game_screen_regions]]
const bare = computed(() => notFound.value || loadFailed.value);
const bareHeading = useTemplateRef<HTMLHeadingElement>("bareHeading");
let focusBare = shell.moved;
watch(
  () => model.state !== null,
  (shown) => {
    if (shown) focusBare = true;
  },
);
watch(bare, (now) => {
  if (!now) return;
  drawer.value = null;
  opener = null;
  if (focusBare) void nextTick(() => bareHeading.value?.focus());
});

function tryAgain(): void {
  focusBare = true;
  store.readOpening();
}

watch(
  () => model.connection,
  (now) => {
    if (now === "wrong_address") showWrongAddress();
  },
);

// While the page is hidden, the title starts with the count of firing,
// unacknowledged alerts; it never alternates or blinks (screens/game,
// Alert Strip: Tab title).
const hidden = ref(document.visibilityState === "hidden");
const onVisibility = () => (hidden.value = document.visibilityState === "hidden");
document.addEventListener("visibilitychange", onVisibility);
const firingCount = computed(() => (model.alerts?.alerts ?? []).filter(isUnacknowledged).length);
watch(
  () =>
    [
      notFound.value ? "not-found" : loadFailed.value ? "not-loaded" : null,
      model.state?.scenario.title,
      hidden.value ? firingCount.value : 0,
    ] as const,
  ([without, title, n]) => {
    if (without === "not-found") document.title = g.titleNotFound;
    else if (without === "not-loaded") document.title = g.titleNotLoaded;
    else if (title === undefined) document.title = messages.app.name;
    else document.title = n > 0 ? fill(g.titleFiring, { n, title }) : fill(g.title, { title });
  },
  { immediate: true },
);

onMounted(() => store.start());
onUnmounted(() => {
  document.removeEventListener("visibilitychange", onVisibility);
  removeGuard?.();
  clearTimeout(staleTimer);
  store.stop();
  speed.dispose();
});
</script>

<!-- @spec-link [[ui_game_screen_regions]] -->
<template>
  <div class="layout-game">
    <TopBar :bare="bare" />
    <GameBanners v-if="!bare" />
    <AlertStrip v-if="!bare" />
    <div class="layout-game-body" :data-frame="bare ? 'bare' : undefined">
      <BriefingDrawer
        v-if="drawer === 'briefing'"
        :game="model.state"
        :running="running"
        @close="closeDrawer"
      />
      <GlossaryDrawer v-else-if="drawer === 'glossary'" @close="closeDrawer" />
      <SuppliersDrawer
        v-else-if="drawer === 'suppliers'"
        :request="suppliers"
        @close="closeDrawer"
      />
      <!-- One column no wider than the stage, as the body's: the drawing's
           width never widens it, so the map scales, then scrolls. -->
      <main class="layout-stage" data-region="stage">
        <MapView v-if="model.state && !bare" />
        <section v-else data-region="map" aria-labelledby="map-heading">
          <h2 v-if="!bare" id="map-heading" class="visually-hidden">{{ g.mapHeading }}</h2>
          <div v-if="notFound" class="stack empty-state">
            <h1 id="map-heading" ref="bareHeading" tabindex="-1">{{ g.notFound }}</h1>
            <p>{{ fill(g.notFoundText, { game: model.id }) }}</p>
            <p>
              <a class="btn btn-primary" href="/" @click="followLink($event, '/')">{{
                g.backToGames
              }}</a>
            </p>
          </div>
          <div v-else-if="loadFailed" class="load-error">
            <h1 id="map-heading" ref="bareHeading" tabindex="-1">{{ g.notLoaded }}</h1>
            <button type="button" class="btn" @click="tryAgain">
              {{ messages.tryAgain }}
            </button>
            <a class="btn btn-quiet" href="/" @click="followLink($event, '/')">{{
              g.backToGames
            }}</a>
          </div>
          <p v-else-if="late" class="loading-line">{{ g.loadingGame }}</p>
        </section>
        <NoticesStrip v-if="!bare" />
      </main>
      <GameRail v-if="!bare" :request="tabRequest" :stale="stale" />
    </div>
  </div>
</template>
