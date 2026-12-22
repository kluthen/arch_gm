<script setup lang="ts">
// A supplier's card in the Suppliers drawer (screens/suppliers, Supplier
// Card and New Repair Ticket): its kind, its label, what it repairs, its
// clock in the server's words and its business hours when the view gives
// them; its open and closed repair tickets; and, while the listing offers
// open_ticket on a part it covers, the New Repair Ticket form, inline. The
// form's parts, expected-by instant and cost are the listing's entries'; it
// computes none. Each opening reads the listing again and shows no
// expected-by instant, nor lets Send go, until that read has answered. It
// sends open_ticket once; a refusal shows its words and is never resent.
// The drawer keeps one form open at a time.
// @spec-link [[req_supplier_interface]]
// @spec-link [[rule_supplier_kinds]]
import { computed, nextTick, ref, useId, useTemplateRef, watch } from "vue";
import { sendAction, type ActionEntry } from "../actions";
import { amount, minuteInstant, wait } from "../format";
import { controlsPresent, useGameScreen } from "../gameScreen";
import { boxLabel } from "../boxes";
import { hardwarePart, siteLabel, type Supplier } from "../hardware";
import { useLateLoading } from "../loading";
import { fill, messages } from "../messages";
import type { FieldWords } from "../refusals";
import { showWrongAddress } from "../router";
import {
  businessHoursWords,
  coversWords,
  kindTag,
  partOption,
  partWords,
  ticketsOf,
} from "../suppliers";
import RepairTicket from "./RepairTicket.vue";
import TermTip from "./TermTip.vue";

const props = defineProps<{
  supplier: Supplier;
  /** The listing's open_ticket entries naming this supplier, in the listing's order. */
  entries: ActionEntry[];
  /** The part chosen in the open form; null while the card's form is closed. */
  form: string | null;
  /** The closed list shows every repair ticket. */
  showAll: boolean;
  /** Terms marked on this card: the first card's business hours, the first vendor's support contract. */
  markHours: boolean;
  markContract: boolean;
  /** The repair tickets whose thread marks "no fault found", "Known incident". */
  markNoFault: string | null;
  markKnown: string | null;
}>();

const emit = defineEmits<{
  /** Open the form on a part, or close it (null). */
  form: [part: string | null];
  toggleAll: [];
  /** Accepted: the status words, and the part the new repair ticket is on. */
  sent: [words: string, part: string];
  /** The listing offers no part of this supplier any more: the form closes. */
  gone: [];
}>();

const s = messages.suppliers;
const { model, store, mode } = useGameScreen();
const id = useId();
const ids = {
  heading: `${id}-heading`,
  form: `${id}-form`,
  part: `${id}-part`,
  about: `${id}-about`,
  aboutHint: `${id}-about-hint`,
  closed: `${id}-closed`,
  refusal: `${id}-refusal`,
  reconnect: `${id}-reconnect`,
  reading: `${id}-reading`,
};

const state = computed(() => model.state);
const clock = computed(() => state.value?.time ?? "");
const currency = computed(() => state.value?.scenario.currency ?? "USD");
const label = computed(() => props.supplier.label);

const covers = computed(() => coversWords(state.value, props.supplier));
const hours = computed(() => businessHoursWords(state.value, props.supplier.business_hours));
const tickets = computed(() => ticketsOf(state.value, props.supplier.id));
const closedShown = computed(() =>
  props.showAll ? tickets.value.closed : tickets.value.closed.slice(0, 3),
);
const controls = computed(() => controlsPresent(mode.value));
const reconnecting = computed(() => mode.value === "reconnecting");
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const offered = computed(() => controls.value && props.entries.length > 0);
const open = computed(() => offered.value && props.form !== null);

const empty = computed(
  () => tickets.value.open.length === 0 && tickets.value.closed.length === 0 && !open.value,
);

// --- The form ---------------------------------------------------------------------------

const chosen = ref<string>(props.form ?? "");
const about = ref<string>("");
const sending = ref(false);
// @spec-link [[rule_ui_shows_refusals_in_words]]
const refusal = ref<FieldWords | null>(null);
/** The opening's read of the listing: under way, failed, or answered. */
const read = ref<"reading" | "failed" | "read">("read");
const reading = computed(() => read.value === "reading");
const lateReading = useLateLoading(reading);
let opening = 0;

