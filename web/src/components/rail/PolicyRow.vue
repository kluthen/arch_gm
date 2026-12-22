<script setup lang="ts">
// One backup policy of the Box tab's backups part (screens/box-details,
// Policy Rows): its id, the summary sentence composed from its settings in
// the editor's words, its last run as the backup tool reported it, the run
// in progress with the server's share, its next run (a continuous policy's
// restorable window instead), Edit…, and the Copies and runs it made. A
// deleted policy whose copies the state still lists keeps a row of its own,
// its copies alone. Every figure is the server's; no copy's usability is
// shown, only the outcome of its last test.
// @spec-link [[rule_backup_policy]]
import { computed, nextTick, ref, useId, useTemplateRef, watch } from "vue";
import { boxLabel } from "../../boxes";
import { useGameScreen } from "../../gameScreen";
import { destinationWords, lastRun, summary } from "../../durability/words";
import { isBroken, isStopped } from "../../durability/editor";
import { sendBackup } from "../../durability/requests";
import { sourceBox, type Policy } from "../../durability";
import { whatWords } from "../../durability/restores";
import { shortTime } from "../../format";
import { fill, messages } from "../../messages";
import { showWrongAddress } from "../../router";
import type { FieldWords } from "../../refusals";
import ProgressLine from "../Progress.vue";
import TermTip from "../TermTip.vue";
import BackupTables from "./BackupTables.vue";

const props = defineProps<{
  /** The policy; absent for a deleted policy's row. */
  policy?: Policy;
  /** A deleted policy's id, whose copies the state still lists. */
  deletedId?: string;
  /** The listing offers set_policy: Edit… is present. */
  canEdit: boolean;
  /** Reconnecting: the buttons are aria-disabled. */
  reconnecting: boolean;
  /** The reconnect hint's id, describing the disabled buttons. */
  hintId?: string | undefined;
  /** The Copies and runs toggle is open. */
  open: boolean;
  /** The selected box: the tables' long lists close when another is selected. */
  box: string;
  /** The listing offers backup: Back up now is present on a policy that can run. */
  canBackUp?: boolean;
}>();
const emit = defineEmits<{ edit: []; toggle: []; backedUp: [policy: string] }>();

const m = messages.backups;
const { model, store } = useGameScreen();
const ids = { more: useId(), broken: useId() };
const idEl = useTemplateRef<HTMLElement>("idEl");
const backUpEl = useTemplateRef<HTMLElement>("backUpEl");

const state = computed(() => model.state);
const clock = computed(() => state.value?.time ?? "");
const id = computed(() => props.policy?.id ?? props.deletedId ?? "");

const view = computed(() => state.value);
const summaryText = computed(() =>
  state.value === null || props.policy === undefined ? "" : summary(state.value, props.policy),
);
const run = computed(() =>
  state.value === null || props.policy === undefined
    ? null
    : lastRun(state.value, props.policy, clock.value),
);

const running = computed(() => props.policy?.running);
const runningTo = computed(() =>
  running.value === undefined || view.value === null
    ? ""
    : destinationWords(view.value, running.value.target),
);
// @spec-link [[rule_ui_holds_no_rule]]
const runningShare = computed(() => Math.round((running.value?.progress ?? 0) * 100));
const nextRun = computed(() =>
  props.policy?.next_run === undefined || props.policy.settings.kind === "continuous"
    ? null
    : shortTime(props.policy.next_run, clock.value),
);
const continuous = computed(() => props.policy?.settings.kind === "continuous");
const dataLabel = computed(() => {
  const what = props.policy?.settings.what ?? "";
  for (const b of state.value?.boxes ?? []) {
    const d = b.data?.find((x) => x.name === what);
    if (d !== undefined) return d.label;
  }
  return what;
});
// The shipping chip, the stopped line and the broken mark are the state's: the
// policy's `shipping` and `broken`, never inferred from a notice.
// @spec-link [[specification_ui_v05_durability_slices]]
const stopped = computed(() => props.policy !== undefined && isStopped(props.policy));
const stoppedLine = computed(() => {
  const source =
    props.policy === undefined
      ? null
      : sourceBox(view.value ?? { boxes: [] }, props.policy.settings.what);
  return fill(m.shippingStopped, {
    box: source === null ? "" : boxLabel(view.value, source),
  });
});
// @spec-link [[specification_ui_v05_durability_slices]]
const broken = computed(() => props.policy !== undefined && isBroken(props.policy));
const brokenLine = computed(() =>
  fill(m.broken, {
    what: whatWords(view.value ?? { boxes: [] }, props.policy?.settings.what ?? ""),
  }),
);
const editDescribed = computed(() => {
  const named = [broken.value ? ids.broken : "", props.reconnecting ? (props.hintId ?? "") : ""];
  return named.filter((x) => x !== "").join(" ") || undefined;
});

const windowLine = computed(() => {
  const w = props.policy?.window;
  if (!continuous.value) return null;
  return w === undefined
    ? fill(m.windowNone, { data: dataLabel.value })
    : fill(m.window, { from: shortTime(w.from, clock.value), to: shortTime(w.to, clock.value) });
});

function edit(): void {
  if (!props.reconnecting) emit("edit");
}

