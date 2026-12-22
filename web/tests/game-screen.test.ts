// The game screen's mode (specification_game_screen_modes) and the top
// bar's controls by mode (screens/game, Controls by Mode), the speed
// control's held options, sending and refusals (flows/control-speed);
// v0.4's slots: the Suppliers button and View menu item, the rail's first
// tab as Box or Site, and the hardware notices' links.
// @test-link [[specification_game_screen_modes]]
import { flushPromises, mount } from "@vue/test-utils";
import { computed, defineComponent, h, ref } from "vue";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { State } from "../src/api/types.gen";
import AlertStrip from "../src/components/AlertStrip.vue";
import Clock from "../src/components/Clock.vue";
import SpeedControl from "../src/components/SpeedControl.vue";
import TopBar from "../src/components/TopBar.vue";
import { alertsTabState } from "../src/alertsTab";
import { ApiError } from "../src/api/client";
import NoticesStrip from "../src/components/NoticesStrip.vue";
import GameRail from "../src/components/Rail.vue";
import AlertsTab from "../src/components/rail/AlertsTab.vue";
import RuleForm from "../src/components/RuleForm.vue";
import {
  gameMode,
  gameScreenKey,
  tryAgainWait,
  type GameScreen,
  type ModeInputs,
} from "../src/gameScreen";
import { SpeedTracker } from "../src/speed";
import {
  GameStore,
  type GameModel,
  type NoticeRow,
  type Part,
  type StoreListener,
} from "../src/stores/game";
import { uiHardware, uiHardwareBoxes } from "./ui-hardware";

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
});

