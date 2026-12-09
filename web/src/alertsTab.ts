// @spec-link [[req_ui_alert_rules]]
// What the Alerts tab keeps while the game screen is open
// (screens/alert-rules, Layout Tree: One panel, two views; New Rule Form:
// Draft kept): the view shown and the new rule's draft. The tab's
// component is mounted only while it is the shown tab, so it is kept here,
// one per game store: a new game screen has a new store, and leaving the
// game screen discards both.
import { reactive } from "vue";
import type { Op } from "./condition";
import type { FieldWords } from "./refusals";
import type { GameStore } from "./stores/game";

/** A form field a refusal or a required check can sit under. */
export type RuleField = "watch" | "condition" | "value" | "rule";

/** The new rule form's draft. */
export interface RuleDraft {
  open: boolean;
  observable: string;
  op: Op | "";
  value: string;
  rule: string;
  /** The player typed in Rule id: it no longer follows the condition. */
  ruleTyped: boolean;
  /** The required check's words or a refusal's, by the field they sit under. */
  errors: Partial<Record<RuleField, FieldWords>>;
  /** A refusal tied to no field. */
  formError: FieldWords | null;
}

export interface AlertsTabState {
  view: "rules" | "log";
  draft: RuleDraft;
}

export function emptyDraft(): RuleDraft {
  return {
    open: false,
    observable: "",
    op: "",
    value: "",
    rule: "",
    ruleTyped: false,
    errors: {},
    formError: null,
  };
}

const states = new WeakMap<GameStore, AlertsTabState>();

/** The Alerts tab's kept state for a game screen's store. */
export function alertsTabState(store: GameStore): AlertsTabState {
  let state = states.get(store);
  if (state === undefined) {
    state = reactive<AlertsTabState>({ view: "rules", draft: emptyDraft() });
    states.set(store, state);
  }
  return state;
}
