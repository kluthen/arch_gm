<script setup lang="ts">
// The Box tab's backups part (screens/box-details, Backups): on every box
// of a game with backups, the tiers of the data here, the policies whose
// source is here with what the backup tool reported of their runs and
// copies, and the buttons the listing offers: New policy… and each row's
// Edit…, which open the policy editor. Everything is the server's as the
// state and the listing sent it; the part holds no figure of its own, and
// no copy's usability, only the outcome of its last test.
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[rule_backup_policy]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[rule_on_screen_definitions_from_lexicon]]
import { computed, nextTick, reactive, ref, useId, useTemplateRef, watch } from "vue";
import {
  deletedPoliciesOfBox,
  durability,
  policiesOfBox,
  policyOf,
  setPolicyEntry,
  tierLines,
} from "../../durability";
import {
  disksOfBox,
  heldHere,
  lastRestore,
  restoreEntry,
  restoresOfBox,
} from "../../durability/restores";
import { duration } from "../../durability/words";
import { policyLimit } from "../../durability/editor";
import { wait } from "../../format";
import { boxLabel, boxOf } from "../../boxes";
import { useGameScreen } from "../../gameScreen";
import { fill, messages } from "../../messages";
import BackupPolicyDialog from "../BackupPolicyDialog.vue";
import RestoreDialog from "../RestoreDialog.vue";
import TermTip from "../TermTip.vue";
import PolicyRow from "./PolicyRow.vue";

const props = defineProps<{
  /** The selected box's id. */
  box: string;
  /** The controls that change the game are on the page (Playing, Reconnecting). */
  controls: boolean;
  /** Reconnecting: the buttons are aria-disabled. */
  reconnecting: boolean;
  /** The reconnect hint's id, describing the disabled buttons. */
  hintId?: string | undefined;
}>();

const m = messages.backups;
const screen = useGameScreen();
const { model, store } = screen;
const headEl = useTemplateRef<HTMLElement>("headEl");
const newEl = useTemplateRef<HTMLButtonElement>("newEl");
const rowEls = reactive<Record<string, InstanceType<typeof PolicyRow> | null>>({});

const state = computed(() => model.state);
const boxLabelOf = (id: string) => boxLabel(state.value, id);
const shown = computed(() => durability(state.value) !== null);
const boxState = computed(() => boxOf(state.value, props.box));
// @spec-link [[rule_ui_holds_no_rule]]
const tiers = computed(() => tierLines(boxState.value));
const mine = computed(() => (state.value === null ? [] : policiesOfBox(state.value, props.box)));
const deleted = computed(() =>
  state.value === null ? [] : deletedPoliciesOfBox(state.value, props.box),
);
const entry = computed(() => setPolicyEntry(model.actions));
// @spec-link [[rule_set_policy_action]]
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const canSet = computed(() => props.controls && entry.value !== undefined);
// The offer's limit_reached: New policy… is inert with its reason; Edit… stays.
const limit = computed(() => policyLimit(entry.value));
const newBlocked = computed(() => limit.value.reached);
const hintIds = { limit: useId() };
const newDescribed = computed(() => {
  const named = [
    newBlocked.value ? hintIds.limit : "",
    props.reconnecting ? (props.hintId ?? "") : "",
  ];
  return named.filter((x) => x !== "").join(" ") || undefined;
});
const noPolicy = computed(() => mine.value.length === 0);
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const canBackUp = computed(
  () => props.controls && model.actions?.actions.some((a) => a.kind === "backup") === true,
);

// --- Restore, held copies, removable disks and the last restore -----------------------

// @spec-link [[specification_ui_v05_durability_slices]]
const restoreOffer = computed(() => restoreEntry(model.actions, props.box));
// @spec-link [[rule_ui_offers_exactly_the_listing]]
const canRestore = computed(() => props.controls && restoreOffer.value !== undefined);
const restoreEl = useTemplateRef<HTMLButtonElement>("restoreEl");
const restoring = ref(false);
/** On an encrypted box, or one that can be reinstalled, Restore… is the way back. */
const bringBack = computed(
  () => boxState.value?.encrypted === true || restoreOffer.value?.restore?.reinstall === true,
);
const held = computed(() => (state.value === null ? [] : heldHere(state.value, props.box)));
const clock = computed(() => state.value?.time ?? "");
const disks = computed(() =>
  state.value === null ? [] : disksOfBox(state.value, props.box, clock.value),
);
const last = computed(() =>
  state.value === null ? null : lastRestore(state.value, props.box, clock.value),
);

function openRestore(): void {
  if (props.reconnecting || restoreOffer.value === undefined) return;
  status.value = "";
  restoring.value = true;
}

function restoreClosed(result: "cancel" | "restore" | { test: string }): void {
  restoring.value = false;
  if (typeof result === "object") {
    status.value = fill(m.testStarted, { box: result.test });
  }
  if (result === "restore") {
    focusProgress();
    return;
  }
  void nextTick(() => restoreEl.value?.focus());
}

