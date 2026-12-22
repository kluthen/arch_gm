<script setup lang="ts">
// The game screen's top bar (screens/game, Top Bar): the product mark,
// the title button that opens the briefing, the clock, the speed group,
// Suppliers (in a game whose view gives a supplier), Terms and Projection
// (folded into View at compact and in Projection
// mode below wide), and Leave game. It never wraps: it folds, by
// ui_common.css 4.18's classes. Leave game is in the DOM only while this
// tab plays the game, and disabled while reconnecting; the speed group is
// absent once the game has ended.
// @spec-link [[req_ui_game_screen]]
// @spec-link [[rule_ui_legible_when_projected]]
// @spec-link [[rule_on_screen_definitions_from_lexicon]]
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  useId,
  useTemplateRef,
  watch,
} from "vue";
import { display, setDisplay } from "../display";
import { controlsPresent, useGameScreen } from "../gameScreen";
import { hasSuppliers } from "../hardware";
import { fill, messages } from "../messages";
import { followLink, shell } from "../router";
import { useCompact } from "../viewport";
import Clock from "./Clock.vue";
import ControlTip from "./ControlTip.vue";
import SpeedControl from "./SpeedControl.vue";

const props = defineProps<{
  /** Without a game (Game not found, the opening read's Error): the bar
   * holds only the product mark. */
  bare?: boolean;
}>();

const g = messages.game;
const screen = useGameScreen();
const compact = useCompact();
const titleDescId = useId();
const { model, mode, drawer } = screen;

// @spec-link [[specification_game_screen_modes]]
const playing = computed(() => controlsPresent(mode.value));
// @spec-link [[specification_game_screen_modes]]
const reconnecting = computed(() => mode.value === "reconnecting");
const title = computed(() => model.state?.scenario.title ?? "");

const projection = computed(() => display.value === "projection");
// Present while the view gives a supplier, in every mode: it only reads.
// @spec-link [[specification_ui_v04_screen_slots]]
const suppliers = computed(() => hasSuppliers(model.state));
// The title button's name, whether or not the game id line is shown.
const titleName = computed(() => fill(g.titleName, { title: title.value, game: model.id }));

const h1 = useTemplateRef<HTMLHeadingElement>("h1");
const titleButton = useTemplateRef<HTMLButtonElement>("titleButton");
const termsButton = useTemplateRef<HTMLButtonElement>("termsButton");
const suppliersButton = useTemplateRef<HTMLButtonElement>("suppliersButton");
const viewButton = useTemplateRef<HTMLButtonElement>("viewButton");

function toggleProjection(): void {
  setDisplay(projection.value ? "default" : "projection");
}

// --- Leave game ----------------------------------------------------------------

const leaving = ref(false);
// @spec-link [[rule_leave_is_the_only_stop]]
async function leave(): Promise<void> {
  if (leaving.value || reconnecting.value) return;
  leaving.value = true;
  await screen.leave();
}

// --- The View menu -----------------------------------------------------------------

const menuOpen = ref(false);
const menu = useTemplateRef<HTMLElement>("menu");
const place = ref({ top: 0, left: 0 });

async function openMenu(): Promise<void> {
  const rect = viewButton.value?.getBoundingClientRect();
  if (rect !== undefined) {
    place.value = { top: rect.bottom + window.scrollY, left: rect.left + window.scrollX };
  }
  menuOpen.value = true;
  await nextTick();
  menu.value?.querySelector<HTMLElement>("[role^=menuitem]")?.focus();
}

function closeMenu(refocus: boolean): void {
  menuOpen.value = false;
  if (refocus) viewButton.value?.focus();
}

function onViewKey(event: KeyboardEvent): void {
  if (event.key === "ArrowDown") {
    event.preventDefault();
    void openMenu();
  }
}

function onMenuKey(event: KeyboardEvent): void {
  const items = [...(menu.value?.querySelectorAll<HTMLElement>("[role^=menuitem]") ?? [])];
  const at = items.indexOf(document.activeElement as HTMLElement);
  if (event.key === "ArrowDown" || event.key === "ArrowUp") {
    event.preventDefault();
    const step = event.key === "ArrowDown" ? 1 : -1;
    items[(at + step + items.length) % items.length]?.focus();
  } else if (event.key === "Escape") {
    event.preventDefault();
    event.stopPropagation();
    closeMenu(true);
  } else if (event.key === "Tab") {
    closeMenu(false);
  }
}

// @spec-link [[specification_ui_v04_screen_slots]]
function menuSuppliers(): void {
  closeMenu(false);
  screen.toggleDrawer("suppliers", viewButton.value);
}

function menuTerms(): void {
  closeMenu(false);
  screen.toggleDrawer("glossary", viewButton.value);
}

