<script setup lang="ts">
// The Box tab's Actions part (flows/act-on-a-box): exactly the listing's
// actions for the box, the inert "more actions locked" entry when the
// listing says more exist, and a refusal's words under the control that
// sent it, or under the head once the listing drops that control. The
// actions are the listing's, never decided here.
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[specification_ui_v04_screen_slots]]
import { computed } from "vue";
import { messages } from "../../../messages";
import { useGameScreen } from "../../../gameScreen";
import TermTip from "../../TermTip.vue";
import BoxResize from "./BoxResize.vue";
import { elRef, useBoxContext } from "./context";

const b = messages.box;
const { model, store } = useGameScreen();
const {
  box,
  action,
  restoreLines,
  actionControls,
  actionsFailed,
  actionsLoading,
  lateActions,
  reconnecting,
  wait,
  ids,
  busy,
  refusalShown,
  orphanRefusal,
  orphanWords,
  refusalFor,
  describedBy,
  setButton,
  send,
} = useBoxContext();

// @spec-link [[rule_ui_offers_exactly_the_listing]]
const moreLocked = computed(() => model.actions?.more_locked === true);
/**
 * The shared hint under the Actions head: the controls wait while
 * reconnecting, and a failed listing's Try again while a connection is on
 * its way (screens/game, A Failed Part's Try Again).
 */
const actionsHint = computed<string | null>(() => {
  if (reconnecting.value) return b.reconnecting;
  return actionsFailed.value ? wait.value : null;
});
const setOrphanWords = elRef(orphanWords);
</script>

<!-- @spec-link [[rule_ui_offers_exactly_the_listing]] -->
<!-- @spec-link [[rule_ui_shows_refusals_in_words]] -->
<template>
  <div class="panel stack-lg" data-part="actions">
    <h3 class="panel-head">
      <TermTip term="action">{{ b.actions }}</TermTip>
    </h3>
    <p v-if="actionsHint !== null" :id="ids.hint" class="field-hint">{{ actionsHint }}</p>
    <p
      v-if="orphanRefusal"
      :id="ids.refusal(orphanRefusal.kind)"
      :ref="setOrphanWords"
      class="field-error"
      tabindex="-1"
      :data-refusal="orphanRefusal.kind"
    >
      {{ orphanRefusal.words.text }}
      <span v-if="orphanRefusal.words.codeText" class="data">{{
        orphanRefusal.words.codeText
      }}</span>
    </p>

    <p v-if="actionsFailed" class="load-error">
      {{ b.actionsNotLoaded }}
      <button
        type="button"
        class="btn btn-sm"
        :aria-disabled="wait !== null ? 'true' : undefined"
        :aria-describedby="wait !== null ? ids.hint : undefined"
        @click="wait === null && store.reread('actions')"
      >
        {{ messages.tryAgain }}
      </button>
    </p>
    <div v-else-if="actionsLoading" class="stack" data-part="actions-loading">
      <div class="skeleton"></div>
      <div class="skeleton"></div>
      <p v-if="lateActions" class="loading-line">{{ messages.loading }}</p>
    </div>
    <template v-else>
      <template v-for="control in actionControls" :key="control.entry.kind">
        <div
          v-if="control.kind === 'send'"
          class="stack"
          data-action
          :data-kind="control.entry.kind"
        >
          <button
            :ref="(el) => setButton(control.entry.kind, el)"
            type="button"
            class="btn"
            :aria-busy="busy === control.entry.kind ? 'true' : undefined"
            :aria-disabled="reconnecting ? 'true' : undefined"
            :aria-describedby="
              describedBy(
                control.entry,
                control.restart ? ids.ownHint(control.entry.kind) : undefined,
              )
            "
            @click="send(control.entry)"
          >
            {{ control.entry.label }}
          </button>
          <p v-if="control.restart" :id="ids.ownHint(control.entry.kind)" class="field-hint">
            {{ b.restartHint }}
          </p>
          <p
            v-if="refusalFor(control.entry)"
            :id="ids.refusal(control.entry.kind)"
            class="field-error"
          >
            {{ refusalFor(control.entry)?.words.text }}
            <span v-if="refusalFor(control.entry)?.words.codeText" class="data">{{
              refusalFor(control.entry)?.words.codeText
            }}</span>
          </p>
        </div>

        <BoxResize v-else-if="control.kind === 'resize'" :control="control" />

        <div v-else class="stack" data-action :data-kind="control.entry.kind">
          <p>{{ control.entry.label }}</p>
          <p class="field-hint">{{ b.cannotSet }}</p>
        </div>
      </template>

      <p v-if="actionControls.length === 0" class="empty-state" data-part="actions-none">
        {{
          restoreLines.length > 0
            ? b.returnWhenRestored
            : action
              ? b.returnWhenUp
              : box?.encrypted === true
                ? b.encryptedNoActions
                : b.noActions
        }}
      </p>
      <p v-if="moreLocked" class="ink-2" data-part="locked">
        <span aria-hidden="true">{{ b.lockedGlyph }}</span><TermTip term="locked action">{{
          b.moreLocked
        }}</TermTip>
      </p>
    </template>
    <span class="visually-hidden" aria-live="polite">{{ refusalShown?.words.text ?? "" }}</span>
  </div>
</template>
