<script setup lang="ts">
// Page not found (flows/home-to-game, Opening the UI: Page not found): any
// path no route matches. It reads nothing from the server.
import { onMounted, useTemplateRef } from "vue";
import { messages } from "../messages";
import { followLink, shell } from "../router";

const heading = useTemplateRef<HTMLHeadingElement>("heading");

onMounted(() => {
  document.title = messages.notFound.title;
  // After Back or Forward the heading takes focus; on a first load, the
  // browser's default.
  if (shell.moved) {
    heading.value?.focus();
  }
});
</script>

<!-- @spec-link [[ui_app_routes]] -->
<template>
  <main class="layout-page">
    <h1 ref="heading" class="page-title" tabindex="-1">{{ messages.notFound.heading }}</h1>
    <p class="ink-2">{{ messages.notFound.text }}</p>
    <p>
      <a class="btn btn-primary" href="/" @click="followLink($event, '/')">{{
        messages.notFound.backToGames
      }}</a>
    </p>
  </main>
</template>
