// The game screen's mode (specification_game_screen_modes) and the top
// bar's controls by mode (screens/game, Controls by Mode), the speed
// control's held options, sending and refusals (flows/control-speed).
// @test-link [[specification_game_screen_modes]]
// @test-link [[rule_watching_is_read_only]]
// @test-link [[rule_held_speeds_shown_held]]
// @test-link [[rule_ui_shows_refusals_in_words]]
// @test-link [[rule_leave_is_the_only_stop]]
import { flushPromises, mount } from "@vue/test-utils";
import { computed, defineComponent, h, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { State } from "../src/api/types.gen";
import Clock from "../src/components/Clock.vue";
import SpeedControl from "../src/components/SpeedControl.vue";
import TopBar from "../src/components/TopBar.vue";
import {
  chartWaits,
  connectionLive,
  gameMode,
  gameScreenKey,
  type GameScreen,
  type ModeInputs,
} from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import { GameStore, type GameModel, type Part, type StoreListener } from "../src/stores/game";

const state = {
  api: 1,
  view: "player",
  tick: 60,
  time: "2027-01-04T00:01:00Z",
  start: "2027-01-04T00:00:00Z",
  end: "2027-02-15T00:00:00Z",
  status: "running",
  until: null,
  held_by: [],
  scenario: {
    id: "first-server",
    title: "Ten customers, one server",
    briefing: "",
    currency: "USD",
  },
  objectives: [],
  boxes: [],
  lines: [],
  segments: [{ id: "bakeries", label: "Bakeries", utc_offset: "+01:00", customers: 10 }],
} as unknown as State;

const inputs = (over: Partial<ModeInputs>): ModeInputs => ({
  status: "running",
  connection: "connected",
  lease: null,
  state,
  ...over,
});

describe("the mode", () => {
  it("is playing only with an accepted lease, a live connection and the state read", () => {
    expect(gameMode(inputs({ lease: "L" }))).toBe("playing");
    expect(gameMode(inputs({ lease: "L", state: null }))).toBe("watching");
    expect(gameMode(inputs({ lease: "L", connection: "connecting" }))).toBe("watching");
  });

  it("is reconnecting while this tab holds the lease and the connection is down", () => {
    expect(gameMode(inputs({ lease: "L", connection: "reconnecting" }))).toBe("reconnecting");
    expect(gameMode(inputs({ lease: "L", connection: "unreachable" }))).toBe("reconnecting");
    expect(gameMode(inputs({ connection: "reconnecting" }))).toBe("watching");
  });

  it("is ended once the game's status is ended, lease or not", () => {
    expect(gameMode(inputs({ status: "ended", lease: "L" }))).toBe("ended");
    expect(gameMode(inputs({ connection: "ended" }))).toBe("ended");
    expect(gameMode(inputs({ state: { ...state, status: "ended" } }))).toBe("ended");
  });

  it("is watching in every other case: another client, waiting, left, loading", () => {
    expect(gameMode(inputs({}))).toBe("watching");
    expect(gameMode(inputs({ status: "stopped" }))).toBe("watching");
    expect(gameMode(inputs({ connection: "left" }))).toBe("watching");
    expect(gameMode(inputs({ state: null, connection: "connecting", status: null }))).toBe(
      "watching",
    );
  });

  it("says the connection is live only while connected", () => {
    expect(connectionLive({ connection: "connected" })).toBe(true);
    expect(connectionLive({ connection: "reconnecting" })).toBe(false);
    expect(connectionLive({ connection: "unreachable" })).toBe(false);
  });

  it("has a chart wait while the connection is not live, unless the game has ended", () => {
    expect(chartWaits("watching", true)).toBe(false);
    expect(chartWaits("watching", false)).toBe(true);
    expect(chartWaits("reconnecting", false)).toBe(true);
    expect(chartWaits("ended", false)).toBe(false);
  });
});

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

/** A screen around a store that is never started: the test sets its model. */
function screenFor(over: Partial<GameModel>) {
  const store = new GameStore("first-server-1", { lease: () => null });
  Object.assign(store.model, { state, status: "running", connection: "connected" }, over);
  // The tracker hears the reads the test says the store made.
  let listener: StoreListener = {};
  const speed = new SpeedTracker({
    model: store.model,
    listen: (l) => {
      listener = l;
      return () => {};
    },
  });
  const read = (part: Part) => listener.read?.(part);
  const model = store.model;
  const shown: unknown[] = [];
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    live: computed(() => connectionLive(model)),
    stale: ref(false),
    speed,
    drawer: ref(null),
    showTab: (r) => shown.push(r),
    toggleDrawer: () => {},
    leave: vi.fn(async () => {}),
  };
  return { screen, speed, model, shown, read };
}

