<script setup lang="ts">
// The Offers tab (screens/offers), as the stub the tab list's change
// brings (ui_game_screen_regions): the panel's heading and its empty
// state. The offers themselves, their terms and their answers replace it
// in place (chunk 17).
// @spec-link [[ui_game_screen_regions]]
import { useId } from "vue";
import type { TabRequest } from "../../gameScreen";
import { messages } from "../../messages";
import TermTip from "../TermTip.vue";

defineProps<{ request: TabRequest & { tab: "offers" } }>();

defineOptions({ name: "OffersTab" });

const o = messages.offers;
const id = useId();
</script>

<template>
  <section class="panel stack" data-part="offers-open" :aria-labelledby="`${id}-open`">
    <h3 :id="`${id}-open`" class="panel-head">
      {{ o.openBefore }}<TermTip term="offer">{{ o.openTerm }}</TermTip>
    </h3>
    <p class="empty-state" data-part="offers-open-empty">{{ o.empty }}</p>
  </section>
</template>
