<script setup lang="ts">
// The Suppliers drawer (screens/suppliers): the company's suppliers and
// their repair tickets. Non-modal, inside .layout-game-body, one drawer at
// a time over the stage; the game screen owns it, its openers and where it
// opens (request): its top, a repair ticket (shown, scrolled into view and
// focused), or a new repair ticket on a supplier with a part chosen (the
// form open, nothing sent). A request while open moves it to its target.
// Close or Escape in it emits close, and the screen gives focus back to the
// opener. It reads the view and the listing the game screen holds and
// re-reads nothing of its own; it keeps one New Repair Ticket form open at
// a time.
// @spec-link [[req_supplier_interface]]
// @spec-link [[req_ui_sites_and_hardware]]
import { computed, nextTick, onMounted, ref, useId, useTemplateRef, watch } from "vue";
import type { ActionEntry } from "../actions";
import type { SuppliersRequest } from "../gameScreen";
import { useGameScreen } from "../gameScreen";
import { ticketOf } from "../hardware";
import { useLateLoading } from "../loading";
import { fill, messages } from "../messages";
import { listingEntries } from "../stores/game";
import { ticketsOf } from "../suppliers";
import SupplierCard from "./SupplierCard.vue";
import TermTip from "./TermTip.vue";

// @spec-link [[specification_ui_v04_screen_slots]]
const props = defineProps<{
  /** Where the drawer was asked to open: its top, a repair ticket, or a new repair ticket. */
  request: SuppliersRequest;
}>();
const emit = defineEmits<{ close: [] }>();

const s = messages.suppliers;
const { model } = useGameScreen();
const headingId = useId();
const heading = useTemplateRef<HTMLHeadingElement>("heading");
const drawerEl = useTemplateRef<HTMLElement>("drawerEl");
const body = useTemplateRef<HTMLElement>("body");

const state = computed(() => model.state);
const loading = computed(() => state.value === null);
const late = useLateLoading(loading);
const suppliers = computed(() => state.value?.suppliers ?? []);

/** The listing's open_ticket entries, by the supplier they name, in the listing's order. */
const entries = computed(() => {
  const by = new Map<string, ActionEntry[]>();
  for (const e of listingEntries(model.actions, "part")) {
    if (e.kind !== "open_ticket" || e.supplier === undefined) continue;
    by.set(e.supplier.id, [...(by.get(e.supplier.id) ?? []), e]);
  }
  return by;
});

// --- Terms, marked once: on the first place each appears -----------------------------

const firstHours = computed(
  () => suppliers.value.find((x) => (x.business_hours?.length ?? 0) > 0)?.id ?? null,
);
const firstVendor = computed(() => suppliers.value.find((x) => x.kind === "vendor")?.id ?? null);
const shownTickets = computed(() =>
  suppliers.value.flatMap((x) => {
    const t = ticketsOf(state.value, x.id);
    return [...t.open, ...t.closed];
  }),
);
const firstNoFault = computed(
  () =>
    shownTickets.value.find((t) => t.closed !== null && t.status === "no_fault_found")?.id ?? null,
);
const firstKnown = computed(
  () => shownTickets.value.find((t) => t.known_incident_at !== null)?.id ?? null,
);

// --- The drawer's own state: one form, the unfolded closed lists, its answers -----------

const form = ref<{ supplier: string; part: string } | null>(null);
const unfolded = ref<string[]>([]);
const status = ref("");
/** After a send, the part whose new repair ticket takes focus once the view shows it. */
const awaiting = ref<string | null>(null);

const cardOf = (supplier: string) =>
  drawerEl.value?.querySelector<HTMLElement>(`[data-supplier="${CSS.escape(supplier)}"]`) ?? null;
const titleOf = (ticket: string) =>
  drawerEl.value?.querySelector<HTMLElement>(
    `[data-ticket="${CSS.escape(ticket)}"] .repair-ticket-title`,
  ) ?? null;

function into(el: HTMLElement | null): void {
  el?.scrollIntoView?.({ block: "nearest" });
}

function toggleAll(supplier: string): void {
  unfolded.value = unfolded.value.includes(supplier)
    ? unfolded.value.filter((x) => x !== supplier)
    : [...unfolded.value, supplier];
}

function onForm(supplier: string, part: string | null): void {
  form.value = part === null ? null : { supplier, part };
}

