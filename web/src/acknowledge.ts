// Acknowledging an alert, and the "acknowledged" test: the one request
// flow every alert slot uses (strip, speed popover, dialogs), and the one
// reading of a rule's state.
import { onBeforeUnmount, ref, type Ref } from "vue";
import * as api from "./api/client";
import { Unreachable, requestError } from "./api/client";

import { messages } from "./messages";
import { fieldWords, type FieldWords } from "./refusals";
import { showWrongAddress } from "./router";
import type { GameStore } from "./stores/game";

type RuleState = { readonly state: string; readonly acknowledged: boolean };

/** A rule firing that nobody has acknowledged: the server's own flag, read. */
// @spec-link [[rule_ui_holds_no_rule]]
export const isUnacknowledged = (r: RuleState): boolean => r.state === "firing" && !r.acknowledged;

/** A rule acknowledged: its state, or the firing flag the server sets. */
// @spec-link [[rule_ui_holds_no_rule]]
export const isAcknowledged = (r: RuleState): boolean =>
  r.state === "acknowledged" || r.acknowledged;

/**
 * useLostAck keeps the rules whose Acknowledge got no answer (screens/alert-rules,
 * States: Lost request): at the next read of the rules, notSent is called
 * for each one still firing and unacknowledged. Nothing is sent again by
 * itself. The function it returns marks a rule's Acknowledge lost.
 */
function useLostAck(store: GameStore, notSent: (rule: string) => void): (rule: string) => void {
  const lost = new Set<string>();
  const unlisten = store.listen({
    read: (part) => {
      if (part !== "alerts" || lost.size === 0) return;
      for (const rule of lost) {
        const r = store.model.alerts?.alerts.find((x) => x.rule === rule);
        if (r !== undefined && isUnacknowledged(r)) notSent(rule);
      }
      lost.clear();
    },
  });
  onBeforeUnmount(unlisten);
  return (rule) => void lost.add(rule);
}

/** What a slot adds to the flow around the request. */
export interface AcknowledgeHooks {
  /** Called when the request is about to be sent. */
  begin?: (rule: string) => void;
  /** Called when the request failed, whatever the reason. */
  failed?: (rule: string) => void;
  /** True when the refusal is already explained on screen: nothing is worded. */
  explained?: (rule: string) => boolean;
}

export interface Acknowledging {
  /** The rule whose Acknowledge is in flight. */
  readonly acking: Ref<string | null>;
  /** The refusal worded under a rule's row. */
  readonly ackError: Ref<{ rule: string; words: FieldWords } | null>;
  readonly acknowledge: (rule: string) => Promise<void>;
}

/**
 * useAcknowledge is a slot's Acknowledge: one request at a time, none while
 * reconnecting, a lost request told once the rules are read again, any other
 * refusal in words under the row.
 */
// @spec-link [[rule_ui_shows_refusals_in_words]]
export function useAcknowledge(
  screen: { model: { id: string }; store: GameStore },
  reconnecting: () => boolean,
  hooks: AcknowledgeHooks = {},
): Acknowledging {
  const acking = ref<string | null>(null);
  const ackError = ref<{ rule: string; words: FieldWords } | null>(null);
  const lose = useLostAck(screen.store, (rule) => {
    ackError.value = { rule, words: { text: messages.alerts.notSent } };
  });

  async function acknowledge(rule: string): Promise<void> {
    if (acking.value !== null || reconnecting()) return;
    acking.value = rule;
    ackError.value = null;
    hooks.begin?.(rule);
    try {
      await api.ackAlert(screen.model.id, rule);
    } catch (err) {
      hooks.failed?.(rule);
      const error = requestError(err);
      if (error instanceof Unreachable) {
        lose(rule);
        return;
      }
      if (hooks.explained?.(rule) === true) return;
      const words = fieldWords(error, { op: "alert-action", rule });
      if (words === "wrong-address") showWrongAddress();
      else ackError.value = { rule, words };
    } finally {
      acking.value = null;
    }
  }

  return { acking, ackError, acknowledge };
}
