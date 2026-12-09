// What the Costs and Customers tabs give their history charts
// (screens/box-details, History Chart): the read bound to the game and a
// business observable, the player's rules on that observable as threshold
// lines (the listing's observable, comparison and number as written; no
// condition is evaluated here), and whether the connection is down, when
// a chart neither reads nor retries.
// @spec-link [[rule_business_observables_history]]
// @spec-link [[rule_ui_holds_no_rule]]
import { getHistory } from "../../api/client";
import type { Alerts } from "../../api/types.gen";
import type { GameModel } from "../../stores/game";
import type { ChartThreshold, HistoryRead } from "../HistoryChart.vue";

/** Reads an observable's minute samples of the game from an instant. */
export function historyRead(game: string, observable: string): HistoryRead {
  return async (from) => (await getHistory(game, observable, from)).samples;
}

/** The player's rules comparing the observable with a number, as the chart draws them. */
export function thresholdsFor(alerts: Alerts | null, observable: string): ChartThreshold[] {
  return (alerts?.alerts ?? []).flatMap((r) =>
    r.observable === observable && r.op !== "=nodata" && r.value !== null
      ? [{ id: r.rule, value: r.value }]
      : [],
  );
}

/** Reconnecting or Server unreachable: reads wait, and Try again is disabled. */
export function connectionDown(model: Pick<GameModel, "connection">): boolean {
  return model.connection === "reconnecting" || model.connection === "unreachable";
}
