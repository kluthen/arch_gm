<script setup lang="ts">
// The hidden definitions (screens/glossary, Layout Tree: glossary-defs),
// once per page: each term trigger's description, so a screen reader reads
// the definition on focus without the visual tip.
import { definitionId, glossary } from "../glossary";
</script>

<!-- @spec-link [[rule_on_screen_definitions_from_lexicon]] -->
<!-- @spec-link [[rule_ui_accessibility]] -->
<template>
  <div class="visually-hidden">
    <span v-for="entry in glossary" :id="definitionId(entry.key)" :key="entry.key">{{
      entry.definition
    }}</span>
  </div>
</template>
