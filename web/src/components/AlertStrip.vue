<script setup lang="ts">
// The alert strip (screens/game, Alert Strip): a stub until the work that
// builds it replaces it in place (ui_game_screen_regions). The strip is
// absent while it has no row; this stub has none.
// @spec-link [[ui_game_screen_regions]]
const rows: readonly string[] = [];
</script>

<template>
  <section
    v-if="rows.length > 0"
    class="layout-game-alerts alert-strip"
    data-region="alert-strip"
  ></section>
</template>
