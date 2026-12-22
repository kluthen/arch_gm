<script setup lang="ts">
// The notices strip (screens/game, Notices Strip): the game's messages,
// newest first, each with its time, its severity in words as well as
// colour (an outline chip, never the alert's tag) and its words, worded by
// the UI from its kind and fields (notices.ts). A notice never interrupts
// play and never changes the speed: new rows arrive without motion and
// take no focus; only a critical one is read out, politely, and an
// offer's arrival or lapse, whose deadline runs in game time. An offer's
// arrival links to the offer in the Offers tab; a hardware notice to its
// site or box, a repair ticket's to the Suppliers drawer at the ticket.
// @spec-link [[rule_ui_reads_player_view_only]]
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
import { gameInstant, rowTime } from "../format";
import { useGameScreen } from "../gameScreen";
import { fill, messages } from "../messages";
import { noticeWords, type NoticeContext, type NoticeLink } from "../notices";
import { severityChip } from "../severity";
import type { NoticeRow } from "../stores/game";
import TermTip from "./TermTip.vue";

const n = messages.notices;
const screen = useGameScreen();
const { model, store, wait } = screen;
const id = useId();
const listId = `${id}-list`;

// --- Collapsed ----------------------------------------------------------------

const storeKey = "archgm.notices";
function storedCollapsed(): boolean {
  try {
    return sessionStorage.getItem(storeKey) === "collapsed";
  } catch {
    return false;
  }
}
const collapsed = ref(storedCollapsed());
function toggle(): void {
  collapsed.value = !collapsed.value;
  try {
    sessionStorage.setItem(storeKey, collapsed.value ? "collapsed" : "open");
  } catch {
    // Storage refused: the choice holds for this page.
  }
}

// The stage carries the strip's state (ui_common.css 4.14): the strip
// sets it on the stage it is mounted in.
const root = useTemplateRef<HTMLElement>("root");
function markStage(): void {
  const stage = root.value?.closest<HTMLElement>(".layout-stage");
  if (stage === null || stage === undefined) return;
  if (collapsed.value) stage.dataset.notices = "collapsed";
  else delete stage.dataset.notices;
}
watch(collapsed, markStage, { flush: "post" });

// --- Rows -----------------------------------------------------------------------

// The clock's game day is all the wording reads of it (an "up at" on
// another day says its day): the rows are worded again once a day, not
// on every frame.
const clockDay = computed(() =>
  model.state === null ? "" : `${model.state.time.slice(0, 10)}T00:00:00Z`,
);

const context = computed<NoticeContext | null>(() => {
  const s = model.state;
  if (s === null) return null;
  return {
    boxes: s.boxes,
    segments: s.segments,
    offers: s.offers,
    ...(s.sites === undefined ? {} : { sites: s.sites }),
    ...(s.inventory === undefined ? {} : { inventory: s.inventory }),
    durability: s.durability,
    currency: s.scenario.currency,
    clock: clockDay.value,
    start: s.start,
    end: s.end,
    objectives: s.objectives,
  };
});

const page = 200;
const shown = ref(page);

/** Rows that arrived while the list was scrolled away from its top. */
const fresh = ref(new WeakSet<NoticeRow>());
const freshCount = ref(0);

// @spec-link [[specification_ui_notice_wording]]
const rows = computed(() => {
  const ctx = context.value;
  if (ctx === null) return [];
  const all = model.notices;
  const out = [];
  for (let i = all.length - 1; i >= 0 && out.length < shown.value; i--) {
    const row = all[i] as NoticeRow;
    const words = noticeWords(row, ctx);
    out.push({
      key: row.n ?? `s${row.tick}-${i}`,
      row,
      time: rowTime(row.time),
      instant: gameInstant(row.time),
      chip: severityChip(row.severity),
      words,
      fresh: fresh.value.has(row),
    });
  }
  return out;
});
const more = computed(() => model.notices.length > shown.value);

