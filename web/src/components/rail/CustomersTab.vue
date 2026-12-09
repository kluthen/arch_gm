<script setup lang="ts">
// The Customers tab's panel (screens/game, Rail: Tab bar): a stub until the
// work that builds it replaces it in place (ui_game_screen_regions). The
// screen passes it only what opened it.
// @spec-link [[ui_game_screen_regions]]
import type { TabRequest } from "../../gameScreen";

defineProps<{ request: TabRequest & { tab: "customers" } }>();
</script>

<template>
  <div></div>
</template>
