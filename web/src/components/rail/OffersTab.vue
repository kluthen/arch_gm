<script lang="ts">
// The Offers tab (screens/offers; flows/offers): the open offers, the
// soonest deadline first, each with its terms in the server's words, its
// deadline and time left, and exactly the listing's answers to it; then
// the answered and lapsed offers, newest first, their terms behind a
// toggle. An answer is sent only from its inline confirmation, once; a
// card moves to the answered list when the re-read state says so, never
// before; a refusal shows its words under the card and is never resent.
// @spec-link [[req_ui_game_screen]]
// @spec-link [[rule_ui_holds_no_rule]]
import type { GameStore } from "../../stores/game";

// Each answered offer's terms stay shown or hidden for as long as the game
// screen is open, across tab switches (screens/offers, Details toggle).
const expandedBy = new WeakMap<GameStore, Set<string>>();
</script>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, useId, useTemplateRef, watch } from "vue";
import { sendAnswer, type ActionEntry } from "../../actions";
import { controlsPresent, useGameScreen, type TabRequest } from "../../gameScreen";
import { useLateLoading } from "../../loading";
import { fill, messages } from "../../messages";
import {
  answerBy,
  answeredSorted,
  answersFor,
  categoryWords,
  offerTimeLeft,
  openSorted,
  statusChip,
  statusLine,
  type Offer,
} from "../../offers";
import type { FieldWords } from "../../refusals";
import { showWrongAddress } from "../../router";
import TermTip from "../TermTip.vue";

// @spec-link [[ui_game_screen_regions]]
const props = defineProps<{ request: TabRequest & { tab: "offers" } }>();

defineOptions({ name: "OffersTab" });

const o = messages.offers;
const screen = useGameScreen();
// @spec-link [[ui_game_screen_regions]]
const { model, store, mode, wait } = screen;
const id = useId();

// --- The offers ---------------------------------------------------------------------

const state = computed(() => model.state);
const open = computed(() => openSorted(state.value));
// @spec-link [[rule_offer_accept_decline_lapse]]
const answered = computed(() => answeredSorted(state.value));
const none = computed(() => open.value.length === 0 && answered.value.length === 0);
const clock = computed(() => state.value?.time ?? null);
const ended = computed(() => mode.value === "ended");

/** The controls that change the game are on the page (Playing, Reconnecting). */
// @spec-link [[rule_watching_is_read_only]]
const controls = computed(() => controlsPresent(mode.value));
const reconnecting = computed(() => mode.value === "reconnecting");

const listingFailed = computed(() => model.parts.actions.status === "failed");
const listingLoading = computed(() => !listingFailed.value && model.actions === null);
const lateListing = useLateLoading(listingLoading);

const ids = {
  title: (offer: string) => `${id}-title-${offer}`,
  details: (offer: string) => `${id}-details-${offer}`,
  hint: `${id}-reconnecting`,
  wait: `${id}-wait`,
};

/** The listing's answers to an open offer: Accept and Decline, each only when listed. */
// @spec-link [[rule_ui_offers_exactly_the_listing]]
// @spec-link [[rule_offer_answer_actions]]
function answerEntries(offer: Offer): ActionEntry[] {
  const a = answersFor(model.actions, offer.id);
  return [a.accept, a.decline].filter((e): e is ActionEntry => e !== null);
}

const answerWords = (entry: ActionEntry) => (entry.kind === "accept_offer" ? o.accept : o.decline);
const answerLabel = (entry: ActionEntry, offer: Offer) =>
  fill(entry.kind === "accept_offer" ? o.acceptLabel : o.declineLabel, { title: offer.title });

// --- Confirming and sending ------------------------------------------------------------

/** The card whose confirmation is open, and the answer it asks about: one at a time. */
const confirming = ref<{ offer: string; entry: ActionEntry } | null>(null);
/** The offer whose answer is on its way, until the state shows it answered or a refusal arrives. */
const busy = ref<string | null>(null);
/** A refused answer's words, per offer, until the card's next answer or the tab is left. */
// @spec-link [[rule_ui_shows_refusals_in_words]]
const refusals = reactive(new Map<string, FieldWords>());
/** The offers answered from this tab, to announce once their card moves. */
const sentFrom = new Set<string>();
const announcement = ref("");

