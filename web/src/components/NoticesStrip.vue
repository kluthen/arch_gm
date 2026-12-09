<script setup lang="ts">
// The notices strip (screens/game, Notices Strip): a stub until the work
// that builds it replaces it in place (ui_game_screen_regions).
// @spec-link [[ui_game_screen_regions]]
import { messages } from "../messages";
</script>

<template>
  <section class="notices" data-region="notices-strip" aria-labelledby="notices-heading">
    <div class="notices-head">
      <h2 id="notices-heading" class="caps">{{ messages.game.noticesHeading }}</h2>
      <span class="text-sm ink-2">{{ messages.game.noticesZone }}</span>
    </div>
    <div class="notices-body"></div>
  </section>
</template>