function mountIn(component: object, screen: GameScreen) {
  const Host = defineComponent({ render: () => h(component) });
  return mount(Host, {
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
}

afterEach(() => {
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

describe("the speed control", () => {
  it("is absent while watching, its readout and reason staying", () => {
    const { screen, speed } = screenFor({ lease: null });
    speed.joined();
    const w = mountIn(SpeedControl, screen);
    expect(w.find(".seg-control").exists()).toBe(false);
    expect(w.find(".speed-readout").text()).toContain("target x1");
    expect(w.find(".speed-reason").text()).toBe("Game resumed at x1.");
  });

  it("holds the faster speeds, opening the explanation instead of sending", async () => {
    const fetch = vi.fn(async () => json({}));
    vi.stubGlobal("fetch", fetch);
    const { screen, model, speed, read } = screenFor({ lease: "L" });
    speed.joined();
    model.state = { ...state, held_by: ["low"] };
    model.alerts = {
      api: 1,
      tick: 60,
      limit: 32,
      alerts: [
        {
          rule: "low",
          condition: "cash<100.00",
          state: "firing",
          observable: "cash",
          op: "<",
          value: "100.00",
          acknowledged: false,
          observed: "80.00",
          since: "2027-01-04T00:00:30Z",
        },
      ],
    };
    read("state");
    const w = mountIn(SpeedControl, screen);
    await flushPromises();
    const x10 = w.find('[data-speed="10"]');
    expect(x10.attributes("data-held")).toBe("true");
    expect(x10.attributes("aria-disabled")).toBe("true");
    expect(w.find('[data-speed="1"]').attributes("data-held")).toBeUndefined();
    expect(w.find(".speed-reason").text()).toBe("‖ Held at x1 by alert low.");
    await x10.trigger("click");
    await flushPromises();
    const popover = document.body.querySelector('[role="dialog"]');
    expect(popover?.textContent).toContain("Speed held at x1");
    expect(popover?.querySelector(".popover-row")?.textContent).toContain("fired 00:00:30 UTC");
    expect(fetch).not.toHaveBeenCalled();
  });

  it("sends a speed once, ignores a second activation meanwhile, and never resends a refusal", async () => {
    let answer: (r: Response) => void = () => {};
    const fetch = vi.fn(
      () =>
        new Promise<Response>((done) => {
          answer = done;
        }),
    );
    vi.stubGlobal("fetch", fetch);
    const { screen, speed } = screenFor({ lease: "L" });
    speed.joined();
    const w = mountIn(SpeedControl, screen);
    await w.find('[data-speed="100"]').trigger("click");
    expect(w.find(".seg-control").attributes("aria-busy")).toBe("true");
    expect(w.find('[data-speed="100"]').attributes("data-sending")).toBe("true");
    await w.find('[data-speed="10"]').trigger("click");
    expect(fetch).toHaveBeenCalledTimes(1);
    answer(json({ api: 1, code: "invalid_speed", message: "off the ladder" }, 400));
    await flushPromises();
    expect(w.find(".field-error").text()).toBe(
      "The server did not accept this speed: off the ladder",
    );
    expect(w.find('[data-speed="1"]').attributes("aria-pressed")).toBe("true");
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledTimes(1));
    // Activating the pressed option sends nothing.
    await w.find('[data-speed="1"]').trigger("click");
    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it("keeps its options in place but disabled while reconnecting, saying so", async () => {
    const fetch = vi.fn(async () => json({}));
    vi.stubGlobal("fetch", fetch);
    const { screen, speed } = screenFor({ lease: "L", connection: "reconnecting" });
    speed.joined();
    const w = mountIn(SpeedControl, screen);
    const x10 = w.find('[data-speed="10"]');
    expect(x10.attributes("aria-disabled")).toBe("true");
    const described = document.getElementById(x10.attributes("aria-describedby") ?? "");
    expect(described?.textContent).toBe("Reconnecting…");
    await x10.trigger("click");
    expect(fetch).not.toHaveBeenCalled();
  });
});

describe("the top bar", () => {
  it("offers Leave game only while this tab plays, disabled while reconnecting", async () => {
    for (const [over, leave] of [
      [{ lease: "L" }, "enabled"],
      [{ lease: "L", connection: "reconnecting" }, "disabled"],
      [{ lease: null }, "absent"],
      [{ lease: null, status: "stopped" }, "absent"],
      [{ lease: null, status: "ended" }, "absent"],
    ] as const) {
      const { screen } = screenFor(over);
      const w = mountIn(TopBar, screen);
      const button = w.findAll("button").find((b) => b.text() === "Leave game");
      if (leave === "absent") {
        expect(button, JSON.stringify(over)).toBeUndefined();
      } else {
        expect(button?.attributes("aria-disabled")).toBe(leave === "disabled" ? "true" : undefined);
      }
      // The speed group is gone once the game has ended; its control while watching.
      expect(w.find(".topbar-speed").exists()).toBe(over.status !== "ended");
      expect(w.find(".seg-control").exists()).toBe(leave !== "absent");
      // Terms, Projection and the title stay in every mode.
      expect(w.find(".topbar-title").exists()).toBe(true);
      expect(w.findAll("button").some((b) => b.text() === "Terms")).toBe(true);
      w.unmount();
    }
  });

  it("names the product mark as leaving the game while this tab plays", () => {
    const playing = mountIn(TopBar, screenFor({ lease: "L" }).screen);
    expect(playing.find("a.brand").attributes("aria-label")).toBe(
      "arch_gm, games list. Leaves the game.",
    );
    const watching = mountIn(TopBar, screenFor({ lease: null }).screen);
    expect(watching.find("a.brand").attributes("aria-label")).toBe("arch_gm, games list");
  });

  it("names the title button by title and game id, opening the briefing", async () => {
    const { screen } = screenFor({ lease: null });
    const toggle = vi.fn();
    const w = mountIn(TopBar, { ...screen, toggleDrawer: toggle } as GameScreen);
    const title = w.find(".topbar-title");
    expect(title.find(".visually-hidden").text()).toBe(
      "Ten customers, one server, game first-server-1",
    );
    await title.trigger("click");
    expect(toggle).toHaveBeenCalledWith("briefing", title.element);
  });
});

describe("the clock", () => {
  it("folds the segments past two into a +n button sized to the clock's line", () => {
    const segments = [
      { id: "bakeries", label: "Bakeries", utc_offset: "+01:00", customers: 10 },
      { id: "florists", label: "Florists", utc_offset: "-05:00", customers: 4 },
      { id: "grocers", label: "Grocers", utc_offset: "+09:00", customers: 6 },
    ];
    const { screen } = screenFor({ state: { ...state, segments } as State });
    const w = mountIn(Clock, screen);
    const more = w.find(".clock-sub button");
    expect(more.text()).toBe("+1");
    // ux D94: clock-more keeps the button inside the clock's line; btn-sm would not.
    expect(more.classes()).toContain("clock-more");
    expect(more.classes()).not.toContain("btn-sm");
  });
});