const entry = computed(() => props.entries.find((e) => e.target === chosen.value));
const abouts = computed(() => entry.value?.params.about?.values ?? []);
const aboutOffered = computed(() => entry.value?.params.about !== undefined);
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const options = computed(() =>
  props.entries.map((e) => ({ id: e.target, text: partOption(state.value, e.target) })),
);

// While the opening's read is under way, or after it failed, the held
// entry's instant is never shown: only the row, when the entry has one.
// @spec-link [[rule_ui_holds_no_rule]]
const expected = computed(() => {
  const at = entry.value?.expected_by;
  if (at === undefined) return null;
  if (read.value !== "read") return { at: null, words: "", left: null };
  const w = clock.value === "" ? { at: minuteInstant(at), left: null } : wait(at, clock.value);
  return { at, words: w.at, left: w.left };
});
// @spec-link [[rule_ui_holds_no_rule]]
const cost = computed(() => {
  const c = entry.value?.cost;
  if (c === undefined) return null;
  const money = amount(c, currency.value);
  const note = entry.value?.cost_note;
  return note === undefined || note === "" ? money : fill(s.costNote, { amount: money, note });
});
const summary = computed(() => {
  const part = chosen.value;
  const found = hardwarePart(state.value, part);
  const name = partWords(state.value, part);
  let what = name;
  if (found !== undefined) {
    const box = found.part.box;
    what =
      box === null
        ? fill(s.summaryAt, {
            part: name,
            site: siteLabel(state.value, found.site),
          })
        : fill(s.summaryIn, {
            part: name,
            box: boxLabel(state.value, box),
          });
  }
  const at = expected.value?.at ?? null;
  return fill(s.summary, {
    supplier: label.value,
    part: what,
    expected: at === null ? "" : fill(s.summaryExpected, { at: minuteInstant(at) }),
  });
});

const card = useTemplateRef<HTMLElement>("card");
const heading = useTemplateRef<HTMLElement>("heading");
const newButton = useTemplateRef<HTMLButtonElement>("newButton");
const partSelect = useTemplateRef<HTMLSelectElement>("partSelect");

// The form opens on the drawer's part (a part row's, or the first offered):
// its choices start afresh and focus moves to the Part select.
watch(
  () => props.form,
  (part) => {
    if (part === null) return;
    chosen.value = part;
    about.value = "";
    refusal.value = null;
    readListing();
    void nextTick(() => partSelect.value?.focus());
  },
  { immediate: true },
);

// Each opening reads the listing: its expected-by instant counts from the
// time of asking. An opening's answer that comes after a later opening, or
// after the form closed, is not this form's.
// @spec-link [[specification_ui_v04_store_slices]]
function readListing(): void {
  const mine = ++opening;
  read.value = "reading";
  void store.readListing().then((loaded) => {
    if (mine !== opening || props.form === null) return;
    read.value = loaded ? "read" : "failed";
  });
}
watch(
  () => props.form,
  (part) => {
    if (part !== null) return;
    opening++;
    read.value = "read";
  },
);
// After a failed read, any later read of the listing shows its figures.
watch(
  () => model.actions,
  () => {
    if (read.value === "failed") read.value = "read";
  },
);

// A re-read listing that drops the chosen part chooses the first remaining
// one; with none left the form closes.
watch(
  () => props.entries,
  (now) => {
    if (props.form === null || now.some((e) => e.target === chosen.value)) return;
    const first = now[0];
    if (first === undefined) {
      const inside = card.value?.contains(document.activeElement) === true;
      emit("gone");
      if (inside) void nextTick(() => heading.value?.focus());
      return;
    }
    chosen.value = first.target;
    about.value = "";
  },
);

// Game left: an open form closes.
watch(controls, (now) => {
  if (!now && props.form !== null) emit("form", null);
});

function toggleForm(): void {
  if (reconnecting.value) return;
  emit("form", props.form === null ? (props.entries[0]?.target ?? null) : null);
}

function pick(event: Event, which: "part" | "about"): void {
  const select = event.target as HTMLSelectElement;
  if (sending.value) {
    select.value = which === "part" ? chosen.value : about.value;
    return;
  }
  if (which === "part") {
    chosen.value = select.value;
    about.value = "";
  } else {
    about.value = select.value;
  }
}

