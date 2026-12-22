// What the Box tab's parts share (screens/box-details): the selected box and
// the figures every part reads from it, the listing's entries, the action in
// progress, a refusal and the control that sent it, and the focus moves
// between them. BoxTab.vue builds it once and provides it; each part reads it.
// Code moved from BoxTab.vue with its logic unchanged; the UI holds no rule.
// @spec-link [[ui_game_screen_regions]]
import { computed, inject, nextTick, provide, ref, useId, watch } from "vue";
import type { InjectionKey, Ref } from "vue";
import {
  actionsFor,
  controlOf,
  sendAction,
  type ActionControl,
  type ActionEntry,
  type Sent,
} from "../../../actions";
import { amount, count } from "../../../format";
import { boxOf } from "../../../boxes";
import { controlsPresent, useGameScreen } from "../../../gameScreen";
import { arrayOf, partsOfBox, siteOfBox, type HardwarePart } from "../../../hardware";
import { useLateLoading } from "../../../loading";
import { fill, messages } from "../../../messages";
import { diskTooSmallContext, type FieldWords } from "../../../refusals";
import { showWrongAddress } from "../../../router";
import { restoreProgress, restoresOfBox } from "../../../durability/restores";

const b = messages.box;

export type Metric = "cpu" | "mem" | "disk";
const METRICS: readonly Metric[] = ["cpu", "mem", "disk"];

/** A function ref that keeps the element in a ref of the context. */
export function elRef(target: Ref<HTMLElement | null>): (el: unknown) => void {
  return (el) => {
    target.value = el instanceof HTMLElement ? el : null;
  };
}

type Screen = ReturnType<typeof useGameScreen>;

/** The selected box, and the figures every part reads from it. */
// @spec-link [[rule_ui_holds_no_rule]]
function useSelection(screen: Screen) {
  const { model, mode } = screen;
  // --- The box ----------------------------------------------------------------------

  /**
   * The selected box: the store's selection, which the map sets with the
   * request that opens this tab and clears on its own (a second click,
   * Escape), so it is what the tab shows.
   */
  const boxId = computed<string | null>(() => model.selectedBox);
  const state = computed(() => model.state);
  const box = computed(() =>
    boxId.value === null ? null : (boxOf(state.value, boxId.value) ?? null),
  );
  const currency = computed(() => state.value?.scenario.currency ?? "USD");
  const money = (decimal: string) => amount(decimal, currency.value);

  /** Object storage: cloud (billed per GB, no sensor reads it) or, on a site, a NAS. */
  const isStorage = computed(() => box.value?.kind === "object_storage");

  /** The controls that change the game are on the page (Playing, Reconnecting). */
  const controls = computed(() => controlsPresent(mode.value));
  const reconnecting = computed(() => mode.value === "reconnecting");

  /** The box's site, by the inventory; undefined for a box with no site (the cloud). */
  const siteId = computed(() =>
    boxId.value === null ? undefined : siteOfBox(state.value, boxId.value),
  );
  /** Cloud object storage: billed per GB stored, with no size of its own. */
  const cloudStorage = computed(() => isStorage.value && siteId.value === undefined);
  /** A NAS: object storage on a site, owned. */
  const nas = computed(() => isStorage.value && siteId.value !== undefined);

  /**
   * The box's gauges: cpu, mem and, on a database, disk. Object storage has
   * no cpu or mem: a NAS (object storage on a site) shows disk alone, cloud
   * object storage none (no basic sensor reads it).
   */
  function metricsOf(x: { kind: string; metrics: Record<string, unknown> }): Metric[] {
    if (x.kind === "object_storage") return siteId.value === undefined ? [] : ["disk"];
    return METRICS.filter((m) => m in x.metrics);
  }

  type Rule = NonNullable<typeof model.alerts>["alerts"][number];

  /** The player's rules whose condition names this box's cpu, mem or disk. */
  const rules = computed<Rule[]>(() => {
    const x = box.value;
    if (x === null) return [];
    return (model.alerts?.alerts ?? []).filter((r) =>
      METRICS.some((metric) => r.observable === `${x.id}.${metric}`),
    );
  });

  const boxCost = computed(() => {
    const x = box.value;
    if (x === null) return null;
    return state.value?.costs.boxes.find((c) => c.id === x.id) ?? null;
  });
  const boxPrice = computed(() => boxCost.value?.price_per_month ?? null);
  /** A box on a site: owned, not billed hosting. */
  const owned = computed(() => boxCost.value?.owned === true);

  return {
    boxId,
    state,
    box,
    currency,
    money,
    isStorage,
    controls,
    reconnecting,
    siteId,
    cloudStorage,
    nas,
    metricsOf,
    rules,
    boxCost,
    boxPrice,
    owned,
  };
}

