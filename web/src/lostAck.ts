// An Acknowledge that got no answer (screens/alert-rules, States: Lost
// request): once the reconnection reads the rules again, what happened
// shows by itself; an alert still firing and unacknowledged says it was
// not sent. Nothing is sent again by itself.
// @spec-link [[rule_ui_shows_refusals_in_words]]
import { onBeforeUnmount } from "vue";
import type { GameStore } from "./stores/game";

/**
 * useLostAck keeps the rules whose Acknowledge got no answer; at the next
 * read of the rules, notSent is called for each one still firing and
 * unacknowledged. The function it returns marks a rule's Acknowledge lost.
 */
export function useLostAck(
  store: GameStore,
  notSent: (rule: string) => void,
): (rule: string) => void {
  const lost = new Set<string>();
  const unlisten = store.listen({
    read: (part) => {
      if (part !== "alerts" || lost.size === 0) return;
      for (const rule of lost) {
        const r = store.model.alerts?.alerts.find((x) => x.rule === rule);
        if (r !== undefined && r.state === "firing" && !r.acknowledged) notSent(rule);
      }
      lost.clear();
    },
  });
  onBeforeUnmount(unlisten);
  return (rule) => void lost.add(rule);
}