// Back up now: sent at once, with no confirmation (a run costs a run, and the
// estimate said what); the row shows its run once the state carries it.
const backing = ref(false);
const refusal = ref<FieldWords | null>(null);
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const backUpShown = computed(
  () => props.canBackUp === true && !continuous.value && running.value === undefined,
);

async function backUp(): Promise<void> {
  if (backing.value || props.reconnecting) return;
  const hadFocus = document.activeElement === backUpEl.value;
  backing.value = true;
  refusal.value = null;
  const sent = await sendBackup(model.id, id.value);
  backing.value = false;
  if (sent.accepted) {
    store.reread("state");
    store.reread("actions");
    emit("backedUp", id.value);
    if (hadFocus) {
      // The button goes once the state carries the run: focus goes to the row.
      const stop = watch(backUpShown, (shown) => {
        if (shown) return;
        stop();
        void nextTick(() => idEl.value?.focus());
      });
    }
    return;
  }
  if (sent.words === "wrong-address") showWrongAddress();
  else refusal.value = sent.words;
}

/** The row's refusal goes when its buttons are used again. */
function clearRefusal(): void {
  refusal.value = null;
}

defineExpose({ focusId: () => idEl.value?.focus() });
</script>

<!-- @spec-link [[rule_on_screen_definitions_from_lexicon]] -->
<template>
  <li
    class="policy-row"
    :data-policy="id"
    :data-deleted="deletedId !== undefined ? 'true' : undefined"
    :data-broken="broken ? 'true' : undefined"
  >
    <div class="policy-row-head">
      <span ref="idEl" class="policy-id" tabindex="-1">{{ id }}</span>
      <span
        v-if="continuous && policy?.shipping !== undefined"
        :class="['chip', stopped ? 'chip-warn' : 'chip-ok']"
        data-part="shipping-chip"
        :data-shipping="stopped ? 'stopped' : 'shipping'"
        >{{ stopped ? m.chipStopped : m.chipShipping }}</span
      >
      <span v-if="deletedId !== undefined" class="ink-2">{{ m.deleted }}</span>
    </div>
    <p v-if="deletedId !== undefined" class="policy-line" data-line="deleted">
      {{ m.deletedLine }}
    </p>
    <template v-else-if="policy !== undefined">
      <p class="policy-summary" data-line="summary">{{ summaryText }}</p>
      <p
        v-if="run !== null"
        class="policy-line"
        data-line="last-run"
        :data-result="run.result === 'none' ? undefined : run.result"
      >
        <template v-if="run.glyph"><span class="glyph" aria-hidden="true">◆ </span></template
        >{{ run.text }}
      </p>
      <template v-if="running !== undefined">
        <p class="policy-line" data-line="running">
          {{
            fill(m.running, {
              time: shortTime(running.started, clock),
              destination: runningTo,
            })
          }}
        </p>
        <ProgressLine
          :from="0"
          :to="1"
          :at="running.progress"
          :label="fill(m.runningLabel, { policy: id })"
          :value-text="fill(m.runningValue, { policy: id, percent: runningShare })"
        />
      </template>
      <p v-if="nextRun !== null" class="policy-line" data-line="next-run">
        {{ fill(m.nextRun, { time: nextRun }) }}
      </p>
      <p v-if="windowLine !== null" class="policy-line" data-line="window">
        <TermTip term="restorable window">{{ m.windowTerm }}</TermTip>{{ windowLine }}
      </p>
      <p v-if="stopped" class="policy-line" data-line="shipping-stopped">{{ stoppedLine }}</p>
      <p v-if="broken" :id="ids.broken" class="policy-broken" data-part="policy-broken">
        <span class="glyph" aria-hidden="true">◆ </span>{{ brokenLine }}
      </p>
      <div class="policy-row-actions" data-part="policy-actions">
        <button
          v-if="backUpShown"
          ref="backUpEl"
          type="button"
          class="btn btn-sm"
          data-part="back-up-now"
          :aria-label="fill(m.backUpNowLabel, { policy: id })"
          :aria-busy="backing ? 'true' : undefined"
          :aria-disabled="reconnecting ? 'true' : undefined"
          :aria-describedby="reconnecting ? hintId : undefined"
          @click="backUp"
        >
          {{ m.backUpNow }}
        </button>
        <button
          v-if="canEdit"
          type="button"
          class="btn btn-sm"
          data-part="edit-policy"
          :aria-label="fill(m.editLabel, { policy: id })"
          :aria-disabled="reconnecting ? 'true' : undefined"
          :aria-describedby="editDescribed"
          @click="(clearRefusal(), edit())"
        >
          {{ m.edit }}
        </button>
      </div>
      <p v-if="refusal !== null" class="field-error" data-part="row-refusal">
        {{ refusal.text }}
        <span v-if="refusal.codeText" class="data">{{ refusal.codeText }}</span>
      </p>
    </template>
    <button
      type="button"
      class="part-more-toggle"
      data-part="copies-toggle"
      :aria-expanded="open ? 'true' : 'false'"
      :aria-controls="ids.more"
      @click="emit('toggle')"
    >
      {{ m.copiesAndRuns }}
    </button>
    <div v-show="open" :id="ids.more" class="part-more-body" data-part="copies-body">
      <BackupTables :id="id" :policy="policy" :box="box" />
    </div>
  </li>
</template>