type Selection = ReturnType<typeof useSelection>;

/** The action in progress on the box, and the restores writing into it. */
function useProgress({ box, state }: Selection) {
  // --- Progress ---------------------------------------------------------------------

  const action = computed(() => box.value?.action ?? null);
  const progressText = ref<HTMLElement | null>(null);
  const a_isOwnWork = computed(
    () => action.value?.kind === "reinstall" || action.value?.kind === "boot",
  );

  // A restore, a test or a partial restore writing into this box, its words
  // from the phase, the progress and the end the server worked out again on
  // the latest state read or frame (Restore Progress); a reinstall is the
  // action's own progress line.
  const restoreLines = computed(() => {
    const s = state.value;
    const x = box.value;
    if (s === null || x === null || a_isOwnWork.value) return [];
    return restoresOfBox(s, x.id).map((r) => {
      const line = restoreProgress(s, r, s.time);
      return {
        key: `${r.box}-${r.what}-${r.test}`,
        ...line,
        label: fill(b.progressLabel, { action: line.text.split(" · ")[0] ?? "", box: x.label }),
        valueText: fill(b.restoreValue, { percent: line.percent }),
      };
    });
  });

  // After an accepted action, focus goes to the progress line once the state
  // carries the action.
  let focusProgress = false;
  function focusProgressLine(): void {
    focusProgress = false;
    void nextTick(() => progressText.value?.focus());
  }
  watch(action, (now) => {
    if (now !== null && focusProgress) focusProgressLine();
  });

  /** After an accepted action: focus to the progress line once the state carries the action. */
  function focusProgressOnceStarted(): void {
    focusProgress = true;
    if (action.value !== null) focusProgressLine();
  }

  return { action, progressText, restoreLines, focusProgressOnceStarted };
}

/** The box's parts and array, and the state of the Hardware part's forms. */
function useHardware({ boxId, state }: Selection) {
  // --- Hardware (shared with the size part) -----------------------------------------

  const PART_ORDER: Readonly<Record<string, number>> = { disk: 0, psu: 1 };
  /** The box's parts: the disks in the array's order, then the power supplies. */
  const boxParts = computed<HardwarePart[]>(() => {
    const x = boxId.value;
    if (x === null) return [];
    return partsOfBox(state.value, x).sort(
      (a, c) => (PART_ORDER[a.kind] ?? 2) - (PART_ORDER[c.kind] ?? 2),
    );
  });

  const array = computed(() => {
    const x = boxId.value;
    const a = x === null ? undefined : arrayOf(state.value, x);
    if (a === undefined) return null;
    const chip =
      a.state === null
        ? b.arrayUnknown
        : (b.arrayStates[a.state] ?? { cls: "chip-unknown", text: a.state });
    return {
      level: b.levels[a.level] ?? a.level,
      disks: count(boxParts.value.filter((p) => p.kind === "disk").length, ...b.disks),
      chip,
      state: a.state,
      rebuild: a.rebuild,
    };
  });

  /** The repair form open in the Hardware part: one at a time, by row. */
  const openForm = ref<{ row: string; kind: string } | null>(null);
  /** The last accepted swap or install, for assistive technology. */
  const hardwareStatus = ref("");

  return { boxParts, array, openForm, hardwareStatus };
}

