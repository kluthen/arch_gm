<script setup lang="ts">
// Words with a part in .data (an objective kind or a reason code this
// version does not know), as objectives.ts gives them.
import type { Words } from "../objectives";

defineProps<{ words: Words }>();
</script>

<template>
  {{ words.text }}<span v-if="words.data !== undefined" class="data">{{ words.data }}</span
  >{{ words.tail ?? "" }}
</template>