const part = computed(() => model.parts.notices);
const failed = computed(() => part.value.status === "failed" && model.notices.length === 0);
const loading = computed(
  () =>
    !failed.value &&
    (context.value === null || (part.value.status !== "loaded" && model.notices.length === 0)),
);

// --- New notices ------------------------------------------------------------------

const list = useTemplateRef<HTMLElement>("list");
const atTop = ref(true);
function onScroll(): void {
  const top = (list.value?.scrollTop ?? 0) <= 0;
  atTop.value = top;
  if (top && freshCount.value > 0) {
    fresh.value = new WeakSet();
    freshCount.value = 0;
  }
}

const announcement = ref("");

// A notice the stream brings: marked new while the list is scrolled away,
// and read out when it is critical. Rows the journal's reads bring are
// not news.
const unlisten = store.listen({
  // @spec-link [[rule_alerts_and_notices_never_look_alike]]
  message(message) {
    if (message.type !== "notice") return;
    const row = model.notices.at(-1);
    if (row === undefined) return;
    if (!atTop.value && !collapsed.value) {
      fresh.value.add(row);
      freshCount.value++;
    }
    const ctx = context.value;
    if (ctx === null) return;
    if (row.severity === "critical") {
      announcement.value = fill(n.critical, { words: noticeWords(row, ctx).text });
    } else if (row.kind === "offer_received" || row.kind === "offer_lapsed") {
      announcement.value = fill(n.offerAnnounced, { words: noticeWords(row, ctx).text });
    }
  },
});

function toTop(): void {
  const el = list.value;
  if (el === null) return;
  el.scrollTop = 0;
  onScroll();
  el.querySelector<HTMLElement>(".notice-row")?.focus();
}

function openBriefing(event: MouseEvent): void {
  screen.toggleDrawer("briefing", event.currentTarget as HTMLElement);
}

/** "Read the offer"'s accessible name, with the offer's title. */
function offerLabel(offer: string): string {
  const title = model.state?.offers.find((o) => o.id === offer)?.title ?? offer;
  return fill(n.readOfferLabel, { title });
}

function readOffer(offer: string): void {
  screen.showTab({ tab: "offers", offer });
}

/** A hardware link's words and accessible name. */
function linkWords(link: NoticeLink): { text: string; label: string } {
  switch (link.kind) {
    case "site":
      return { text: n.openSite, label: fill(n.openSiteLabel, { site: link.label }) };
    case "box":
      return { text: n.openBox, label: fill(n.openBoxLabel, { box: link.label }) };
    case "ticket":
      return { text: n.openSuppliers, label: fill(n.openSuppliersLabel, { part: link.part }) };
  }
}

/** Focus to the shown panel's heading: the Site tab's site title or the Box tab's box title. */
function focusPanelHeading(): void {
  void nextTick(() =>
    document.querySelector<HTMLElement>('[role="tabpanel"] h2[data-part="panel-title"]')?.focus(),
  );
}

/**
 * Open site selects the site, Open box the box, each showing its tab with
 * focus on its heading; Open in Suppliers opens the drawer at the ticket.
 */
// @spec-link [[specification_ui_notice_wording]]
function follow(link: NoticeLink, event: MouseEvent): void {
  switch (link.kind) {
    case "site":
      store.selectSite(link.id);
      screen.showTab({ tab: "box", site: link.id });
      focusPanelHeading();
      return;
    case "box":
      store.selectBox(link.id);
      screen.showTab({ tab: "box", box: link.id });
      focusPanelHeading();
      return;
    case "ticket":
      screen.openSuppliers(
        { at: "ticket", ticket: link.id },
        event.currentTarget as HTMLElement | null,
      );
  }
}

onMounted(markStage);
onBeforeUnmount(() => {
  unlisten();
  const stage = root.value?.closest<HTMLElement>(".layout-stage");
  if (stage) delete stage.dataset.notices;
});
</script>

