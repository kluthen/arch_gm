// The home store (chunk 6b).
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { GameSummary } from "../src/api/client";
import type { Listing, Scenarios } from "../src/api/types.gen";
import { HomeStore, byHomeOrder } from "../src/stores/home";

const game = (id: string, status: GameSummary["status"], created: string): GameSummary => ({
  id,
  scenario: { id: "first-server", title: "First server" },
  status,
  tick: 0,
  time: "2027-01-04T00:00:00Z",
  outcome: null,
  reason: null,
  leased: false,
  created: `2026-12-09T10:00:${created}.000000000Z`,
});

/** A page whose visibility the test sets. */
class Page extends EventTarget {
  visibilityState: DocumentVisibilityState = "visible";
  show(state: DocumentVisibilityState) {
    this.visibilityState = state;
    this.dispatchEvent(new Event("visibilitychange"));
  }
}

function home(games: GameSummary[][]) {
  const page = new Page();
  const listGames = vi.fn(async (): Promise<Listing> => ({ api: 1, games: games.shift() ?? [] }));
  const listScenarios = vi.fn(async (): Promise<Scenarios> => ({ api: 1, scenarios: [] }));
  const store = new HomeStore({
    reads: { listGames, listScenarios },
    lease: (id) => (id === "mine" ? "00ff" : null),
    document: page as unknown as Document,
  });
  return { store, page, listGames, listScenarios };
}

beforeEach(() => {
  vi.useFakeTimers();
});
afterEach(() => {
  vi.useRealTimers();
});

describe("the home store", () => {
  // @test-link [[entity_ui_home_store]]
  it("orders games being played, then waiting, then ended; latest created first, then id", () => {
    const games = [
      game("e", "ended", "05"),
      game("s", "stopped", "01"),
      game("r2", "running", "02"),
      game("r1", "running", "02"),
      game("r3", "running", "03"),
    ];
    expect([...games].sort(byHomeOrder).map((g) => g.id)).toEqual(["r3", "r1", "r2", "s", "e"]);
  });

  // @test-link [[entity_ui_home_store]]
  it("reads the games every 5 seconds while visible, never while hidden", async () => {
    const { store, page, listGames, listScenarios } = home([]);
    store.enter();
    await vi.advanceTimersByTimeAsync(0);
    expect(listGames).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(10_000);
    expect(listGames).toHaveBeenCalledTimes(3);
    page.show("hidden");
    await vi.advanceTimersByTimeAsync(60_000);
    expect(listGames).toHaveBeenCalledTimes(3);
    page.show("visible"); // at once, then on the cycle
    await vi.advanceTimersByTimeAsync(0);
    expect(listGames).toHaveBeenCalledTimes(4);
    await vi.advanceTimersByTimeAsync(5_000);
    expect(listGames).toHaveBeenCalledTimes(5);
    expect(listScenarios).toHaveBeenCalledTimes(1); // never on the cycle
    store.leave();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(listGames).toHaveBeenCalledTimes(5);
  });

  // @test-link [[entity_ui_home_store]]
  it("replaces games in place by id, and keeps them when a read fails", async () => {
    const { store, listGames } = home([
      [game("a", "running", "01"), game("b", "stopped", "02")],
      [game("b", "running", "02"), game("a", "running", "01")],
    ]);
    store.enter();
    await vi.advanceTimersByTimeAsync(0);
    const a = store.model.games.find((g) => g.id === "a");
    await vi.advanceTimersByTimeAsync(5_000);
    expect(store.model.games.map((g) => g.id)).toEqual(["b", "a"]);
    expect(store.model.games.find((g) => g.id === "a")).toStrictEqual(a);
    listGames.mockRejectedValueOnce(new Error("down"));
    await vi.advanceTimersByTimeAsync(5_000);
    expect(store.model.gamesStatus.status).toBe("failed");
    expect(store.model.gamesRead).toBe(true);
    expect(store.model.games.map((g) => g.id)).toEqual(["b", "a"]);
    store.leave();
  });

  it("pauses its cycle while the page's attempts run, until entered again", async () => {
    const { store, listGames } = home([]);
    expect(store.model.gamesRead).toBe(false);
    store.enter();
    await vi.advanceTimersByTimeAsync(0);
    expect(store.model.gamesRead).toBe(true);
    expect(store.model.scenariosRead).toBe(true);
    store.pause();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(listGames).toHaveBeenCalledTimes(1);
    store.enter();
    await vi.advanceTimersByTimeAsync(5_000);
    expect(listGames).toHaveBeenCalledTimes(3);
    store.leave();
  });

  it("tells this tab's game by its lease, not by the listing", () => {
    const { store } = home([]);
    expect(store.isMine("mine")).toBe(true);
    expect(store.isMine("other")).toBe(false);
  });
});
