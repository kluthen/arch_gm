// The speed as the game screen shows it (flows/control-speed): the holding
// alerts from the server's lists, dropped at once when an alert message
// ends a hold, and the reason line from the speed and alert messages, in
// whichever order they come.
import { reactive } from "vue";
import { describe, expect, it } from "vitest";
import type { AlertMessage, SpeedMessage, State } from "../src/api/types.gen";
import { SpeedTracker, isMonthEnd, reasonWords } from "../src/speed";
import type { GameModel, StoreListener } from "../src/stores/game";

function fakeStore() {
  let listener: StoreListener = {};
  const model = reactive({
    state: null as State | null,
    alerts: null,
    alertLog: [],
  }) as unknown as GameModel;
  return {
    model,
    listen(l: StoreListener) {
      listener = l;
      return () => {
        listener = {};
      };
    },
    speed(over: Partial<SpeedMessage>) {
      const m: SpeedMessage = {
        type: "speed",
        seq: 1,
        tick: 100,
        status: "running",
        target: "1",
        until: null,
        held_by: [],
        reason: "player",
        ...over,
      };
      listener.message?.(m, "2027-01-04T03:00:00Z");
    },
    alert(rule: string, state: AlertMessage["state"], time = "2027-01-04T03:25:00Z") {
      const m: AlertMessage = {
        type: "alert",
        seq: 2,
        tick: 200,
        rule,
        condition: "cash<100.00",
        state,
        unit: "money",
        value: "80.00",
      };
      listener.message?.(m, time);
    },
    frame(target: string) {
      listener.message?.(
        {
          type: "frame",
          seq: 3,
          tick: 300,
          from_tick: 299,
          to_tick: 300,
          time: "2027-01-04T00:05:00Z",
          status: "running",
          observables: {},
          customers: 10,
          mrr: "490.00",
          cash: "80.00",
          unbilled: "0.00",
          segments: {},
          objectives: [],
          speed: { target, achieved: 1 },
        },
        "2027-01-04T00:05:00Z",
      );
    },
    read(state: Partial<State>) {
      model.state = { time: "2027-01-04T03:30:00Z", until: null, held_by: [], ...state } as State;
      listener.read?.("state");
    },
  };
}

const NOW = "2027-01-04T03:30:00Z";
const words = (t: SpeedTracker) => (t.state.line === null ? null : reasonWords(t.state.line, NOW));