function menuProjection(): void {
  toggleProjection();
  closeMenu(true);
}

function onOutside(event: PointerEvent): void {
  const target = event.target as Node | null;
  if (target === null || menu.value?.contains(target) || viewButton.value?.contains(target)) return;
  closeMenu(false);
}
// Without a game, the View menu closes, focus staying where the screen puts it.
watch(
  () => props.bare,
  (bare) => {
    if (bare) closeMenu(false);
  },
);
watch(menuOpen, (open) => {
  if (open) document.addEventListener("pointerdown", onOutside, true);
  else document.removeEventListener("pointerdown", onOutside, true);
});
onBeforeUnmount(() => document.removeEventListener("pointerdown", onOutside, true));

// After a page change inside the app, focus moves to the h1.
onMounted(() => {
  if (shell.moved) h1.value?.focus();
});
</script>

<template>
  <header class="layout-game-topbar topbar" data-region="topbar">
    <a
      class="brand topbar-unfolded"
      href="/"
      :aria-label="playing ? g.brandLabelLeaves : g.brandLabel"
      @click="followLink($event, '/')"
      >{{ g.brand }}</a
    >
    <template v-if="!bare">
      <h1 ref="h1" tabindex="-1">
        <button
          v-if="model.state"
          ref="titleButton"
          type="button"
          class="topbar-title"
          :aria-describedby="titleDescId"
          :aria-expanded="drawer === 'briefing' ? 'true' : 'false'"
          aria-controls="drawer-briefing"
          @click="screen.toggleDrawer('briefing', titleButton)"
        >
          <span class="visually-hidden">{{ titleName }}</span>
          <b aria-hidden="true">{{ title }}</b>
          <span class="data ink-2 text-sm topbar-detail" aria-hidden="true">{{ model.id }}</span>
        </button>
        <div v-else class="skeleton"></div>
      </h1>
      <span :id="titleDescId" class="visually-hidden">{{ g.titleDescription }}</span>
      <Clock />
      <SpeedControl v-if="mode !== 'ended'" />
      <div class="topbar-actions">
        <button
          v-if="suppliers"
          ref="suppliersButton"
          type="button"
          class="btn btn-sm topbar-unfolded"
          :aria-expanded="drawer === 'suppliers' ? 'true' : 'false'"
          aria-controls="drawer-suppliers"
          @click="screen.toggleDrawer('suppliers', suppliersButton)"
        >
          {{ g.suppliers }}
        </button>
        <button
          ref="termsButton"
          type="button"
          class="btn btn-quiet topbar-unfolded"
          :aria-expanded="drawer === 'glossary' ? 'true' : 'false'"
          aria-controls="drawer-glossary"
          @click="screen.toggleDrawer('glossary', termsButton)"
        >
          {{ g.terms }}
        </button>
        <button
          type="button"
          class="btn btn-sm topbar-unfolded"
          :aria-pressed="projection ? 'true' : 'false'"
          @click="toggleProjection"
        >
          {{ g.projection }}
        </button>
        <button
          ref="viewButton"
          type="button"
          class="btn btn-sm topbar-folded"
          aria-haspopup="menu"
          :aria-expanded="menuOpen ? 'true' : 'false'"
          @click="menuOpen ? closeMenu(true) : openMenu()"
          @keydown="onViewKey"
        >
          {{ g.view }}
        </button>
        <ControlTip v-if="playing" :text="reconnecting ? g.reconnecting : g.leaveDescription">
          <template #default="{ describedBy }">
            <button
              type="button"
              class="btn"
              :class="{ 'btn-sm': projection || compact }"
              :aria-describedby="describedBy"
              :aria-busy="leaving ? 'true' : undefined"
              :aria-disabled="reconnecting ? 'true' : undefined"
              @click="leave"
            >
              {{ g.leave }}
            </button>
          </template>
        </ControlTip>
      </div>
    </template>
    <Teleport to="body">
      <div
        v-if="menuOpen"
        ref="menu"
        class="popover"
        role="menu"
        :aria-label="g.view"
        :style="{ top: `${place.top}px`, left: `${place.left}px` }"
        @keydown="onMenuKey"
      >
        <button
          v-if="suppliers"
          type="button"
          class="menu-item"
          role="menuitem"
          @click="menuSuppliers"
        >
          {{ g.viewSuppliers }}
        </button>
        <button type="button" class="menu-item" role="menuitem" @click="menuTerms">
          {{ g.viewTerms }}
        </button>
        <button
          type="button"
          class="menu-item"
          role="menuitemcheckbox"
          :aria-checked="projection ? 'true' : 'false'"
          @click="menuProjection"
        >
          {{ g.viewProjection }}
        </button>
      </div>
    </Teleport>
  </header>
</template>