describe("a failed part's Try again", () => {
  it("waits only while a connection is on its way, saying which", () => {
    expect(tryAgainWait(inputs({ connection: "connecting" }))).toBe("Connecting…");
    expect(tryAgainWait(inputs({ connection: "reconnecting" }))).toBe("Reconnecting…");
    expect(tryAgainWait(inputs({ connection: "unreachable" }))).toBe("Reconnecting…");
    expect(tryAgainWait(inputs({ lease: "L", connection: "unreachable" }))).toBe("Reconnecting…");
  });

  it("reads when connected, in Game left, and in an ended game whatever the connection", () => {
    expect(tryAgainWait(inputs({ connection: "connected" }))).toBeNull();
    expect(tryAgainWait(inputs({ connection: "left" }))).toBeNull();
    expect(tryAgainWait(inputs({ connection: "ended" }))).toBeNull();
    expect(tryAgainWait(inputs({ status: "ended", connection: "reconnecting" }))).toBeNull();
    expect(tryAgainWait(inputs({ status: "ended", connection: "connecting" }))).toBeNull();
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
    wait: computed(() => tryAgainWait(model)),
    stale: ref(false),
    speed,
    drawer: ref(null),
    showTab: (r) => shown.push(r),
    toggleDrawer: () => {},
    suppliers: ref({ at: "top" as const }),
    openSuppliers: () => {},
    leave: vi.fn(async () => {}),
  };
  return { screen, speed, model, shown, read };
}

function mountIn(component: object, screen: GameScreen, props: Record<string, unknown> = {}) {
  const Host = defineComponent({ render: () => h(component, props) });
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
  // @test-link [[rule_watching_is_read_only]]
  it("is absent while watching, its readout and reason staying", () => {
    const { screen, speed } = screenFor({ lease: null });
    speed.joined();
    const w = mountIn(SpeedControl, screen);
    expect(w.find(".seg-control").exists()).toBe(false);
    expect(w.find(".speed-readout").text()).toContain("target x1");
    expect(w.find(".speed-reason").text()).toBe("Game resumed at x1.");
  });

  // @test-link [[rule_held_speeds_shown_held]]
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

  // @test-link [[rule_ui_shows_refusals_in_words]]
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
  // @test-link [[rule_leave_is_the_only_stop]]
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

describe("v0.4's slots", () => {
  const hardwareState = { ...state, ...uiHardware, boxes: uiHardwareBoxes } as unknown as State;

  // @test-link [[specification_ui_v04_screen_slots]]
  it("has no Suppliers button nor View menu item in a game whose view gives no supplier", async () => {
    for (const s of [state, { ...hardwareState, suppliers: [] } as State]) {
      const w = mountIn(TopBar, screenFor({ lease: "L", state: s }).screen);
      expect(w.findAll("button").some((b) => b.text() === "Suppliers")).toBe(false);
      await w
        .findAll("button")
        .find((b) => b.text() === "View")!
        .trigger("click");
      await flushPromises();
      const items = [...document.querySelectorAll("[role^=menuitem]")].map((i) =>
        i.textContent?.trim(),
      );
      expect(items).toEqual(["Terms", "Projection display"]);
      w.unmount();
    }
  });

  // @test-link [[specification_ui_v04_screen_slots]]
  it("shows Suppliers in every mode while the view gives a supplier, toggling its drawer", async () => {
    for (const over of [
      { lease: "L" },
      { lease: null },
      { lease: null, status: "ended" },
    ] as const) {
      const { screen } = screenFor({ ...over, state: hardwareState });
      const toggle = vi.fn();
      const w = mountIn(TopBar, { ...screen, toggleDrawer: toggle } as GameScreen);
      const button = w.findAll("button").find((b) => b.text() === "Suppliers");
      expect(button?.attributes("aria-controls"), JSON.stringify(over)).toBe("drawer-suppliers");
      expect(button?.attributes("aria-expanded")).toBe("false");
      await button!.trigger("click");
      expect(toggle).toHaveBeenCalledWith("suppliers", button!.element);
      await w
        .findAll("button")
        .find((b) => b.text() === "View")!
        .trigger("click");
      await flushPromises();
      const items = [...document.querySelectorAll("[role^=menuitem]")].map((i) =>
        i.textContent?.trim(),
      );
      expect(items).toEqual(["Suppliers", "Terms", "Projection display"]);
      w.unmount();
      document.body.innerHTML = "";
    }
  });

  // @test-link [[specification_ui_v04_screen_slots]]
  // @test-link [[ui_game_screen_regions]]
  it("labels the first tab Site and shows the Site tab while a site is selected, Box otherwise", async () => {
    // The rail's figures read the state's business block.
    const railState = {
      ...hardwareState,
      customers: 10,
      mrr: "490.00",
      cash: "800.00",
      costs: { overdraft: "0.00", total_per_month: "80.00" },
      offers: [],
    } as unknown as State;
    const { screen, model } = screenFor({ state: railState });
    const w = mountIn(GameRail, screen, { request: { tab: "box" }, stale: false });
    const first = () => w.find('[role="tab"][data-tab="box"]');
    expect(first().text()).toBe("Box");
    screen.store.selectSite("office");
    await flushPromises();
    expect(first().text()).toBe("Site");
    expect(w.find('[data-panel="site"]').attributes("data-site")).toBe("office");
    expect(w.find('[data-panel="site"] h2').text()).toBe("The office");
    // Deselecting leaves the first tab shown, labelled Box, with its empty state.
    screen.store.selectBox(null);
    await flushPromises();
    expect(first().text()).toBe("Box");
    expect(w.find('[data-panel="site"]').exists()).toBe(false);
    expect(model.selectedSite).toBeNull();
  });

  // @test-link [[specification_ui_notice_wording]]
  it("links a hardware notice to its site, its box or its repair ticket", async () => {
    const row = (kind: string, fields: Record<string, string>, tick: number) =>
      ({
        n: tick,
        tick,
        time: "2027-01-04T00:30:00Z",
        kind,
        severity: "info",
        text: kind,
        fields: Object.entries(fields).map(([name, value]) => ({ name, value })),
      }) as unknown as NoticeRow;
    const { screen, shown } = screenFor({
      state: hardwareState,
      notices: [
        row("arrived_on_site", { site: "office" }, 1),
        row("rebuild_finished", { box: "app" }, 2),
        row(
          "ticket_opened",
          {
            ticket: "ticket-1",
            supplier: "isp:isp-pro",
            supplier_kind: "isp",
            supplier_label: "Pro internet line",
            part: "line1",
            part_label: "Internet line line1 at The office",
            status: "open",
          },
          3,
        ),
        row("action_failed", { kind: "rebuild_array", target: "app", reason: "unreachable" }, 4),
      ],
      parts: { ...screenFor({}).model.parts, notices: { status: "loaded" } },
    });
    const open = vi.fn();
    const w = mountIn(NoticesStrip, { ...screen, openSuppliers: open } as GameScreen);
    const link = (name: string) =>
      w.findAll("button.link").find((b) => b.attributes("aria-label") === name);
    const site = link("Open site: The office");
    expect(site?.text()).toBe("Open site");
    await site!.trigger("click");
    expect(screen.model).toMatchObject({ selectedSite: "office", selectedBox: null });
    const box = link("Open box: App server");
    expect(box?.text()).toBe("Open box");
    await box!.trigger("click");
    expect(screen.model).toMatchObject({ selectedSite: null, selectedBox: "app" });
    expect(shown).toEqual([
      { tab: "box", site: "office" },
      { tab: "box", box: "app" },
    ]);
    const suppliers = link("Open in Suppliers: repair ticket on Internet line line1 at The office");
    expect(suppliers?.text()).toBe("Open in Suppliers");
    await suppliers!.trigger("click");
    expect(open).toHaveBeenCalledWith({ at: "ticket", ticket: "ticket-1" }, suppliers!.element);
    // "Could not reach" is the row's one term.
    const unreachable = w.find('[data-kind="action_failed"] .notice-text');
    expect(unreachable.text()).toContain("Could not reach App server.");
    expect(unreachable.find(".term").text()).toBe("Could not reach");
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

  // ux D142: the name says the hidden local times; the tip is for sight only.
  it("names the +n button by its text then the hidden local times, read once", async () => {
    const segments = [
      { id: "bakeries", label: "Bakeries", utc_offset: "+01:00", customers: 10 },
      { id: "florists", label: "Florists", utc_offset: "-05:00", customers: 4 },
      { id: "grocers", label: "Grocers", utc_offset: "+09:00", customers: 6 },
    ];
    const { screen } = screenFor({ state: { ...state, segments } as State });
    const w = mountIn(Clock, screen);
    const more = w.find(".clock-sub button");
    expect(more.attributes("aria-label")).toMatch(/^\+1, other segments' local times: Grocers /);
    expect(more.attributes("aria-describedby")).toBeUndefined();
    // No hidden description in the clock: the list is in the name alone.
    expect(w.text()).not.toContain("Grocers");
    await more.trigger("focusin");
    const tip = document.querySelector(".tip");
    expect(tip?.getAttribute("aria-hidden")).toBe("true");
    expect(tip?.textContent).toContain("Grocers");
    await more.trigger("focusout");
  });
});

// A failed part's Try again by status (screens/game, A Failed Part's Try
// Again): disabled with its hint while a connection is on its way, enabled
// with none, reading the part, when connected, in Game left and once ended.
describe("a failed part's Try again in the notices strip and the Alerts tab", () => {
  const failed = () => ({
    status: "failed" as const,
    error: new ApiError(500, "internal_error", "boom"),
  });
  const AlertsHost = defineComponent({
    render: () => h(AlertsTab, { request: { tab: "alerts" } }),
  });

  /** The failed part's Try again, its hint as described, and whether a press reads. */
  async function tryAgain(
    w: ReturnType<typeof mountIn>,
    store: GameStore,
    part: Part,
    where: string,
  ) {
    const reread = vi.spyOn(store, "reread").mockImplementation(() => {});
    const button = w.get(`${where} .load-error button`);
    const describedBy = button.attributes("aria-describedby");
    const hint = describedBy === undefined ? null : document.getElementById(describedBy);
    await button.trigger("click");
    return {
      disabled: button.attributes("aria-disabled") === "true",
      hint:
        hint === null
          ? null
          : { text: hint.textContent, fieldHint: hint.classList.contains("field-hint") },
      hints: w.findAll(`${where} .field-hint`).length,
      read: reread.mock.calls.some(([p]) => p === part),
    };
  }

  const waiting = [
    ["connecting", "Connecting…"],
    ["reconnecting", "Reconnecting…"],
    ["unreachable", "Reconnecting…"],
  ] as const;
  const reading = [
    [{ connection: "connected" }],
    [{ connection: "left" }],
    [{ connection: "ended", status: "ended" }],
    [{ connection: "reconnecting", status: "ended" }],
  ] as const;

  it.each(waiting)("the notices strip waits while %s, saying %s", async (connection, words) => {
    const { screen, model } = screenFor({ connection });
    model.parts.notices = failed();
    const w = mountIn(NoticesStrip, screen);
    await flushPromises();
    const got = await tryAgain(w, screen.store, "notices", "");
    expect(got).toEqual({
      disabled: true,
      hint: { text: words, fieldHint: true },
      hints: 1,
      read: false,
    });
    // The hint is the last of the part's .load-error.
    expect(w.get(".load-error").element.lastElementChild?.textContent).toBe(words);
  });

  it.each(reading)("the notices strip reads with no hint: %o", async (over) => {
    const { screen, model } = screenFor(over);
    model.parts.notices = failed();
    const w = mountIn(NoticesStrip, screen);
    await flushPromises();
    const got = await tryAgain(w, screen.store, "notices", "");
    expect(got).toEqual({ disabled: false, hint: null, hints: 0, read: true });
  });

  it.each(waiting)(
    "the rules wait while %s, saying %s under the heading",
    async (connection, words) => {
      const { screen, model } = screenFor({ connection });
      model.parts.alerts = failed();
      const w = mountIn(AlertsHost, screen);
      await flushPromises();
      const got = await tryAgain(w, screen.store, "alerts", '[data-view="rules"]');
      expect(got).toEqual({
        disabled: true,
        hint: { text: words, fieldHint: true },
        hints: 1,
        read: false,
      });
    },
  );

  it.each(reading)("the rules and the log read with no hint: %o", async (over) => {
    for (const view of ["rules", "log"] as const) {
      const { screen, model } = screenFor(over);
      model.parts.alerts = view === "rules" ? failed() : { status: "loaded" };
      if (view === "log") model.alerts = { api: 1, tick: 60, limit: 32, alerts: [] };
      model.parts.alertLog = failed();
      alertsTabState(screen.store).view = view;
      const w = mountIn(AlertsHost, screen);
      await flushPromises();
      const part = view === "rules" ? "alerts" : "alertLog";
      const got = await tryAgain(w, screen.store, part, `[data-view="${view}"]`);
      expect(got, view).toEqual({ disabled: false, hint: null, hints: 0, read: true });
      w.unmount();
    }
  });

  it.each(waiting)("the log waits while %s, saying %s", async (connection, words) => {
    const { screen, model } = screenFor({ connection });
    model.parts.alertLog = failed();
    alertsTabState(screen.store).view = "log";
    const w = mountIn(AlertsHost, screen);
    await flushPromises();
    const got = await tryAgain(w, screen.store, "alertLog", '[data-view="log"]');
    expect(got).toEqual({
      disabled: true,
      hint: { text: words, fieldHint: true },
      hints: 1,
      read: false,
    });
  });
});

// A rule's condition in words, then its raw condition, apart
// (screens/alert-rules, Rule List: Condition line; screens/game, Alert
// Strip: Condition).
describe("a rule's condition", () => {
  const rule = {
    rule: "low",
    condition: "cash<100.00",
    state: "firing" as const,
    observable: "cash",
    op: "<" as const,
    value: "100.00",
    acknowledged: false,
    observed: "80.00",
    since: "2027-01-04T00:00:30Z",
  };

  it("reads its words and its raw form apart, in the rules list and the strip", async () => {
    const { screen, model } = screenFor({});
    model.alerts = { api: 1, tick: 60, limit: 32, alerts: [rule] };
    model.parts.alerts = { status: "loaded" };
    const tab = mountIn(
      defineComponent({ render: () => h(AlertsTab, { request: { tab: "alerts" } }) }),
      screen,
    );
    await flushPromises();
    expect(tab.get('[data-part="condition"]').element.textContent).toBe(
      "Cash is below $100.00 cash<100.00",
    );
    tab.unmount();
    const strip = mountIn(AlertStrip, screen);
    expect(strip.get(".alert-row-condition").element.textContent).toBe(
      "Cash is below $100.00 (cash<100.00)",
    );
  });
});

// The new rule form's now line carries its unit, a count worded per the
// Formats (screens/alert-rules, New Rule Form: Preview; ux D143).
describe("the new rule form's now line", () => {
  const segments = [
    { id: "bakeries", label: "Bakeries", utc_offset: "+01:00", customers: 10 },
    {
      id: "firms",
      label: "Accounting firms",
      kind: "contract",
      utc_offset: "+10:00",
      customers: 1,
    },
  ];

  async function nowFor(observable: string, over: Partial<State> = {}) {
    const { screen } = screenFor({
      state: { ...state, segments, customers: 11, ...over } as State,
    });
    alertsTabState(screen.store).draft.observable = observable;
    const w = mountIn(
      defineComponent({
        render: () => h(RuleForm, { limit: 32, reconnecting: false, hintId: "hint" }),
      }),
      screen,
    );
    await flushPromises();
    const lines = w.findAll('[data-part="preview"] p');
    const text = lines[lines.length - 1]?.text();
    w.unmount();
    return text;
  }

  it("words customers and accounts as counts", async () => {
    expect(await nowFor("customers")).toBe("Now: 11 customers");
    expect(await nowFor("bakeries.customers")).toBe("Now: 10 customers");
    expect(await nowFor("firms.customers")).toBe("Now: 1 account");
    expect(await nowFor("customers", { customers: 1 })).toBe("Now: 1 customer");
  });
});

// The alert strip and the held explanation (screens/game, Alert Strip;
// screens/alert-rules, States: Lost request).
describe("an Acknowledge that gets no answer, in the strip and the held explanation", () => {
  const firingRule = (rule: string, since = "2027-01-04T00:00:30Z") => ({
    rule,
    condition: "cash<100.00",
    state: "firing" as const,
    observable: "cash",
    op: "<" as const,
    value: "100.00",
    acknowledged: false,
    observed: "80.00",
    since,
  });
  const notify = (store: GameStore, event: object) =>
    (store as unknown as { notify(e: object): void }).notify(event);

  function lostScreen() {
    const fetch = vi.fn(async () => {
      throw new TypeError("Failed to fetch");
    });
    vi.stubGlobal("fetch", fetch);
    const made = screenFor({ lease: "L" });
    made.model.alerts = { api: 1, tick: 60, limit: 32, alerts: [firingRule("low")] };
    made.model.state = { ...state, held_by: ["low"] };
    return { ...made, fetch };
  }

  it("says the strip's was not sent once the rules are read again and it did not happen", async () => {
    const { screen, model } = lostScreen();
    const w = mountIn(AlertStrip, screen);
    await w.get('[aria-label="Acknowledge low"]').trigger("click");
    await flushPromises();
    expect(w.get('[aria-label="Acknowledge low"]').attributes("aria-busy")).toBeUndefined();
    expect(w.find(".field-error").exists()).toBe(false);
    // The reconnection reads the rules: still firing, unacknowledged.
    model.connection = "connected";
    notify(screen.store, { read: "alerts" });
    await flushPromises();
    expect(w.get('[data-rule="low"] .field-error').text()).toBe(
      "Not sent: the connection dropped. Try again.",
    );
  });

  it("says nothing in the strip when the read finds it happened", async () => {
    const { screen, model } = lostScreen();
    model.alerts!.alerts.push(firingRule("other"));
    const w = mountIn(AlertStrip, screen);
    await w.get('[aria-label="Acknowledge low"]').trigger("click");
    await flushPromises();
    model.alerts!.alerts[0]!.acknowledged = true;
    model.alerts!.alerts[0]!.state = "acknowledged";
    notify(screen.store, { read: "alerts" });
    await flushPromises();
    expect(w.find(".field-error").exists()).toBe(false);
  });

  it("says the held explanation's was not sent once the rules are read again", async () => {
    const { screen, model, speed, read } = lostScreen();
    speed.joined();
    read("state");
    const w = mountIn(SpeedControl, screen);
    await flushPromises();
    await w.get('[data-speed="10"]').trigger("click");
    await flushPromises();
    const popover = () => document.body.querySelector('[role="dialog"]')!;
    const ack = popover().querySelector<HTMLButtonElement>('[data-rule="low"] button')!;
    ack.click();
    await flushPromises();
    expect(popover().querySelector(".field-error")).toBeNull();
    model.connection = "connected";
    notify(screen.store, { read: "alerts" });
    await flushPromises();
    expect(popover().querySelector('[data-rule="low"] .field-error')?.textContent?.trim()).toBe(
      "Not sent: the connection dropped. Try again.",
    );
  });
});

describe("the alert strip's attention", () => {
  afterEach(() => document.documentElement.style.removeProperty("--alert-rows-max"));

  it("gives a row counted in +n more firing no attention, even once it comes into view", async () => {
    document.documentElement.style.setProperty("--alert-rows-max", "2");
    const { screen, model } = screenFor({ lease: "L" });
    model.alerts = { api: 1, tick: 60, limit: 32, alerts: [] };
    const w = mountIn(AlertStrip, screen);
    const fire = (rule: string, since: string) => {
      model.alerts!.alerts.push({
        rule,
        condition: "cash<100.00",
        state: "firing",
        observable: "cash",
        op: "<",
        value: "100.00",
        acknowledged: false,
        observed: "80.00",
        since,
      });
      (screen.store as unknown as { notify(e: object): void }).notify({
        message: { type: "alert", rule, state: "firing", tick: 60, condition: "cash<100.00" },
        time: since,
      });
    };
    // Three fire live, the oldest last in the order: it is counted in +1 more.
    fire("c", "2027-01-04T00:00:10Z");
    fire("b", "2027-01-04T00:00:20Z");
    fire("a", "2027-01-04T00:00:30Z");
    await flushPromises();
    expect(w.findAll(".alert-row").map((r) => r.attributes("data-rule"))).toEqual(["a", "b"]);
    expect(w.get(".alert-more").text()).toBe("+1 more firing");
    for (const r of w.findAll(".alert-row")) expect(r.attributes("data-new")).toBe("true");
    // a is acknowledged: c comes into view, steady.
    model.alerts!.alerts.find((r) => r.rule === "a")!.state = "acknowledged";
    await flushPromises();
    const rows = w.findAll(".alert-row");
    expect(rows.map((r) => r.attributes("data-rule"))).toEqual(["b", "c"]);
    expect(rows[1]!.attributes("data-new")).toBeUndefined();
  });
});