/** The listing's entries, a refusal, and the focus between them; the resize dialog's state. */
// @spec-link [[rule_ui_offers_exactly_the_listing]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
function useActions(
  screen: Screen,
  id: string,
  sel: Selection,
  progress: ReturnType<typeof useProgress>,
  hardware: ReturnType<typeof useHardware>,
) {
  const { model, store } = screen;
  const { boxId, box, controls, reconnecting } = sel;
  const { openForm, hardwareStatus } = hardware;
  // --- Actions ----------------------------------------------------------------------

  /** The box's entries the Hardware part shows, not the Actions part. */
  const HARDWARE_KINDS = new Set(["rebuild_array", "install_part", "restore"]);

  const allEntries = computed(() =>
    boxId.value === null ? null : actionsFor(model.actions, boxId.value),
  );
  const entries = computed(
    () => allEntries.value?.filter((e) => !HARDWARE_KINDS.has(e.kind)) ?? null,
  );
  const rebuildEntry = computed(
    () => allEntries.value?.find((e) => e.kind === "rebuild_array") ?? null,
  );
  const installEntry = computed(
    () => allEntries.value?.find((e) => e.kind === "install_part") ?? null,
  );
  const actionsFailed = computed(() => model.parts.actions.status === "failed");
  const actionsLoading = computed(() => !actionsFailed.value && entries.value === null);
  const lateActions = useLateLoading(actionsLoading);
  const actionControls = computed<ActionControl[]>(() => (entries.value ?? []).map(controlOf));

  /** A refusal's words, under the control of the action it refused. */
  const refusal = ref<{ box: string; kind: string; words: FieldWords } | null>(null);
  const busy = ref<string | null>(null);
  const refusalShown = computed(() =>
    refusal.value !== null && refusal.value.box === boxId.value ? refusal.value : null,
  );
  /** A refusal whose action the re-read listing no longer offers: shown under the head. */
  const orphanRefusal = computed(() => {
    const r = refusalShown.value;
    if (r === null) return null;
    if (r.kind === "rebuild_array" && rebuildEntry.value !== null) return null;
    return actionControls.value.some((c) => c.entry.kind === r.kind) ? null : r;
  });
  const refusalFor = (entry: ActionEntry) =>
    refusalShown.value?.kind === entry.kind ? refusalShown.value : null;

  const ids = {
    hint: `${id}-reconnect`,
    refusal: (kind: string) => `${id}-refusal-${kind}`,
    ownHint: (kind: string) => `${id}-hint-${kind}`,
    range: (metric: string) => `${id}-range-${metric}`,
    diskInUse: `${id}-disk-in-use`,
  };

  function describedBy(entry: ActionEntry, own?: string): string | undefined {
    const parts: string[] = [];
    if (reconnecting.value) parts.push(ids.hint);
    if (own !== undefined) parts.push(own);
    if (refusalFor(entry) !== null) parts.push(ids.refusal(entry.kind));
    return parts.length === 0 ? undefined : parts.join(" ");
  }

  const actionButtons = new Map<string, HTMLElement>();
  function setButton(kind: string, el: unknown): void {
    if (el instanceof HTMLElement) actionButtons.set(kind, el);
    else actionButtons.delete(kind);
  }
  const orphanWords = ref<HTMLElement | null>(null);

  /**
   * Focus to an action's control; to the refusal's words under the head when
   * the listing has already taken the control away (screens/box-details,
   * Focus Management: Refused control gone).
   */
  const focusButton = (kind: string) => () => {
    const button = actionButtons.get(kind);
    if (button !== undefined) button.focus();
    else if (orphanRefusal.value?.kind === kind) orphanWords.value?.focus();
  };

  // A re-read listing takes the refused control away, or brings it back:
  // focus follows the refusal from the control to its words under the head,
  // and back, but only if it is where the refusal was; if the player moved it
  // elsewhere, it stays there. Checked before the panel re-renders, while the
  // leaving element still holds focus.
  watch(
    () => orphanRefusal.value?.kind ?? null,
    (orphan, was) => {
      const kind = orphan ?? was;
      if (kind === null) return;
      const focused = document.activeElement;
      const held =
        orphan !== null
          ? focused !== null && focused === actionButtons.get(kind)
          : focused !== null && focused === orphanWords.value && refusalShown.value?.kind === kind;
      if (held) void nextTick(focusButton(kind));
    },
    { flush: "pre" },
  );

  /**
   * What an action's answer does (flows/act-on-a-box, Routing Rules):
   * accepted, re-read the state and the listing and move focus to the
   * progress line; refused, show the words under the control, re-read the
   * listing, and give focus back to the control (or its words, once gone).
   */
  function answered(entry: ActionEntry, sent: Sent): void {
    store.reread("actions");
    if (sent.accepted) {
      store.reread("state");
      // A rebuild keeps focus on its button until the listing takes it away.
      if (entry.kind === "rebuild_array") return;
      progress.focusProgressOnceStarted();
      return;
    }
    if (sent.words === "wrong-address") {
      showWrongAddress();
      return;
    }
    refusal.value = { box: entry.target, kind: entry.kind, words: sent.words };
    void nextTick(focusButton(entry.kind));
  }

  async function send(entry: ActionEntry): Promise<void> {
    if (busy.value !== null || reconnecting.value || box.value === null) return;
    refusal.value = null;
    busy.value = entry.kind;
    const sent = await sendAction(model.id, entry, box.value.label);
    busy.value = null;
    answered(entry, sent);
  }

  // --- Resize dialog ----------------------------------------------------------------

  const dialogOpen = ref(false);

  // Another box, or the controls leaving (Watching, Ended, Game left): the
  // dialog closes without sending, and a shown refusal is cleared.
  watch(boxId, () => {
    dialogOpen.value = false;
    refusal.value = null;
    openForm.value = null;
    hardwareStatus.value = "";
  });
  watch(controls, (present) => {
    if (!present) dialogOpen.value = false;
  });

  return {
    entries,
    rebuildEntry,
    installEntry,
    actionsFailed,
    actionsLoading,
    lateActions,
    actionControls,
    refusal,
    busy,
    refusalShown,
    orphanRefusal,
    refusalFor,
    ids,
    describedBy,
    actionButtons,
    setButton,
    orphanWords,
    focusButton,
    answered,
    send,
    dialogOpen,
  };
}

