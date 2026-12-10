<script setup lang="ts">
// The Site tab (screens/site): the rail's first tab while a site is
// selected, labelled "Site", on the site the game screen passes it, and
// nothing else. Chunk 19 fills in its parts in place; until then it holds
// its panel's heading.
// @spec-link [[specification_ui_v04_screen_slots]]
import { computed } from "vue";
import { useGameScreen } from "../../gameScreen";
import { siteOf } from "../../hardware";

const props = defineProps<{
  /** The selected site's id. */
  site: string;
}>();

const { model } = useGameScreen();
const shown = computed(() => siteOf(model.state, props.site) ?? null);
</script>

<template>
  <section class="panel" data-panel="site" :data-site="site">
    <h2 v-if="shown" class="section-title">{{ shown.label }}</h2>
  </section>
</template>
