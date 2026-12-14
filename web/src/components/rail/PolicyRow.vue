<script setup lang="ts">
// One backup policy of the Box tab's backups part (screens/box-details,
// Policy Rows): its id, the summary sentence composed from its settings in
// the editor's words, its last run as the backup tool reported it, the run
// in progress with the server's share, its next run (a continuous policy's
// restorable window instead), Edit…, and the Copies and runs it made. A
// deleted policy whose copies the state still lists keeps a row of its own,
// its copies alone. Every figure is the server's; no copy's usability is
// shown, only the outcome of its last test.
// @spec-link [[specification_ui_v05_durability_slices]]
// @spec-link [[rule_backup_policy]]
// @spec-link [[rule_ui_offers_exactly_the_listing]]
// @spec-link [[rule_on_screen_definitions_from_lexicon]]
// @spec-link [[rule_ui_holds_no_rule]]
import { computed, useId, useTemplateRef } from "vue";
import { useGameScreen } from "../../gameScreen";
import {
  copies,
  dataSize,
  destinationWords,
  lastRun,
  siteLabel,
  summary,
  testWords,
  type Policy,
} from "../../durability";
import { shortTime } from "../../format";
import { fill, messages } from "../../messages";
import ProgressLine from "../Progress.vue";
import TermTip from "../TermTip.vue";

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
}>();
const emit = defineEmits<{ edit: []; toggle: [] }>();

const m = messages.backups;
const { model } = useGameScreen();
const ids = { more: useId() };
const idEl = useTemplateRef<HTMLElement>("idEl");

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
const windowLine = computed(() => {
  const w = props.policy?.window;
  if (!continuous.value) return null;
  return w === undefined
    ? fill(m.windowNone, { data: dataLabel.value })
    : fill(m.window, { from: shortTime(w.from, clock.value), to: shortTime(w.to, clock.value) });
});

/** The copies this policy made, newest first. */
const made = computed(() =>
  [...copies(state.value)].filter((c) => c.policy === id.value).reverse(),
);
const reports = computed(() => [...(props.policy?.reports ?? [])].reverse());

function edit(): void {
  if (!props.reconnecting) emit("edit");
}

defineExpose({ focusId: () => idEl.value?.focus() });
</script>

<template>
  <li
    class="policy-row"
    :data-policy="id"
    :data-deleted="deletedId !== undefined ? 'true' : undefined"
  >
    <div class="policy-row-head">
      <span ref="idEl" class="policy-id" tabindex="-1">{{ id }}</span>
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
      <div class="policy-row-actions" data-part="policy-actions">
        <button
          v-if="canEdit"
          type="button"
          class="btn btn-sm"
          data-part="edit-policy"
          :aria-label="fill(m.editLabel, { policy: id })"
          :aria-disabled="reconnecting ? 'true' : undefined"
          :aria-describedby="reconnecting ? hintId : undefined"
          @click="edit"
        >
          {{ m.edit }}
        </button>
      </div>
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
      <div v-if="policy !== undefined" class="table-scroll">
        <table class="data-table backup-table" data-table="runs">
          <caption class="visually-hidden">
            {{
              fill(m.runsCaption, { policy: id })
            }}
          </caption>
          <thead>
            <tr>
              <th scope="col">{{ m.colStart }}</th>
              <th scope="col">{{ m.colReported }}</th>
              <th scope="col" class="num">{{ m.colSize }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in reports" :key="r.start" :data-result="r.outcome">
              <th scope="row">{{ shortTime(r.start, clock) }}</th>
              <td :data-result="r.outcome">
                <span v-if="r.outcome === 'failed'" class="glyph" aria-hidden="true">◆ </span
                >{{ m.outcomes[r.outcome] }}
              </td>
              <td class="num">{{ dataSize(r.gb) }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="reports.length === 0" class="ink-2" data-part="no-runs">{{ m.noRun }}</p>
      </div>
      <div class="table-scroll">
        <table class="data-table backup-table" data-table="copies">
          <caption class="visually-hidden">
            {{
              fill(m.copiesCaption, { policy: id })
            }}
          </caption>
          <thead>
            <tr>
              <th scope="col">{{ m.colPoint }}</th>
              <th scope="col">{{ m.colKeptAt }}</th>
              <th scope="col" class="num">{{ m.colSize }}</th>
              <th scope="col">{{ m.colLocked }}</th>
              <th scope="col">{{ m.colTest }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in made" :key="`${c.target}-${c.at}-${c.disk ?? ''}`" :data-test="c.test">
              <th scope="row">{{ shortTime(c.at, clock) }}</th>
              <td>
                {{ state === null ? c.target : destinationWords(state, c.target) }}
                <span v-if="c.disk !== undefined" class="ink-2">{{ c.disk }}</span>
                <span v-if="c.site !== undefined && state !== null" class="ink-2">{{
                  fill(m.atSite, { site: siteLabel(state, c.site) })
                }}</span>
              </td>
              <td class="num">{{ dataSize(c.gb) }}</td>
              <td>{{ c.locked_until === undefined ? "" : shortTime(c.locked_until, clock) }}</td>
              <td>{{ testWords(c.test) }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="made.length === 0" class="ink-2" data-part="no-copies">{{ m.noCopies }}</p>
      </div>
    </div>
  </li>
</template>