/** The resize control's chosen size and its confirmation's send. */
function useResize(screen: Screen, sel: Selection, actions: ReturnType<typeof useActions>) {
  const { boxId, box } = sel;
  const { actionControls, busy, refusal, dialogOpen, focusButton, answered } = actions;
  /** The size chosen in the select; the first of the listing's by default. */
  const chosen = ref<string | null>(null);
  const resize = computed(() => {
    const c = actionControls.value.find((x) => x.kind === "resize");
    return c?.kind === "resize" ? c : null;
  });
  // The default is the first size not marked too small; a size the server marks
  // after it was chosen is no longer the choice.
  watch(
    () =>
      [
        boxId.value,
        resize.value?.sizes.map((s) => `${s.id}${s.too_small === true ? "!" : ""}`).join(","),
      ] as const,
    () => {
      const sizes = resize.value?.sizes ?? [];
      if (!sizes.some((s) => s.id === chosen.value && s.too_small !== true)) {
        chosen.value = (sizes.find((s) => s.too_small !== true) ?? sizes[0])?.id ?? null;
      }
    },
    { immediate: true },
  );
  const chosenSize = computed(() => {
    const size = resize.value?.sizes.find((s) => s.id === chosen.value) ?? null;
    return size?.too_small === true ? null : size;
  });
  /** The offer's disk in use, the server's figures (on a box with a DISK gauge). */
  const diskInUse = computed(() => resize.value?.entry.disk_in_use ?? null);
  const resizing = ref(false);

  function closeDialog(): void {
    dialogOpen.value = false;
    void nextTick(focusButton("resize"));
  }

  async function confirmResize(): Promise<void> {
    const c = resize.value;
    const size = chosenSize.value;
    if (c === null || size === null || box.value === null || busy.value !== null) return;
    refusal.value = null;
    resizing.value = true;
    busy.value = c.entry.kind;
    const sent = await sendAction(
      screen.model.id,
      c.entry,
      box.value.label,
      { size: size.id },
      diskTooSmallContext(box.value.label, size.id, c.sizes),
    );
    busy.value = null;
    resizing.value = false;
    // The dialog closes on the answer (Cancel, before it, withdrew nothing).
    dialogOpen.value = false;
    answered(c.entry, sent);
  }

  return { chosen, resize, chosenSize, diskInUse, resizing, closeDialog, confirmResize };
}

function createBoxContext() {
  const screen = useGameScreen();
  const id = useId();
  const selection = useSelection(screen);
  const progress = useProgress(selection);
  const hardware = useHardware(selection);
  const actions = useActions(screen, id, selection, progress, hardware);
  const resize = useResize(screen, selection, actions);
  return {
    screen,
    id,
    wait: screen.wait,
    ...selection,
    action: progress.action,
    progressText: progress.progressText,
    restoreLines: progress.restoreLines,
    ...hardware,
    ...actions,
    ...resize,
  };
}

export type BoxContext = ReturnType<typeof createBoxContext>;

const key: InjectionKey<BoxContext> = Symbol("boxTab");

/** Build the Box tab's shared context and provide it to its parts. */
export function provideBoxContext(): BoxContext {
  const context = createBoxContext();
  provide(key, context);
  return context;
}

/** The Box tab's shared context, inside the tab. */
export function useBoxContext(): BoxContext {
  const context = inject(key);
  if (context === undefined) throw new Error("the Box tab's parts are mounted outside it");
  return context;
}