describe("the speed tracker", () => {
  // @test-link [[rule_speed_ladder]]
  it("follows the target the server reports, from speed messages and frames", () => {
    const store = fakeStore();
    const t = new SpeedTracker(store);
    expect(t.state.target).toBeNull();
    store.speed({ reason: "join" });
    expect(t.state.target).toBe("1");
    expect(words(t)).toBe("Game resumed at x1.");
    store.frame("100");
    expect(t.state.target).toBe("100");
    store.speed({ reason: "player", target: "max", until: "2027-02-01T00:00:00Z" });
    expect(words(t)).toBe("Running until the end of the month.");
    store.speed({ reason: "player", target: "10" });
    expect(words(t)).toBeNull();
  });

  // @test-link [[rule_held_speeds_shown_held]]
  it("drops to x1 naming the alert, keeps the drop line while held, words its acknowledgement", () => {
    const store = fakeStore();
    const t = new SpeedTracker(store);
    store.speed({ reason: "player", target: "100" });
    store.speed({ reason: "alert", target: "1", held_by: ["app-nodata"] });
    expect(t.state.held).toEqual(["app-nodata"]);
    expect(words(t)).toBe("‖ Dropped to x1: alert app-nodata fired.");
    // A second alert at x1 keeps the drop line.
    store.speed({ reason: "alert", target: "1", held_by: ["app-nodata", "db-nodata"] });
    expect(words(t)).toBe("‖ Dropped to x1: alert app-nodata fired.");
    // One hold ends: the other still holds, the drop line stays.
    store.alert("app-nodata", "acknowledged");
    expect(t.state.held).toEqual(["db-nodata"]);
    expect(words(t)).toBe("‖ Dropped to x1: alert app-nodata fired.");
    // The last: the alert message comes first, then alert_released.
    store.alert("db-nodata", "acknowledged");
    expect(t.state.held).toEqual([]);
    expect(words(t)).toBe("Released: alert db-nodata acknowledged. Choose a speed.");
    store.speed({ reason: "alert_released", target: "1", held_by: [] });
    expect(words(t)).toBe("Released: alert db-nodata acknowledged. Choose a speed.");
  });

  it("words a release whose speed message came before its alert message", () => {
    const store = fakeStore();
    const t = new SpeedTracker(store);
    store.speed({ reason: "alert", target: "1", held_by: ["low"] });
    expect(words(t)).toBe("‖ Held at x1 by alert low.");
    store.speed({ reason: "alert_released", target: "1", held_by: [] });
    expect(t.state.held).toEqual([]);
    store.alert("low", "deleted");
    expect(words(t)).toBe("Released: rule low deleted. Choose a speed.");
  });

  it("says when a hold ended by the alert resolving", () => {
    const store = fakeStore();
    const t = new SpeedTracker(store);
    store.alert("app-nodata", "firing", "2027-01-04T03:00:00Z");
    store.speed({ reason: "alert", target: "1", held_by: ["app-nodata"] });
    store.alert("app-nodata", "resolved", "2027-01-04T03:25:00Z");
    expect(words(t)).toBe(
      "x1 since alert app-nodata fired at 03:00:00 UTC. It resolved at 03:25:00 UTC.",
    );
  });

  // @test-link [[rule_held_speeds_shown_held]]
  it("names several holding alerts, three or more with a count", () => {
    const store = fakeStore();
    const t = new SpeedTracker(store);
    store.read({ held_by: ["a", "b"] });
    expect(words(t)).toBe("‖ Held at x1 by alerts a and b.");
    store.read({ held_by: ["a", "b", "c"] });
    expect(words(t)).toBe("‖ Held at x1 by alerts a, b and 1 more.");
  });

  it("names the bound run until reached, or says it knew none", () => {
    const store = fakeStore();
    const t = new SpeedTracker(store);
    store.speed({ reason: "until_reached", target: "1" });
    expect(words(t)).toBe("Run until reached its bound. Back at x1.");
    store.speed({ reason: "player", target: "max", until: "2027-01-19T09:00:00Z" });
    expect(words(t)).toBe("Running until Tue 2027-01-19 · 09:00:00 UTC.");
    store.speed({ reason: "until_reached", target: "1", until: null });
    expect(words(t)).toBe("Run until reached Tue 2027-01-19 · 09:00:00 UTC. Back at x1.");
  });

  it("writes no line for a leave, an end or a reason it does not know", () => {
    const store = fakeStore();
    const t = new SpeedTracker(store);
    for (const reason of ["leave", "lease_expired", "shutdown", "ended", "new"] as const) {
      store.speed({ reason: "join" });
      store.speed({ reason: reason as SpeedMessage["reason"] });
      expect(words(t)).toBeNull();
    }
  });

  it("opens on a game running until a bound with the line a watcher reads", () => {
    const store = fakeStore();
    const t = new SpeedTracker(store);
    store.read({ until: "2027-01-19T09:00:00Z" });
    expect(words(t)).toBe("Running until Tue 2027-01-19 · 09:00:00 UTC.");
  });
});

describe("the end of the month", () => {
  it("is month-end, or an instant at the end of the game's current month", () => {
    expect(isMonthEnd("month-end", NOW)).toBe(true);
    expect(isMonthEnd("2027-02-01T00:00:00Z", NOW)).toBe(true);
    expect(isMonthEnd("2027-01-19T09:00:00Z", NOW)).toBe(false);
  });
});
