<script setup lang="ts">
// The Box tab's backups part (screens/box-details, Backups): on every box
// of a game with backups, the tiers of the data here, the policies whose
// source is here with what the backup tool reported of their runs and
// copies, and the buttons the listing offers: New policy… and each row's
// Edit…, which open the policy editor. Everything is the server's as the
// state and the listing sent it; the part holds no figure of its own, and
// no copy's usability, only the outcome of its last test.
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[specification_ui_v05_durability_slices]]
// @spec-link [[rule_backup_policy]]
// @spec-link [[rule_set_policy_action]]
// @spec-link [[rule_ui_offers_exactly_the_listing]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[rule_on_screen_definitions_from_lexicon]]
import { computed, nextTick, reactive, ref, useTemplateRef, watch } from "vue";
import {
  deletedPoliciesOfBox,
  duration,
  durability,
  policiesOfBox,
  policyOf,
  setPolicyEntry,
  tierLines,
} from "../../durability";
import { useGameScreen } from "../../gameScreen";
import { fill, messages } from "../../messages";
import BackupPolicyDialog from "../BackupPolicyDialog.vue";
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
const { model, store } = useGameScreen();
const headEl = useTemplateRef<HTMLElement>("headEl");
const newEl = useTemplateRef<HTMLButtonElement>("newEl");
const rowEls = reactive<Record<string, InstanceType<typeof PolicyRow> | null>>({});

const state = computed(() => model.state);
const shown = computed(() => durability(state.value) !== null);
const boxState = computed(() => state.value?.boxes.find((b) => b.id === props.box));
const tiers = computed(() => tierLines(boxState.value));
const mine = computed(() => (state.value === null ? [] : policiesOfBox(state.value, props.box)));
const deleted = computed(() =>
  state.value === null ? [] : deletedPoliciesOfBox(state.value, props.box),
);
const entry = computed(() => setPolicyEntry(model.actions));
const canSet = computed(() => props.controls && entry.value !== undefined);
const noPolicy = computed(() => mine.value.length === 0);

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
        :can-edit="canSet"
        :reconnecting="reconnecting"
        :hint-id="hintId"
        :open="open.has(policy.id)"
        @edit="open_({ mode: 'edit', id: policy.id })"
        @toggle="toggle(policy.id)"
      />
      <PolicyRow
        v-for="id in deleted"
        :key="`deleted-${id}`"
        :deleted-id="id"
        :can-edit="false"
        :reconnecting="reconnecting"
        :open="open.has(id)"
        @toggle="toggle(id)"
      />
    </ul>

    <p v-if="noPolicy" class="empty-state" data-part="no-policy">
      {{ canSet ? `${m.noPolicy} ${m.noPolicyOffer}` : m.noPolicy }}
    </p>

    <div v-if="canSet" class="cluster" data-part="part-actions">
      <button
        ref="newEl"
        type="button"
        class="btn btn-quiet"
        data-part="new-policy"
        :aria-disabled="reconnecting ? 'true' : undefined"
        :aria-describedby="reconnecting ? hintId : undefined"
        @click="open_({ mode: 'new' })"
      >
        {{ m.newPolicy }}
      </button>
    </div>

    <div class="visually-hidden" role="status" data-part="backups-status">{{ status }}</div>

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