/** Focus on the progress line once the state carries the restore. */
function focusProgress(): void {
  const there = () => restoresOfBox(state.value, props.box).length > 0;
  const go = () =>
    void nextTick(() =>
      document
        .querySelector<HTMLElement>('[data-part="restore-progress"] [data-part="progress-text"]')
        ?.focus(),
    );
  if (there()) {
    go();
    return;
  }
  const stop = watch(there, (now) => {
    if (!now) return;
    stop();
    go();
  });
}

function openSource(id: string | null): void {
  if (id === null) return;
  store.selectBox(id);
  screen.showTab({ tab: "box", box: id });
  // The source's Box tab fills the button's place: focus moves to the rail's tab panel, as
  // the Hardware part's Open site does (screens/box-details, Focus and Keyboard).
  void nextTick(() => document.querySelector<HTMLElement>(".layout-rail-scroll")?.focus());
}

// --- Copies and runs ---------------------------------------------------------------

/** Each row's own toggle, closed by default, kept open while the box stays selected. */
const open = ref(new Set<string>());
watch(
  () => props.box,
  () => {
    open.value = new Set();
    editing.value = null;
  },
);
function toggle(id: string): void {
  const next = new Set(open.value);
  if (!next.delete(id)) next.add(id);
  open.value = next;
}

// --- The editor ---------------------------------------------------------------------

type Editing = { readonly mode: "new" } | { readonly mode: "edit"; readonly id: string };
const editing = ref<Editing | null>(null);
const status = ref("");
const editedPolicy = computed(() => {
  const e = editing.value;
  return e?.mode === "edit" ? policyOf(state.value, e.id) : undefined;
});

function open_(next: Editing): void {
  if (props.reconnecting || entry.value === undefined) return;
  if (next.mode === "new" && newBlocked.value) return;
  status.value = "";
  editing.value = next;
}

function closed(focus: "opener" | "head" | { policy: string }): void {
  const was = editing.value;
  editing.value = null;
  void nextTick(() => {
    if (focus === "head") headEl.value?.focus();
    else if (focus === "opener") {
      if (was?.mode === "edit") {
        document
          .querySelector<HTMLElement>(`[data-policy="${was.id}"] [data-part="edit-policy"]`)
          ?.focus();
      } else newEl.value?.focus();
    } else focusPolicy(focus.policy);
  });
}

/** Focus on the policy's id once its row shows (the re-read state may still be on its way). */
function focusPolicy(id: string): void {
  if (rowEls[id] != null) {
    rowEls[id]?.focusId();
    return;
  }
  const stop = watch(
    () => mine.value.some((x) => x.id === id),
    (there) => {
      if (!there) return;
      stop();
      void nextTick(() =>
        document.querySelector<HTMLElement>(`[data-policy="${id}"] .policy-id`)?.focus(),
      );
    },
  );
}

// A saved or deleted policy takes effect when the game's next tick runs: the
// state is read again once a frame passes the tick the answer was stamped with.
const applying = ref<number | null>(null);
watch(
  () => model.frame?.tick,
  (tick) => {
    if (applying.value === null || tick === undefined || tick <= applying.value) return;
    applying.value = null;
    store.reread("state");
    store.reread("actions");
  },
);

function saved(name: string, tick: number | undefined): void {
  status.value = fill(m.saved, { policy: name });
  applying.value = tick ?? null;
  closed({ policy: name });
}
function removed(name: string, tick: number | undefined): void {
  status.value = fill(m.deletedStatus, { policy: name });
  applying.value = tick ?? null;
  closed("head");
}
</script>

