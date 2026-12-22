<script setup lang="ts">
// The app's frame: the view of the route shown (router.ts), or the Wrong
// address page once a forbidden_origin refusal has replaced the app.
import { computed, onMounted, onUnmounted, type Component } from "vue";
import GlossaryDefinitions from "./components/GlossaryDefinitions.vue";
import { pathOf, shell, startRouter, views } from "./router";
import WrongAddressView from "./views/WrongAddressView.vue";

// @spec-link [[ui_app_routes]]
const view = computed<Component | null>(() => {
  if (shell.wrongAddress) {
    return WrongAddressView;
  }
  return views[shell.route.name]?.() ?? null;
});

// The route's parameters (a game's or a scenario's id), as the view's props.
const params = computed(() =>
  Object.fromEntries(Object.entries(shell.route).filter(([key]) => key !== "name")),
);

let stop: (() => void) | undefined;
onMounted(() => {
  stop = startRouter();
});
onUnmounted(() => stop?.());
</script>

<!-- @spec-link [[ui_app_routes]] -->
<template>
  <component :is="view" v-if="view" :key="pathOf(shell.route)" v-bind="params" />
  <main v-else></main>
  <GlossaryDefinitions />
</template>
