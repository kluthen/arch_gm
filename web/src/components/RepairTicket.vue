<script setup lang="ts">
// A repair ticket in the Suppliers drawer (screens/suppliers, Repair
// Ticket): its head (the part, where it stands, the status chip), its wait
// while open, and its thread of dated events. Every instant and the status
// are the server's; the time left is display only, from the clock. The
// title is the target of the openers that point at the repair ticket.
// @spec-link [[req_supplier_interface]]
import { computed } from "vue";
import { wait } from "../format";
import { useGameScreen } from "../gameScreen";
import type { RepairTicket } from "../hardware";
import { fill, messages } from "../messages";
import { partWhere, partWords, threadOf, ticketChip } from "../suppliers";
import TermTip from "./TermTip.vue";

const props = defineProps<{
  ticket: RepairTicket;
  /** Mark "no fault found" in its Closed line: the drawer's first. */
  markNoFault?: boolean;
  /** Mark "Known incident" in its line: the drawer's first. */
  markKnown?: boolean;
}>();

const s = messages.suppliers;
const { model, stale } = useGameScreen();
const state = computed(() => model.state);
const clock = computed(() => state.value?.time ?? "");

const name = computed(() => partWords(state.value, props.ticket.part));
const where = computed(() => partWhere(state.value, props.ticket.part));
// @spec-link [[rule_repair_ticket_statuses]]
const chip = computed(() => ticketChip(props.ticket));
// @spec-link [[rule_ui_holds_no_rule]]
const due = computed(() => {
  if (props.ticket.closed !== null) return null;
  const w =
    clock.value === ""
      ? { at: props.ticket.expected_by, left: null }
      : wait(props.ticket.expected_by, clock.value);
  return { at: fill(s.due, { at: w.at }), left: w.left };
});
const thread = computed(() => threadOf(state.value, props.ticket, clock.value));

function marked(term: string): boolean {
  return term === s.closedNoFaultTerm ? props.markNoFault === true : props.markKnown === true;
}
</script>

<template>
  <li class="repair-ticket" :data-ticket="ticket.id">
    <div class="repair-ticket-head">
      <span class="kind-tag">{{ s.ticketTag }}</span>
      <span class="repair-ticket-title" tabindex="-1" data-part="ticket-title"
        >{{ name
        }}<span v-if="where !== null" class="ink-2">{{
          fill(s.ticketWhere, { where })
        }}</span></span
      >
      <span
        class="chip ticket-status"
        :class="chip.cls"
        :data-stale="stale ? 'true' : undefined"
        data-part="ticket-status"
        ><span v-if="stale" class="visually-hidden">{{ s.staleLead }}</span
        ><span v-if="chip.glyph !== ''" aria-hidden="true">{{ `${chip.glyph} ` }}</span
        >{{ chip.text }}</span
      >
    </div>
    <p v-if="due !== null" class="repair-ticket-due" data-part="ticket-due">
      {{ due.at }}<span v-if="due.left !== null" class="wait-left">{{ due.left }}</span>
    </p>
    <ol class="ticket-thread" data-part="ticket-thread">
      <li
        v-for="e in thread"
        :key="e.event"
        :data-event="e.event"
        :data-future="e.future ? 'true' : undefined"
      >
        <time class="data" :datetime="e.at">{{ e.time }}</time>{{ e.before
        }}<template v-if="e.term !== null"
          ><TermTip v-if="marked(e.term)" :term="e.term.toLowerCase()">{{ e.term }}</TermTip
          ><template v-else>{{ e.term }}</template></template
        >{{ e.after }}
      </li>
    </ol>
  </li>
</template>
