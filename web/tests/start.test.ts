// Starting a game from its briefing (screens/briefing, Starting a Game):
// create, then join with a lease; a refused join deletes the new game,
// except on already_joined; resuming a waiting game from home.
import { describe, expect, it, vi } from "vitest";
import { ApiError, Unreachable } from "../src/api/client";
import type { GameRef, GameStatus } from "../src/api/types.gen";
import { resumeGame, startGame, type StartRequests } from "../src/start";

const ref = (id: string): GameRef => ({ api: 1, id });
const joined = (id: string, lease?: string): GameStatus => ({
  api: 1,
  id,
  status: "running",
  tick: 0,
  time: "2027-01-04T00:00:00Z",
  speed: { target: "1", achieved: 0 },
  ...(lease === undefined ? {} : { lease }),
});
const refused = (code: string, path?: string) =>
  new ApiError(409, code as ApiError["code"], `refused: ${code}`, path);

function requests(overrides: Partial<StartRequests> = {}) {
  const kept: Record<string, string> = {};
  const r = {
    createGame: vi.fn(async (scenario: string) => ref(`${scenario}-3`)),
    joinGame: vi.fn(async (id: string) => joined(id, "00ff")),
    deleteGame: vi.fn(async (id: string) => ref(id)),
    keepLease: vi.fn((id: string, lease: string) => {
      kept[id] = lease;
    }),
    ...overrides,
  };
  return { r, kept };
}

describe("starting a game", () => {
  // @test-link [[rule_tab_holds_its_game_by_lease]]
  it("creates, joins with a lease, and keeps the lease for the tab", async () => {
    const { r, kept } = requests();
    expect(await startGame("first-server", r)).toEqual({ kind: "started", game: "first-server-3" });
    expect(r.createGame).toHaveBeenCalledWith("first-server");
    expect(r.joinGame).toHaveBeenCalledWith("first-server-3");
    expect(r.deleteGame).not.toHaveBeenCalled();
    expect(kept).toEqual({ "first-server-3": "00ff" });
  });

  it("joins nothing when the create is refused: nothing was created", async () => {
    const error = refused("invalid_params", "scenario");
    const { r } = requests({ createGame: vi.fn(async () => Promise.reject(error)) });
    expect(await startGame("gone", r)).toEqual({ kind: "create-refused", error });
    expect(r.joinGame).not.toHaveBeenCalled();
    expect(r.deleteGame).not.toHaveBeenCalled();
  });

  it("says the server cannot be reached when the create gets no answer", async () => {
    const { r } = requests({ createGame: vi.fn(async () => Promise.reject(new Unreachable())) });
    expect(await startGame("first-server", r)).toEqual({ kind: "unreachable" });
    expect(r.joinGame).not.toHaveBeenCalled();
  });

  // @test-link [[rule_game_created_only_on_start]]
  it("deletes the new game when the join is refused, then gives the refusal", async () => {
    const error = refused("shutting_down");
    const { r, kept } = requests({ joinGame: vi.fn(async () => Promise.reject(error)) });
    expect(await startGame("first-server", r)).toEqual({
      kind: "join-refused",
      game: "first-server-3",
      error,
    });
    expect(r.deleteGame).toHaveBeenCalledOnce();
    expect(r.deleteGame).toHaveBeenCalledWith("first-server-3");
    expect(kept).toEqual({});
  });

  // @test-link [[rule_game_created_only_on_start]]
  it("deletes nothing when another client joined the new game first", async () => {
    const { r } = requests({
      joinGame: vi.fn(async () => Promise.reject(refused("already_joined"))),
    });
    expect(await startGame("first-server", r)).toEqual({
      kind: "joined-first",
      game: "first-server-3",
    });
    expect(r.deleteGame).not.toHaveBeenCalled();
  });

  it("leaves the game behind, saying so, when the join gets no answer", async () => {
    const { r } = requests({ joinGame: vi.fn(async () => Promise.reject(new Unreachable())) });
    expect(await startGame("first-server", r)).toEqual({
      kind: "left-behind",
      game: "first-server-3",
    });
    expect(r.deleteGame).not.toHaveBeenCalled();
  });

  it("leaves the game behind, with the join's refusal, when the delete fails", async () => {
    const error = refused("shutting_down");
    const { r } = requests({
      joinGame: vi.fn(async () => Promise.reject(error)),
      deleteGame: vi.fn(async () => Promise.reject(new Unreachable())),
    });
    expect(await startGame("first-server", r)).toEqual({
      kind: "left-behind",
      game: "first-server-3",
      error,
    });
  });

  it("counts a game already gone as deleted", async () => {
    const error = refused("no_such_game");
    const { r } = requests({
      joinGame: vi.fn(async () => Promise.reject(error)),
      deleteGame: vi.fn(async () => Promise.reject(refused("no_such_game"))),
    });
    expect(await startGame("first-server", r)).toEqual({
      kind: "join-refused",
      game: "first-server-3",
      error,
    });
  });

  it("sends each request once", async () => {
    const { r } = requests({
      joinGame: vi.fn(async () => Promise.reject(refused("shutting_down"))),
      deleteGame: vi.fn(async () => Promise.reject(refused("shutting_down"))),
    });
    await startGame("first-server", r);
    expect(r.createGame).toHaveBeenCalledOnce();
    expect(r.joinGame).toHaveBeenCalledOnce();
    expect(r.deleteGame).toHaveBeenCalledOnce();
  });
});

describe("resuming a game", () => {
  // @test-link [[rule_tab_holds_its_game_by_lease]]
  it("joins with a lease and keeps it", async () => {
    const { r, kept } = requests();
    expect(await resumeGame("first-server-2", r)).toEqual({
      kind: "resumed",
      game: "first-server-2",
    });
    expect(kept).toEqual({ "first-server-2": "00ff" });
  });

  it("gives a refusal as it came, and an unanswered join as unreachable", async () => {
    const error = refused("already_joined");
    const { r } = requests({ joinGame: vi.fn(async () => Promise.reject(error)) });
    expect(await resumeGame("first-server-2", r)).toEqual({ kind: "refused", error });
    const { r: r2 } = requests({ joinGame: vi.fn(async () => Promise.reject(new Unreachable())) });
    expect(await resumeGame("first-server-2", r2)).toEqual({ kind: "unreachable" });
  });
});
