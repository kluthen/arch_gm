<script setup lang="ts">
// The map region (screens/game, Map): a stub until the work that builds
// the map replaces it in place (ui_game_screen_regions). It reads the game
// from the screen (useGameScreen) and asks the screen to show a tab.
// @spec-link [[ui_game_screen_regions]]
import { messages } from "../../messages";
</script>

<template>
  <section data-region="map" aria-labelledby="map-heading">
    <h2 id="map-heading" class="visually-hidden">{{ messages.game.mapHeading }}</h2>
  </section>
</template>
