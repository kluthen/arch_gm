<script setup lang="ts">
// The Suppliers drawer (screens/suppliers): the company's suppliers and
// their repair tickets. Non-modal, inside .layout-game-body, one drawer at
// a time over the stage; the game screen owns it, its openers and where it
// opens (request). Close or Escape in it emits close, and the screen gives
// focus back to the opener. Chunk 21 fills in its cards and tickets in
// place; until then it holds its frame.
// @spec-link [[specification_ui_v04_screen_slots]]
import { onMounted, useId, useTemplateRef } from "vue";
import type { SuppliersRequest } from "../gameScreen";
import { messages } from "../messages";
import TermTip from "./TermTip.vue";

defineProps<{
  /** Where the drawer was asked to open: its top, a repair ticket, or a new repair ticket. */
  request: SuppliersRequest;
}>();
const emit = defineEmits<{ close: [] }>();

const s = messages.suppliers;
const headingId = useId();
const heading = useTemplateRef<HTMLHeadingElement>("heading");

onMounted(() => heading.value?.focus());
</script>

<template>
  <div
    id="drawer-suppliers"
    class="drawer"
    role="dialog"
    aria-modal="false"
    :aria-labelledby="headingId"
    :data-at="request.at"
    @keydown.esc="emit('close')"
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
    <div class="stack-lg drawer-body"></div>
  </div>
</template>
