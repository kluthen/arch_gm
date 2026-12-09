<script setup lang="ts">
// Wrong address (flows/connection, Refusals in Words: forbidden_origin):
// the whole app gives way to this sentence, with no retry, since every
// request from this address would be refused.
import { messages } from "../messages";
</script>

<template>
  <main class="layout-page">
    <h1 class="page-title">{{ messages.wrongAddress.heading }}</h1>
    <p class="ink-2">{{ messages.wrongAddress.text }}</p>
  </main>
</template>