const root = useTemplateRef<HTMLElement>("root");
const answerButtons = new Map<string, HTMLElement>();
function setAnswerButton(key: string, el: unknown): void {
  if (el instanceof HTMLElement) answerButtons.set(key, el);
  else answerButtons.delete(key);
}
const buttonKey = (offer: string, kind: string) => `${offer} ${kind}`;

function card(offer: string): HTMLElement | null {
  return (
    root.value?.querySelector<HTMLElement>(`.offer-card[data-offer="${CSS.escape(offer)}"]`) ?? null
  );
}

function focusIn(offer: string, selector: string): void {
  void nextTick(() => card(offer)?.querySelector<HTMLElement>(selector)?.focus());
}

const REFUSAL = '[data-part="offer-refusal"] .field-error';

function ask(offer: Offer, entry: ActionEntry): void {
  if (reconnecting.value || busy.value !== null) return;
  confirming.value = { offer: offer.id, entry };
  focusIn(offer.id, '[data-part="keep-deciding"]');
}

function keepDeciding(): void {
  const c = confirming.value;
  if (c === null || busy.value === c.offer || reconnecting.value) return;
  confirming.value = null;
  void nextTick(() => answerButtons.get(buttonKey(c.offer, c.entry.kind))?.focus());
}

// @spec-link [[rule_offer_answer_actions]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
async function confirm(): Promise<void> {
  const c = confirming.value;
  if (c === null || reconnecting.value || busy.value !== null) return;
  refusals.delete(c.offer);
  busy.value = c.offer;
  sentFrom.add(c.offer);
  const sent = await sendAnswer(model.id, c.entry);
  store.reread("state");
  store.reread("actions");
  if (sent.accepted) return; // busy until the re-read state shows the offer answered
  busy.value = null;
  sentFrom.delete(c.offer);
  if (confirming.value?.offer === c.offer) confirming.value = null;
  if (sent.words === "wrong-address") {
    showWrongAddress();
    return;
  }
  refusals.set(c.offer, sent.words);
  focusIn(c.offer, REFUSAL);
}

// The controls leave the page (Watching, Game left, Ended): an open
// confirmation closes without sending.
watch(controls, (present) => {
  if (!present) confirming.value = null;
});

// A card moves to the answered list when the state says so: its
// confirmation closes, its busy state ends, focus held in it follows it
// (to its refusal's words when it was refused, else its Details toggle),
// and an answer given here is announced. Checked before the panel
// re-renders, while the card that leaves still holds focus.
watch(
  () => open.value.map((x) => x.id),
  (now, before) => {
    for (const offer of before ?? []) {
      if (now.includes(offer)) continue;
      const focused = document.activeElement;
      const held = focused !== null && card(offer)?.contains(focused) === true;
      if (confirming.value?.offer === offer) confirming.value = null;
      const mine = busy.value === offer;
      if (mine) busy.value = null;
      const moved = answered.value.find((x) => x.id === offer);
      if (sentFrom.delete(offer) && moved !== undefined && moved.status !== "lapsed") {
        const words = moved.status === "accepted" ? o.announceAccepted : o.announceDeclined;
        announcement.value = fill(words, { title: moved.title });
      }
      if (held || mine) {
        focusIn(offer, refusals.has(offer) && !mine ? REFUSAL : '[data-part="details-toggle"]');
      }
    }
  },
  { flush: "pre" },
);

// --- Answered offers' terms ---------------------------------------------------------------

function termsShown(): Set<string> {
  let shown = expandedBy.get(store);
  if (shown === undefined) {
    shown = reactive(new Set<string>());
    expandedBy.set(store, shown);
  }
  return shown;
}
const shownTerms = termsShown();

function toggleTerms(offer: string): void {
  if (shownTerms.has(offer)) shownTerms.delete(offer);
  else shownTerms.add(offer);
}

// --- Opening the tab ----------------------------------------------------------------------

/**
 * Opened on an offer (Read the offer), the panel scrolls its card to the
 * top at once and moves focus to its title, its terms shown when it was
 * answered since; opened by the tab, on entry, or on an offer it does not
 * have, it opens at its top and focus stays where the screen left it.
 */
async function openTab(): Promise<void> {
  const wanted = props.request.offer;
  if (wanted !== undefined && answered.value.some((x) => x.id === wanted)) {
    shownTerms.add(wanted);
  }
  await nextTick();
  const scroller = root.value?.closest<HTMLElement>(".layout-rail-scroll") ?? null;
  const target = wanted === undefined ? null : card(wanted);
  if (target === null) {
    if (scroller !== null) scroller.scrollTop = 0;
    return;
  }
  if (scroller !== null) {
    scroller.scrollTop += target.getBoundingClientRect().top - scroller.getBoundingClientRect().top;
  }
  target.querySelector<HTMLElement>(".offer-title")?.focus({ preventScroll: true });
}