<template>
  <div v-if="shown" class="panel stack-lg" data-part="box-backups">
    <h3 ref="headEl" class="panel-head" tabindex="-1" data-part="backups-head">
      <TermTip term="backup">{{ m.head }}</TermTip>
    </h3>

    <div v-if="tiers.length > 0" class="stack" data-part="tiers">
      <p v-for="(t, i) in tiers" :key="t.id" class="tier-line" :data-data="t.id">
        <span>{{ t.label }}</span>
        <span class="data"
          ><template v-if="t.targets.rpo_seconds !== undefined"
            ><TermTip v-if="i === 0" term="RPO">RPO</TermTip><template v-else>RPO</template
            >{{ fill(m.target, { target: duration(t.targets.rpo_seconds) }) }}</template
          ><template
            v-if="t.targets.rpo_seconds !== undefined && t.targets.rto_seconds !== undefined"
            >{{ m.sep }}</template
          ><template v-if="t.targets.rto_seconds !== undefined"
            ><TermTip v-if="i === 0" term="RTO">RTO</TermTip><template v-else>RTO</template
            >{{ fill(m.target, { target: duration(t.targets.rto_seconds) }) }}</template
          ></span
        >
      </p>
      <p class="field-hint" data-part="tier-hint">
        <TermTip term="service tier">{{ m.tierTerm }}</TermTip>{{ m.tierHint }}
      </p>
    </div>

    <ul v-if="mine.length > 0 || deleted.length > 0" class="stack" data-part="policies">
      <PolicyRow
        v-for="policy in mine"
        :key="policy.id"
        :ref="(el) => (rowEls[policy.id] = el as InstanceType<typeof PolicyRow> | null)"
        :policy="policy"
        :box="box"
        :can-back-up="canBackUp"
        :can-edit="canSet"
        :reconnecting="reconnecting"
        :hint-id="hintId"
        :open="open.has(policy.id)"
        @edit="open_({ mode: 'edit', id: policy.id })"
        @toggle="toggle(policy.id)"
        @backed-up="status = fill(m.backUpStarted, { policy: policy.id })"
      />
      <PolicyRow
        v-for="id in deleted"
        :key="`deleted-${id}`"
        :deleted-id="id"
        :box="box"
        :can-edit="false"
        :reconnecting="reconnecting"
        :open="open.has(id)"
        @toggle="toggle(id)"
      />
    </ul>

    <p v-if="noPolicy" class="empty-state" data-part="no-policy">
      {{ canSet && !newBlocked ? `${m.noPolicy} ${m.noPolicyOffer}` : m.noPolicy }}
    </p>

    <div v-if="held.length > 0" class="stack" data-part="held-copies">
      <h4 class="group-head">{{ m.heldHead }}</h4>
      <ul class="media-list">
        <li v-for="h in held" :key="h.policy" class="media-row" :data-policy-held="h.policy">
          <span class="media-name">{{ h.policy }}</span>
          <span>{{ m.sep }}{{ h.text }}</span>
          <button
            v-if="h.source !== null && controls"
            type="button"
            class="btn btn-quiet btn-sm"
            data-part="open-source"
            :aria-disabled="reconnecting ? 'true' : undefined"
            @click="!reconnecting && openSource(h.source)"
          >
            {{ fill(m.openBoxButton, { box: boxLabelOf(h.source) }) }}
          </button>
        </li>
      </ul>
    </div>

    <div v-if="disks.length > 0" class="stack" data-part="removable-disks">
      <h4 class="group-head">
        <TermTip term="removable disk">{{ m.disksHead }}</TermTip>
      </h4>
      <ul class="media-list">
        <li v-for="d in disks" :key="d.part" class="media-row" :data-disk="d.part">
          <span class="media-name">{{ d.name }}</span>
          <span
            >{{ m.sep }}{{ d.copy }}{{ m.sep }}{{ d.place
            }}<template v-if="d.arrives !== null"
              >{{ fill(m.diskArrives, { at: wait(d.arrives, clock).at })
              }}<span v-if="wait(d.arrives, clock).left !== null" class="wait-left">{{
                wait(d.arrives, clock).left
              }}</span></template
            ></span
          >
        </li>
      </ul>
    </div>

    <div v-if="last !== null" class="stack" data-part="last-restore">
      <h4 class="group-head">{{ m.lastRestoreHead }}</h4>
      <dl class="facts data">
        <dt>{{ m.lastRestored }}</dt>
        <dd>{{ last.restored }}</dd>
        <dt>{{ m.lastEnded }}</dt>
        <dd>{{ last.ended }}</dd>
        <template v-if="last.unusable">
          <dt>{{ m.lastOutcome }}</dt>
          <dd>{{ m.lastUnusable }}</dd>
        </template>
        <template v-else>
          <dt>
            <TermTip term="RPO">{{ m.lastRpo }}</TermTip>
          </dt>
          <dd>{{ last.rpo }}</dd>
          <dt>
            <TermTip term="RTO">{{ m.lastRto }}</TermTip>
          </dt>
          <dd>{{ last.rto }}</dd>
        </template>
      </dl>
    </div>

    <div v-if="canSet || canRestore" class="cluster" data-part="part-actions">
      <button
        v-if="canRestore"
        ref="restoreEl"
        type="button"
        :class="['btn', bringBack ? 'btn-primary' : '']"
        data-part="restore"
        :aria-label="fill(m.restoreLabel, { box: boxLabelOf(box) })"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-describedby="reconnecting ? hintId : undefined"
        @click="openRestore"
      >
        {{ m.restore }}
      </button>
      <button
        v-if="canSet"
        ref="newEl"
        type="button"
        class="btn btn-quiet"
        data-part="new-policy"
        :aria-disabled="reconnecting || newBlocked ? 'true' : undefined"
        :aria-describedby="newDescribed"
        @click="open_({ mode: 'new' })"
      >
        {{ m.newPolicy }}
      </button>
    </div>

    <p v-if="canSet && newBlocked" :id="hintIds.limit" class="field-hint" data-part="limit-reached">
      {{ fill(m.limitReached, { max: limit.max }) }}
    </p>

    <div class="visually-hidden" role="status" data-part="backups-status">{{ status }}</div>

    <RestoreDialog
      v-if="restoring && restoreOffer !== undefined"
      :box="box"
      :entry="restoreOffer"
      :reconnecting="reconnecting"
      :hint-id="hintId"
      @close="restoreClosed"
    />

    <BackupPolicyDialog
      v-if="editing !== null && entry !== undefined && state !== null"
      :mode="editing.mode"
      :box="box"
      :policy="editedPolicy"
      :entry="entry"
      :reconnecting="reconnecting"
      @close="closed('opener')"
      @saved="saved"
      @deleted="removed"
    />
  </div>
</template>