function cancel(): void {
  if (sending.value) return;
  emit("form", null);
  void nextTick(() => (newButton.value ?? heading.value)?.focus());
}

function onEscape(event: KeyboardEvent): void {
  if (event.defaultPrevented) return;
  event.preventDefault();
  cancel();
}

// @spec-link [[rule_open_ticket_action]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
async function send(): Promise<void> {
  const e = entry.value;
  if (sending.value || reading.value || reconnecting.value || !controls.value || e === undefined) {
    return;
  }
  const part = e.target;
  const name = partWords(state.value, part);
  const params: Record<string, string> = about.value === "" ? {} : { about: about.value };
  refusal.value = null;
  sending.value = true;
  const sent = await sendAction(model.id, e, name, params);
  sending.value = false;
  store.reread("actions");
  if (sent.accepted) {
    store.reread("state");
    emit("sent", fill(s.sent, { supplier: label.value, part: name }), part);
    return;
  }
  if (sent.words === "wrong-address") {
    showWrongAddress();
    return;
  }
  refusal.value = sent.words;
}

const aboutWords = (value: string) => s.aboutValues[value] ?? value.replaceAll("_", " ");
</script>

<template>
  <section
    ref="card"
    class="supplier-card"
    :aria-labelledby="ids.heading"
    :data-supplier="supplier.id"
  >
    <header class="stack">
      <span class="kind-tag" data-part="supplier-kind">{{ kindTag(supplier.kind) }}</span>
      <h3 :id="ids.heading" ref="heading" class="section-title" tabindex="-1">
        {{ supplier.label }}
      </h3>
      <p class="ink-2" data-part="covers">
        {{ covers.text
        }}<template v-if="covers.term !== null"
          ><TermTip v-if="markContract" term="support contract">{{ covers.term }}</TermTip
          ><template v-else>{{ covers.term }}</template></template
        >
      </p>
      <dl v-if="supplier.clock !== '' || hours !== null" class="facts">
        <template v-if="supplier.clock !== ''">
          <dt>{{ s.response }}</dt>
          <dd data-part="clock">{{ supplier.clock }}</dd>
        </template>
        <template v-if="hours !== null">
          <dt>
            <TermTip v-if="markHours" term="business hours">{{
              s.businessHoursTerm
            }}</TermTip><template v-else>{{ s.businessHoursTerm }}</template>
          </dt>
          <dd data-part="business-hours">{{ hours }}</dd>
        </template>
      </dl>
    </header>

    <button
      v-if="offered"
      ref="newButton"
      type="button"
      class="btn btn-sm"
      :aria-label="fill(s.newTicketLabel, { supplier: supplier.label })"
      :aria-expanded="open ? 'true' : 'false'"
      :aria-controls="open ? ids.form : undefined"
      :aria-disabled="reconnecting ? 'true' : undefined"
      :aria-describedby="reconnecting ? ids.reconnect : undefined"
      data-part="new-ticket"
      @click="toggleForm"
    >
      {{ s.newTicket }}
    </button>
    <span v-if="offered && reconnecting" :id="ids.reconnect" class="visually-hidden">{{
      messages.reconnecting
    }}</span>

    <form
      v-if="open"
      :id="ids.form"
      class="ticket-form"
      :aria-label="fill(s.formLabel, { supplier: supplier.label })"
      :aria-busy="sending ? 'true' : undefined"
      novalidate
      data-part="ticket-form"
      @submit.prevent="send"
      @keydown.esc="onEscape"
    >
      <div class="field">
        <label :for="ids.part" class="field-label">{{ s.part }}</label>
        <select
          :id="ids.part"
          ref="partSelect"
          class="select"
          :value="chosen"
          :aria-disabled="sending ? 'true' : undefined"
          data-part="ticket-part"
          @change="pick($event, 'part')"
        >
          <option v-for="o in options" :key="o.id" :value="o.id">{{ o.text }}</option>
        </select>
      </div>
      <div v-if="aboutOffered" class="field">
        <label :for="ids.about" class="field-label">{{ s.about }}</label>
        <span :id="ids.aboutHint" class="field-hint">{{ s.aboutHint }}</span>
        <select
          :id="ids.about"
          class="select"
          :value="about"
          :aria-describedby="ids.aboutHint"
          :aria-disabled="sending ? 'true' : undefined"
          data-part="ticket-about"
          @change="pick($event, 'about')"
        >
          <option value="">{{ s.aboutNone }}</option>
          <option v-for="v in abouts" :key="v.id" :value="v.id">{{ aboutWords(v.id) }}</option>
        </select>
      </div>
      <dl v-if="expected !== null || cost !== null" class="facts data" data-part="ticket-figures">
        <template v-if="expected !== null">
          <dt>{{ s.expectedBy }}</dt>
          <dd v-if="read === 'reading'" aria-busy="true" data-part="ticket-expected">
            <span v-if="lateReading" class="ink-3">{{ s.loading }}</span>
          </dd>
          <dd v-else-if="read === 'failed'" data-part="ticket-expected">
            <span class="ink-2">{{ s.expectedFailed }}</span>
          </dd>
          <dd v-else-if="expected.at !== null" data-part="ticket-expected">
            <time :datetime="expected.at">{{ expected.words }}</time><span
              v-if="expected.left !== null"
              class="wait-left"
              >{{ expected.left }}</span
            >
          </dd>
        </template>
        <template v-if="cost !== null">
          <dt>{{ s.cost }}</dt>
          <dd data-part="ticket-cost">{{ cost }}</dd>
        </template>
      </dl>
      <p class="repair-summary" data-part="ticket-summary">{{ summary }}</p>
      <div class="cluster">
        <button
          type="submit"
          class="btn btn-primary"
          :aria-label="fill(s.sendLabel, { supplier: supplier.label })"
          :aria-disabled="sending || reading || reconnecting ? 'true' : undefined"
          :aria-describedby="
            [
              reconnecting ? `${ids.reconnect}-send` : '',
              reading ? ids.reading : '',
              refusal !== null ? ids.refusal : '',
            ]
              .filter((x) => x !== '')
              .join(' ') || undefined
          "
          data-part="ticket-send"
        >
          <span v-if="sending" class="spinner" aria-hidden="true"></span>{{ s.send }}
        </button>
        <button
          type="button"
          class="btn"
          :aria-disabled="sending ? 'true' : undefined"
          data-part="ticket-cancel"
          @click="cancel"
        >
          {{ s.cancel }}
        </button>
        <span v-if="reconnecting" :id="`${ids.reconnect}-send`" class="visually-hidden">{{
          messages.reconnecting
        }}</span>
        <span v-if="reading" :id="ids.reading" class="visually-hidden">{{ s.loading }}</span>
      </div>
      <div aria-live="polite">
        <p v-if="refusal !== null" :id="ids.refusal" class="field-error" data-part="ticket-refusal">
          {{ refusal.text }}
          <span v-if="refusal.codeText" class="data">{{ refusal.codeText }}</span>
        </p>
      </div>
    </form>

    <template v-if="tickets.open.length > 0">
      <h4 class="caps ink-3">{{ s.openHeading }}</h4>
      <ul class="stack" data-part="open-tickets">
        <RepairTicket
          v-for="t in tickets.open"
          :key="t.id"
          :ticket="t"
          :mark-no-fault="t.id === markNoFault"
          :mark-known="t.id === markKnown"
        />
      </ul>
    </template>
    <template v-if="tickets.closed.length > 0">
      <h4 class="caps ink-3">{{ s.closedHeading }}</h4>
      <ul :id="ids.closed" class="stack" data-part="closed-tickets">
        <RepairTicket
          v-for="t in closedShown"
          :key="t.id"
          :ticket="t"
          :mark-no-fault="t.id === markNoFault"
          :mark-known="t.id === markKnown"
        />
      </ul>
      <button
        v-if="tickets.closed.length > 3"
        type="button"
        class="btn btn-quiet btn-sm"
        :aria-expanded="showAll ? 'true' : 'false'"
        :aria-controls="ids.closed"
        data-part="show-all"
        @click="emit('toggleAll')"
      >
        {{ showAll ? s.showFewer : fill(s.showAll, { n: tickets.closed.length }) }}
      </button>
    </template>
    <p v-if="empty" class="empty-state" data-part="no-ticket">
      {{ fill(s.none, { supplier: supplier.label }) }}
    </p>
  </section>
</template>