onMounted(() => void openTab());
watch(
  () => props.request,
  () => void openTab(),
);
</script>

<template>
  <div ref="root" class="stack">
    <div class="visually-hidden" role="status" data-part="offers-status">{{ announcement }}</div>
    <span v-if="reconnecting" :id="ids.hint" hidden>{{ o.reconnecting }}</span>
    <section class="panel stack" data-part="offers-open" :aria-labelledby="`${id}-open`">
      <h3 :id="`${id}-open`" class="panel-head">
        {{ o.openBefore }}<TermTip term="offer">{{ o.openTerm }}</TermTip>
      </h3>
      <p
        v-if="listingFailed && open.length > 0"
        class="load-error"
        data-part="offers-listing-error"
      >
        {{ o.listingError }}
        <button
          type="button"
          class="btn btn-sm"
          :aria-disabled="wait !== null ? 'true' : undefined"
          :aria-describedby="wait !== null ? ids.wait : undefined"
          @click="wait === null && store.reread('actions')"
        >
          {{ messages.tryAgain }}
        </button>
        <span v-if="wait !== null" :id="ids.wait" class="field-hint">{{ wait }}</span>
      </p>
      <p v-if="none" class="empty-state" data-part="offers-open-empty">{{ o.empty }}</p>
      <p v-else-if="open.length === 0" class="empty-state" data-part="offers-open-empty">
        {{ o.openEmpty }}
      </p>
      <ol v-else class="stack">
        <li v-for="(offer, at) in open" :key="offer.id">
          <article
            class="offer-card"
            :data-offer="offer.id"
            :data-busy="busy === offer.id ? 'true' : undefined"
            :aria-labelledby="ids.title(offer.id)"
          >
            <div class="spread" data-part="offer-head">
              <span
                ><span class="kind-tag">{{ categoryWords(offer.category) }}</span
                ><span class="visually-hidden">{{ o.categoryAfter }}</span></span
              >
              <span class="chip chip-info">{{ o.open }}</span>
            </div>
            <h4 :id="ids.title(offer.id)" class="offer-title" tabindex="-1">{{ offer.title }}</h4>
            <p class="offer-text">{{ offer.offer }}</p>
            <div
              v-if="offer.requirements !== undefined"
              class="stack"
              data-part="offer-requirements"
            >
              <p class="text-sm ink-2">{{ o.requirements }}</p>
              <p class="offer-text">{{ offer.requirements }}</p>
            </div>
            <div class="stack" data-part="offer-effects">
              <p class="text-sm ink-2">{{ o.ifAccepted }}</p>
              <ul class="effect-list">
                <li v-for="(effect, n) in offer.effects" :key="n">
                  <span aria-hidden="true">→</span><span>{{ effect.text }}</span>
                </li>
              </ul>
            </div>
            <p class="countdown" data-part="countdown">
              <span>{{ answerBy(offer) }}</span>
              <span v-if="!ended && clock !== null" class="countdown-left">{{
                offerTimeLeft(offer, clock)
              }}</span>
            </p>
            <template v-if="controls && !listingFailed">
              <div v-if="listingLoading" class="stack" data-part="offer-answer" aria-busy="true">
                <div class="skeleton"></div>
                <p v-if="at === 0 && lateListing" class="loading-line">{{ messages.loading }}</p>
              </div>
              <div
                v-else-if="confirming?.offer === offer.id"
                class="inline-confirm inline-confirm-neutral"
                data-part="offer-confirm"
                @keydown.esc.stop="keepDeciding"
              >
                <span>{{
                  confirming.entry.kind === "accept_offer" ? o.acceptQuestion : o.declineQuestion
                }}</span>
                <button
                  type="button"
                  class="btn btn-sm"
                  data-part="confirm-answer"
                  :aria-busy="busy === offer.id ? 'true' : undefined"
                  :aria-disabled="busy === offer.id || reconnecting ? 'true' : undefined"
                  :aria-describedby="reconnecting ? ids.hint : undefined"
                  @click="confirm"
                >
                  <span v-if="busy === offer.id" class="spinner" aria-hidden="true"></span
                  >{{ answerWords(confirming.entry) }}
                </button>
                <button
                  type="button"
                  class="btn btn-quiet btn-sm"
                  data-part="keep-deciding"
                  :aria-disabled="busy === offer.id || reconnecting ? 'true' : undefined"
                  :aria-describedby="reconnecting ? ids.hint : undefined"
                  @click="keepDeciding"
                >
                  {{ o.keepDeciding }}
                </button>
              </div>
              <div
                v-else-if="answerEntries(offer).length > 0"
                class="cluster"
                data-part="offer-answer"
              >
                <button
                  v-for="entry in answerEntries(offer)"
                  :key="entry.kind"
                  :ref="(el) => setAnswerButton(buttonKey(offer.id, entry.kind), el)"
                  type="button"
                  class="btn"
                  :data-kind="entry.kind"
                  :aria-label="answerLabel(entry, offer)"
                  :aria-disabled="reconnecting ? 'true' : undefined"
                  :aria-describedby="reconnecting ? ids.hint : undefined"
                  @click="ask(offer, entry)"
                >
                  {{ answerWords(entry) }}
                </button>
              </div>
            </template>
            <div aria-live="polite" data-part="offer-refusal">
              <p v-if="refusals.has(offer.id)" class="field-error" tabindex="-1">
                {{ refusals.get(offer.id)?.text }}
                <span v-if="refusals.get(offer.id)?.codeText" class="data">{{
                  refusals.get(offer.id)?.codeText
                }}</span>
              </p>
            </div>
          </article>
        </li>
      </ol>
    </section>
    <section
      v-if="answered.length > 0"
      class="panel stack"
      data-part="offers-answered"
      :aria-labelledby="`${id}-answered`"
    >
      <h3 :id="`${id}-answered`" class="panel-head">{{ o.answeredHeading }}</h3>
      <ol class="stack">
        <li v-for="offer in answered" :key="offer.id">
          <article
            class="offer-card"
            :data-offer="offer.id"
            :data-status="offer.status"
            :aria-labelledby="ids.title(offer.id)"
          >
            <div class="spread" data-part="offer-head">
              <span
                ><span class="kind-tag">{{ categoryWords(offer.category) }}</span
                ><span class="visually-hidden">{{ o.categoryAfter }}</span></span
              >
              <span :class="statusChip(offer.status)?.className">{{
                statusChip(offer.status)?.text
              }}</span>
            </div>
            <h4 :id="ids.title(offer.id)" class="offer-title" tabindex="-1">{{ offer.title }}</h4>
            <p class="text-sm" data-part="status-line">{{ statusLine(offer) }}</p>
            <div v-if="refusals.has(offer.id)" data-part="offer-refusal">
              <p class="field-error" tabindex="-1">
                {{ refusals.get(offer.id)?.text }}
                <span v-if="refusals.get(offer.id)?.codeText" class="data">{{
                  refusals.get(offer.id)?.codeText
                }}</span>
              </p>
            </div>
            <button
              type="button"
              class="btn btn-quiet btn-sm"
              data-part="details-toggle"
              :aria-expanded="shownTerms.has(offer.id) ? 'true' : 'false'"
              :aria-controls="ids.details(offer.id)"
              :aria-label="
                fill(shownTerms.has(offer.id) ? o.hideTermsLabel : o.showTermsLabel, {
                  title: offer.title,
                })
              "
              @click="toggleTerms(offer.id)"
            >
              {{ shownTerms.has(offer.id) ? o.hideTerms : o.showTerms }}
            </button>
            <div
              :id="ids.details(offer.id)"
              class="stack"
              data-part="answered-details"
              :hidden="!shownTerms.has(offer.id)"
            >
              <p class="offer-text">{{ offer.offer }}</p>
              <div
                v-if="offer.requirements !== undefined"
                class="stack"
                data-part="offer-requirements"
              >
                <p class="text-sm ink-2">{{ o.requirements }}</p>
                <p class="offer-text">{{ offer.requirements }}</p>
              </div>
              <div class="stack" data-part="offer-effects">
                <p class="text-sm ink-2">
                  {{ offer.status === "accepted" ? o.applied : o.notApplied }}
                </p>
                <ul class="effect-list">
                  <li v-for="(effect, n) in offer.effects" :key="n">
                    <span aria-hidden="true">→</span><span>{{ effect.text }}</span>
                  </li>
                </ul>
              </div>
            </div>
          </article>
        </li>
      </ol>
    </section>
  </div>
</template>