<!-- @spec-link [[ui_game_screen_regions]] -->
<template>
  <section ref="root" class="notices" data-region="notices-strip" aria-labelledby="notices-heading">
    <div class="notices-head">
      <h2 id="notices-heading" class="caps">
        <TermTip term="notice">{{ messages.game.noticesHeading }}</TermTip>
      </h2>
      <span class="text-sm ink-2">{{ messages.game.noticesZone }}</span>
      <button
        type="button"
        class="btn btn-quiet btn-sm"
        :aria-expanded="collapsed ? 'false' : 'true'"
        :aria-controls="listId"
        @click="toggle"
      >
        {{ collapsed ? n.expand : n.collapse }}
      </button>
    </div>
    <div class="notices-body">
      <p v-if="failed" class="load-error">
        {{ n.notLoaded }}
        <button
          type="button"
          class="btn btn-sm"
          :aria-disabled="wait !== null ? 'true' : undefined"
          :aria-describedby="wait !== null ? `${id}-wait` : undefined"
          @click="wait === null && store.reread('notices')"
        >
          {{ messages.tryAgain }}
        </button>
        <span v-if="wait !== null" :id="`${id}-wait`" class="field-hint">{{ wait }}</span>
      </p>
      <ol v-else-if="loading" :id="listId" class="notices-list" aria-busy="true">
        <li v-for="i in 3" :key="i" class="notice-row">
          <div class="skeleton"></div>
          <div class="skeleton"></div>
          <div class="skeleton"></div>
        </li>
      </ol>
      <p v-else-if="rows.length === 0" :id="listId" class="empty-state">{{ n.empty }}</p>
      <template v-else>
        <ol :id="listId" ref="list" class="notices-list" @scroll="onScroll">
          <li
            v-for="r in rows"
            :key="r.key"
            class="notice-row"
            tabindex="-1"
            :data-severity="r.row.severity"
            :data-kind="r.row.kind"
            :data-new="r.fresh ? 'true' : undefined"
          >
            <span class="notice-time"
              ><span aria-hidden="true">{{ r.time }}</span
              ><span class="visually-hidden">{{ r.instant }}</span></span
            >
            <span :class="r.chip.className">{{ r.chip.text }}</span>
            <span class="notice-text"
              ><template v-if="r.words.term"
                ><TermTip :term="r.words.term.key">{{ r.words.term.words }}</TermTip
                >{{ r.words.text.slice(r.words.term.words.length) }}</template
              ><template v-else>{{ r.words.text }}</template
              ><template v-if="r.words.briefing"
                >{{ " "
                }}<button type="button" class="link" @click="openBriefing">
                  {{ n.readBriefing }}
                </button></template
              ><template v-if="r.words.offer !== undefined"
                >{{ " "
                }}<button
                  type="button"
                  class="link"
                  :aria-label="offerLabel(r.words.offer)"
                  @click="readOffer(r.words.offer)"
                >
                  {{ n.readOffer }}
                </button></template
              ><template v-if="r.words.link !== undefined"
                >{{ " "
                }}<button
                  type="button"
                  class="link"
                  :aria-label="linkWords(r.words.link).label"
                  :data-link="r.words.link.kind"
                  @click="follow(r.words.link, $event)"
                >
                  {{ linkWords(r.words.link).text }}
                </button></template
              ></span
            >
          </li>
          <li v-if="more" class="notice-row">
            <button type="button" class="btn btn-quiet btn-sm" @click="shown += page">
              {{ n.older }}
            </button>
          </li>
        </ol>
        <button
          v-if="freshCount > 0 && !atTop"
          type="button"
          class="btn btn-sm notices-new"
          @click="toTop"
        >
          {{ freshCount === 1 ? n.newOne : fill(n.newMany, { n: freshCount }) }}
        </button>
      </template>
    </div>
    <div class="visually-hidden" aria-live="polite">{{ announcement }}</div>
  </section>
</template>
