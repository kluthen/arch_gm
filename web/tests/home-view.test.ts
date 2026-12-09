// Home's games list (screens/home, Games): each game offers what the rules
// allow, and Delete never appears on a game being played.
// @test-link [[user_story_learner_resumes_a_game]]
// @test-link [[rule_watching_is_read_only]]
// @test-link [[rule_tab_holds_its_game_by_lease]]
import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { GameSummary } from "../src/api/client";
import { keepLease } from "../src/api/stream";
import { messages } from "../src/messages";
import { homeStore } from "../src/stores/home";
import HomeView from "../src/views/HomeView.vue";

const game = (id: string, over: Partial<GameSummary>): GameSummary => ({
  id,
  scenario: { id: "first-server", title: "Ten customers, one server" },
  status: "stopped",
  tick: 0,
  time: "2027-01-04T00:00:00Z",
  outcome: null,
  reason: null,
  leased: false,
  created: "2026-12-09T10:00:00.000000000Z",
  ...over,
});

const scenario = {
  id: "first-server",
  title: "Ten customers, one server",
  start: "2027-01-04T00:00:00Z",
  end: "2027-02-15T00:00:00Z",
  currency: "USD",
  briefing: "First paragraph.\n\nSecond.",
  objectives: [
    { index: 0, kind: "survive", params: {} },
    { index: 1, kind: "customer_count", params: { at_least: 8 } },
  ],
};

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

function serve(games: GameSummary[]) {
  const fetch = vi.fn(async (path: string) => {
    if (path === "/v1/games") return json({ api: 1, games });
    if (path === "/v1/scenarios") return json({ api: 1, scenarios: [scenario] });
    if (path.startsWith("/v1/games/")) {
      return json({
        api: 1,
        end: scenario.end,
        scenario: { ...scenario, currency: "USD" },
        objectives: scenario.objectives.map((o) => ({ ...o, status: "met" })),
      });
    }
    return json({ api: 1, code: "invalid_request", message: "no" }, 400);
  });
  vi.stubGlobal("fetch", fetch);
  return fetch;
}

