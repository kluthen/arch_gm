// The briefing's in-game drawer (screens/briefing, In-game Drawer) and the
// pages' Server unreachable schedule (flows/connection, Server Unreachable).
// @test-link [[rule_ui_reads_player_view_only]]
// @test-link [[rule_ui_shows_connection_loss]]
import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { State } from "../src/api/types.gen";
import BriefingDrawer from "../src/components/BriefingDrawer.vue";
import { ServerWatch } from "../src/unreachable";
import BriefingView from "../src/views/BriefingView.vue";

const state = {
  api: 1,
  start: "2027-01-04T00:00:00Z",
  end: "2027-02-15T00:00:00Z",
  status: "running",
  scenario: {
    id: "first-server",
    title: "Ten customers, one server",
    briefing: "Acme sells *widgets*.\nIt has one server.\n\n\nKeep its customers.",
    currency: "USD",
  },
  objectives: [
    { index: 0, kind: "survive", params: {}, status: "pending" },
    { index: 1, kind: "keep_cash_above", params: { amount: "100.00" }, status: "pending" },
  ],
} as unknown as State;

afterEach(() => {
  document.body.innerHTML = "";
});

describe("the briefing drawer", () => {
  it("shows the game's scenario as the page does, the text as plain paragraphs", () => {
    const drawer = mount(BriefingDrawer, { props: { game: state, running: true } });
    expect(drawer.attributes()).toMatchObject({ role: "dialog", "aria-modal": "false" });
    expect(drawer.find("h3").text()).toBe("Ten customers, one server");
    expect(drawer.find(".data").text().replace(/\s+/g, " ")).toBe(
      "Mon 2027-01-04 → to Mon 2027-02-15",
    );
    expect(drawer.findAll(".prose p").map((p) => p.text())).toEqual([
      "Acme sells *widgets*.\nIt has one server.",
      "Keep its customers.",
    ]);
    expect(drawer.findAll("ol li").map((li) => li.text())).toEqual([
      "Survive to the end without going bankrupt",
      "Keep cash above $100.00",
    ]);
    expect(drawer.text()).toContain("The game keeps running while you read.");
  });

  it("hides the running note unless the game runs, and shows skeletons until read", () => {
    expect(mount(BriefingDrawer, { props: { game: state, running: false } }).text()).not.toContain(
      "keeps running",
    );
    const loading = mount(BriefingDrawer, { props: { game: null, running: true } });
    expect(loading.findAll(".skeleton").length).toBeGreaterThan(0);
    expect(loading.text()).not.toContain("keeps running");
  });

  it("takes focus on its heading, and Close and Escape close it", async () => {
    const drawer = mount(BriefingDrawer, {
      props: { game: state, running: true },
      attachTo: document.body,
    });
    expect(document.activeElement).toBe(drawer.find("h2").element);
    const close = drawer.get("button[aria-label='Close the briefing']");
    await close.trigger("click");
    await drawer.trigger("keydown", { key: "Escape" });
    expect(drawer.emitted("close")).toHaveLength(2);
    drawer.unmount();
  });
});

describe("the pages' Server unreachable", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it("tries on the connection flow's schedule until the server answers", async () => {
    vi.useFakeTimers();
    let answers = false;
    const attempt = vi.fn(async () => answers);
    const back = vi.fn();
    const watch = new ServerWatch(attempt, back);
    watch.lost();
    expect(watch.state).toMatchObject({ down: true, secondsLeft: 1 });
    await vi.advanceTimersByTimeAsync(1000);
    expect(attempt).toHaveBeenCalledTimes(1);
    expect(watch.state.secondsLeft).toBe(2);
    await vi.advanceTimersByTimeAsync(2000);
    expect(attempt).toHaveBeenCalledTimes(2);
    expect(watch.state.secondsLeft).toBe(4);
    await vi.advanceTimersByTimeAsync(1000);
    expect(watch.state.secondsLeft).toBe(3);
    // Retry now: at once, and the countdown restarts at the same step.
    watch.retryNow();
    await vi.advanceTimersByTimeAsync(0);
    expect(attempt).toHaveBeenCalledTimes(3);
    expect(watch.state.secondsLeft).toBe(4);
    answers = true;
    await vi.advanceTimersByTimeAsync(4000);
    expect(watch.state.down).toBe(false);
    expect(back).toHaveBeenCalledOnce();
    await vi.advanceTimersByTimeAsync(30_000);
    expect(attempt).toHaveBeenCalledTimes(4);
  });
});

// A start refused because the scenario has gone: the page turns to Scenario
// not found, the start error's words opening it, apart from what follows
// (screens/briefing, States: Create refused, Scenario gone or broken).
describe("the briefing page's start, the scenario gone", () => {
  const scenario = {
    id: "first-server",
    title: "Ten customers, one server",
    start: "2027-01-04T00:00:00Z",
    end: "2027-02-15T00:00:00Z",
    currency: "USD",
    briefing: "First paragraph.",
    objectives: [],
  };
  const json = (body: unknown, status = 200) =>
    new Response(JSON.stringify(body), {
      status,
      headers: { "Content-Type": "application/json" },
    });

  afterEach(() => vi.unstubAllGlobals());

  it("opens Scenario not found with the start error's words, a space before the rest", async () => {
    let listed = [scenario];
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string, init?: RequestInit) => {
        if (path === "/v1/scenarios") return json({ api: 1, scenarios: listed });
        if (path === "/v1/games" && init?.method === "POST") {
          listed = [];
          return json(
            { api: 1, code: "invalid_params", path: "scenario", message: "no such scenario" },
            400,
          );
        }
        return json({ api: 1, games: [] });
      }),
    );
    const w = mount(BriefingView, { props: { scenario: "first-server" }, attachTo: document.body });
    await flushPromises();
    await w.get("button.btn-primary").trigger("click");
    await flushPromises();
    expect(w.get(".empty-state").element.textContent).toBe(
      "This scenario is no longer on the server. No scenario first-server here. It may have been removed, or it no longer loads.",
    );
  });
});
