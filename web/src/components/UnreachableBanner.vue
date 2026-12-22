<script setup lang="ts">
// The Server unreachable banner on a page outside the game (flows/connection,
// Server Unreachable; screens/game, Banners: Unreachable banner), in the
// page's banner slot: a full-width region before the page's main, present
// only with the banner.
import { computed } from "vue";
import { fill, messages } from "../messages";
import type { WatchState } from "../unreachable";
import AppBanner from "./Banner.vue";

const props = defineProps<{ watch: Readonly<WatchState> }>();
const emit = defineEmits<{ retry: [] }>();

const u = messages.unreachable;
const text = computed(() => fill(u.text, { address: window.location.host }));
// @spec-link [[rule_ui_shows_connection_loss]]
const next = computed(() =>
  props.watch.trying ? u.trying : fill(u.next, { seconds: props.watch.secondsLeft }),
);
</script>

<!-- @spec-link [[rule_ui_shows_connection_loss]] -->
<template>
  <div v-if="watch.down" role="region" :aria-label="u.region">
    <AppBanner tone="crit" glyph="◆" :lead="u.lead">
      {{ text }} {{ next }}
      <template #actions>
        <button
          type="button"
          class="btn btn-sm"
          :aria-busy="watch.trying ? 'true' : undefined"
          @click="emit('retry')"
        >
          {{ u.retry }}
        </button>
      </template>
    </AppBanner>
  </div>
</template>