beforeEach(() => {
  sessionStorage.clear();
});
afterEach(() => {
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

async function home(games: GameSummary[]) {
  serve(games);
  const wrapper = mount(HomeView, { attachTo: document.body });
  await flushPromises();
  return wrapper;
}

function row(wrapper: Awaited<ReturnType<typeof home>>, id: string) {
  const tr = wrapper.find(`tr[data-game="${id}"]`);
  return {
    actions: tr.findAll(".cluster > *").map((e) => e.attributes("aria-label")),
    line: tr.find("p.ink-2").text(),
    chip: tr.find(".chip").text(),
  };
}

describe("home's games", () => {
  it("offers each game's actions, and Delete only on a game nobody plays", async () => {
    keepLease("first-server-4", "00ff");
    const wrapper = await home([
      game("first-server-1", { status: "stopped" }),
      game("first-server-2", { status: "running", leased: true }),
      game("first-server-3", { status: "running", leased: false }),
      game("first-server-4", { status: "running", leased: true }),
      game("first-server-5", { status: "ended", outcome: "won", reason: "end" }),
      game("first-server-6", { status: "ended", outcome: "lost", reason: "objective_failed:1" }),
    ]);
    expect(row(wrapper, "first-server-1").actions).toEqual([
      "Resume first-server-1",
      "Delete first-server-1",
    ]);
    expect(row(wrapper, "first-server-2").actions).toEqual(["Watch first-server-2"]);
    expect(row(wrapper, "first-server-3").actions).toEqual(["Watch first-server-3"]);
    expect(row(wrapper, "first-server-4").actions).toEqual(["Return to the game first-server-4"]);
    expect(row(wrapper, "first-server-5").actions).toEqual([
      "Review first-server-5",
      "Delete first-server-5",
    ]);
    for (const tr of wrapper.findAll("tr[data-game]")) {
      if (tr.text().includes("Being played")) {
        expect(tr.find("[data-action='delete']").exists()).toBe(false);
      }
    }
    wrapper.unmount();
  });

  it("words each status, the lease and the outcome", async () => {
    keepLease("first-server-4", "00ff");
    const wrapper = await home([
      game("first-server-1", { status: "stopped" }),
      game("first-server-2", { status: "running", leased: true }),
      game("first-server-3", { status: "running", leased: false }),
      game("first-server-4", { status: "running", leased: true }),
      game("first-server-6", { status: "ended", outcome: "lost", reason: "objective_failed:1" }),
    ]);
    expect(row(wrapper, "first-server-1")).toMatchObject({
      chip: "○ Waiting for its player",
      line: "The clock is stopped. It resumes at x1.",
    });
    expect(row(wrapper, "first-server-2").line).toBe(
      "Being played in a browser. A closed tab frees it within 30 seconds.",
    );
    expect(row(wrapper, "first-server-3").line).toBe(
      "Being played from the command line or by an agent.",
    );
    expect(row(wrapper, "first-server-4").line).toBe(
      "Being played from this tab. Unless you return, it is left within 30 seconds.",
    );
    expect(row(wrapper, "first-server-6")).toMatchObject({
      chip: "◆ Ended · lost",
      line: "Objective 2 failed: At least 8 customers on Mon 2027-02-15.",
    });
    wrapper.unmount();
  });

  it("orders the games being played first, then waiting, then ended", async () => {
    const wrapper = await home([
      game("a-1", { status: "ended", outcome: "won", reason: "end" }),
      game("a-2", { status: "stopped" }),
      game("a-3", { status: "running", leased: false }),
    ]);
    expect(wrapper.findAll("tr[data-game]").map((r) => r.attributes("data-game"))).toEqual([
      "a-3",
      "a-2",
      "a-1",
    ]);
    wrapper.unmount();
  });

  // ux D87: Last game gone.
  it("keeps the section for its message when the last game is deleted, until the next action", async () => {
    let games = [game("first-server-1", { status: "stopped" })];
    let scenariosRead = 0;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string, init?: RequestInit) => {
        if (path === "/v1/games/first-server-1" && init?.method === "DELETE") {
          games = [];
          return json({ api: 1, id: "first-server-1" });
        }
        if (path === "/v1/games") return json({ api: 1, games });
        // The scenarios fail once, so home offers an action that is not a game's.
        if (path === "/v1/scenarios" && scenariosRead++ > 0) {
          return json({ api: 1, scenarios: [scenario] });
        }
        return json({ api: 1, code: "invalid_request", message: "no" }, 400);
      }),
    );
    // The store outlives a mount: forget the scenarios earlier tests read.
    Object.assign(homeStore().model, { scenarios: [], scenariosRead: false });
    const wrapper = mount(HomeView, { attachTo: document.body });
    await flushPromises();
    const section = () => wrapper.find("section[aria-labelledby='home-games']");
    const firstGame = messages.home.firstGame;

    await wrapper.find("[data-action='delete']").trigger("click");
    await wrapper.find("dialog .btn-danger").trigger("click");
    await flushPromises();
    expect(section().exists()).toBe(true);
    expect(section().find("h2").text()).toBe("Games");
    expect(section().find("[role='status']").text()).toBe("Game first-server-1 deleted.");
    expect(section().find("table").exists()).toBe(false);

    // A refresh keeps the message.
    await homeStore().readGames();
    await flushPromises();
    expect(section().find("[role='status']").text()).toBe("Game first-server-1 deleted.");

    // The player's next action on home clears it, and the section goes.
    await wrapper.find(".load-error .btn").trigger("click");
    await flushPromises();
    expect(section().exists()).toBe(false);
    expect(wrapper.text()).toContain(firstGame);
    wrapper.unmount();
  });
});
