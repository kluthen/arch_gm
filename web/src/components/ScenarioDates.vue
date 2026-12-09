<script setup lang="ts">
// A scenario's dates (screens/home, Scenarios: Dates; screens/briefing,
// Page: Dates): "Mon 2027-01-04 → Mon 2027-02-15" in .data, the arrow
// hidden and " to " read in its place.
import { gameDate } from "../format";
import { messages } from "../messages";

defineProps<{ start: string; end: string }>();
</script>

<template>
  <p class="ink-2">
    <span class="data"
      >{{ gameDate(start) }} <span aria-hidden="true">{{ messages.dates.arrow }}</span><span
        class="visually-hidden"
        >{{ messages.dates.to }}</span
      >
      {{ gameDate(end) }}</span
    >
  </p>
</template>
