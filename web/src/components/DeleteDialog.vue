<script setup lang="ts">
// The delete dialog (screens/home, Delete Dialog): modal, one at a time.
// It shows what home's delete has come to; home sends the requests. Focus
// goes to Cancel on opening; Escape is Cancel; Tab cycles between Cancel
// and Delete; the page behind is inert.
// @spec-link [[user_story_learner_resumes_a_game]]
import { onMounted, useTemplateRef } from "vue";
import { fill, messages } from "../messages";

defineProps<{
  game: string;
  /** Whether the delete is being sent. */
  busy: boolean;
  /** Whether Delete is unavailable (the game is now being played). */
  blocked: boolean;
  /** A refusal's words, and an unknown refusal's code. */
  error: { readonly text: string; readonly codeText?: string } | null;
}>();
const emit = defineEmits<{ cancel: []; confirm: [] }>();

const d = messages.deleteDialog;
const dialog = useTemplateRef<HTMLDialogElement>("dialog");
const cancelButton = useTemplateRef<HTMLButtonElement>("cancelButton");
const deleteButton = useTemplateRef<HTMLButtonElement>("deleteButton");

onMounted(() => {
  dialog.value?.showModal();
  cancelButton.value?.focus();
});

function onCancel(event: Event): void {
  // Escape: the dialog is closed by its owner, as Cancel closes it.
  event.preventDefault();
  emit("cancel");
}

// Tab cycles between the dialog's two buttons.
function onTab(event: KeyboardEvent): void {
  const first = cancelButton.value;
  const last = deleteButton.value;
  if (first === null || last === null) return;
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}

function onDelete(busy: boolean, blocked: boolean): void {
  if (!busy && !blocked) emit("confirm");
}
</script>

<template>
  <dialog
    ref="dialog"
    class="dialog"
    :aria-labelledby="`delete-dialog-title`"
    @cancel="onCancel"
    @keydown.tab="onTab"
  >
    <div id="delete-dialog-title" class="dialog-head">{{ fill(d.title, { game }) }}</div>
    <div class="dialog-body" aria-live="polite">
      <p>{{ d.body }}</p>
      <p v-if="error" class="field-error">
        {{ error.text }}
        <span v-if="error.codeText" class="data">{{ error.codeText }}</span>
      </p>
    </div>
    <div class="dialog-foot">
      <button ref="cancelButton" type="button" class="btn" @click="emit('cancel')">
        {{ d.cancel }}
      </button>
      <button
        ref="deleteButton"
        type="button"
        class="btn btn-danger"
        :aria-busy="busy ? 'true' : undefined"
        :aria-disabled="blocked ? 'true' : undefined"
        @click="onDelete(busy, blocked)"
      >
        {{ d.delete }}
      </button>
    </div>
  </dialog>
</template>
