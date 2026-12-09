<script setup lang="ts">
// Wrong address (flows/connection, Refusals in Words: forbidden_origin):
// the whole app gives way to this sentence, with no retry, since every
// request from this address would be refused.
// @spec-link [[ui_app_routes]]
import { onMounted } from "vue";
import { messages } from "../messages";

onMounted(() => {
  document.title = messages.wrongAddress.title;
});
</script>

<template>
  <main class="layout-page">
    <h1 class="page-title">{{ messages.wrongAddress.heading }}</h1>
    <p class="ink-2">{{ messages.wrongAddress.text }}</p>
  </main>
</template>