// Accepted: the form closes, the answer is said, and focus rests on the
// card's name until the re-read view shows the new repair ticket.
function onSent(supplier: string, words: string, part: string): void {
  form.value = null;
  status.value = words;
  awaiting.value = part;
  void nextTick(() => {
    cardOf(supplier)?.querySelector<HTMLElement>("h3")?.focus();
    focusNew();
  });
}

function onGone(label: string): void {
  form.value = null;
  status.value = fill(s.gone, { supplier: label });
}

/** Focus moves to the new repair ticket's title once the re-read view shows it. */
function focusNew(): void {
  const part = awaiting.value;
  if (part === null) return;
  const t = (state.value?.tickets ?? []).find((x) => x.part === part && x.closed === null);
  const title = t === undefined ? null : titleOf(t.id);
  if (title === null) return;
  awaiting.value = null;
  title.focus();
}
watch(() => state.value?.tickets, focusNew, { flush: "post" });

// --- Where the drawer opens -------------------------------------------------------------

// @spec-link [[specification_ui_v04_screen_slots]]
function apply(request: SuppliersRequest): void {
  switch (request.at) {
    case "top":
      body.value?.scrollTo?.({ top: 0 });
      heading.value?.focus();
      return;
    case "ticket": {
      // A closed repair ticket behind Show all unfolds its card's list.
      const t = ticketOf(state.value, request.ticket);
      if (t !== undefined && t.closed !== null) {
        const closed = ticketsOf(state.value, t.supplier).closed;
        if (closed.findIndex((x) => x.id === t.id) >= 3 && !unfolded.value.includes(t.supplier)) {
          unfolded.value = [...unfolded.value, t.supplier];
        }
      }
      void nextTick(() => {
        const title = titleOf(request.ticket);
        if (title === null) {
          heading.value?.focus();
          return;
        }
        if (t !== undefined) into(cardOf(t.supplier));
        into(title);
        title.focus();
      });
      return;
    }
    case "new":
      form.value = { supplier: request.supplier, part: request.part };
      void nextTick(() => {
        into(cardOf(request.supplier));
        // The card focuses its Part select; with no form shown, the heading.
        if (!drawerEl.value?.contains(document.activeElement)) heading.value?.focus();
      });
      return;
  }
}

onMounted(() => apply(props.request));
watch(() => props.request, apply, { flush: "post" });

// @spec-link [[specification_ui_v04_screen_slots]]
function onEscape(event: KeyboardEvent): void {
  if (event.defaultPrevented) return;
  emit("close");
}
</script>

<template>
  <div
    id="drawer-suppliers"
    ref="drawerEl"
    class="drawer"
    role="dialog"
    aria-modal="false"
    :aria-labelledby="headingId"
    :data-at="request.at"
    @keydown.esc="onEscape"
  >
    <div class="drawer-head">
      <h2 :id="headingId" ref="heading" class="section-title" tabindex="-1">
        <TermTip term="supplier">{{ s.title }}</TermTip>
      </h2>
      <button
        type="button"
        class="btn btn-quiet btn-sm"
        :aria-label="s.closeLabel"
        @click="emit('close')"
      >
        {{ s.close }}
      </button>
    </div>
    <div v-if="loading" class="stack-lg drawer-body" data-part="suppliers-loading">
      <div v-for="n in 2" :key="n" class="stack">
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <div class="skeleton"></div>
        <div class="skeleton"></div>
      </div>
      <p v-if="late" class="loading-line">{{ s.loading }}</p>
    </div>
    <div v-else ref="body" class="stack-lg drawer-body">
      <p class="ink-2">
        {{ s.leadBefore }}<TermTip term="repair ticket">{{ s.leadTerm }}</TermTip
        >{{ s.leadAfter }}
      </p>
      <div role="status" class="visually-hidden" data-part="suppliers-status">{{ status }}</div>
      <SupplierCard
        v-for="x in suppliers"
        :key="x.id"
        :supplier="x"
        :entries="entries.get(x.id) ?? []"
        :form="form?.supplier === x.id ? form.part : null"
        :show-all="unfolded.includes(x.id)"
        :mark-hours="x.id === firstHours"
        :mark-contract="x.id === firstVendor"
        :mark-no-fault="firstNoFault"
        :mark-known="firstKnown"
        @form="(part: string | null) => onForm(x.id, part)"
        @toggle-all="toggleAll(x.id)"
        @sent="(words: string, part: string) => onSent(x.id, words, part)"
        @gone="onGone(x.label)"
      />
    </div>
  </div>
</template>
