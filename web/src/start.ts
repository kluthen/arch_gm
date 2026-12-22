// Starting a game (screens/briefing, Starting a Game) and resuming one
// (flows/home-to-game, From the Games List): the requests and what they
// came to. Starting is one step for the player and two requests for the
// UI: create, then join with a lease. A refused join deletes the game just
// created, unless another client joined it first (already_joined), so no
// game is left behind. Each request is sent once; the words and the move
// that follow are the screen's.
import * as api from "./api/client";
import { ApiError, requestError } from "./api/client";
import { keepLease } from "./api/stream";
import type { GameRef, GameStatus } from "./api/types.gen";
import { markJoined } from "./play";

/** The requests a start sends, and where the tab keeps its lease. */
export interface StartRequests {
  createGame(scenario: string): Promise<GameRef>;
  joinGame(id: string): Promise<GameStatus>;
  deleteGame(id: string): Promise<GameRef>;
  keepLease(id: string, lease: string): void;
}

const defaults: StartRequests = {
  createGame: api.createGame,
  joinGame: api.joinGame,
  deleteGame: api.deleteGame,
  keepLease,
};

/**
 * What a start came to.
 * - started: created and joined; the tab holds the lease.
 * - create-refused: nothing was created.
 * - unreachable: the create got no answer.
 * - join-refused: the join was refused and the new game deleted.
 * - joined-first: another client joined the new game first; it is theirs.
 * - left-behind: the game was created but not started, and is still on
 *   the server: the join got no answer, or the delete after a refused
 *   join failed (error is then the join's refusal).
 */
export type StartOutcome =
  | { kind: "started"; game: string }
  | { kind: "create-refused"; error: ApiError }
  | { kind: "unreachable" }
  | { kind: "join-refused"; game: string; error: ApiError }
  | { kind: "joined-first"; game: string }
  | { kind: "left-behind"; game: string; error?: ApiError };

/** Keeps the lease a join with a lease answered. */
// @spec-link [[rule_tab_holds_its_game_by_lease]]
function keep(status: GameStatus, requests: StartRequests): void {
  if (status.lease !== undefined) {
    requests.keepLease(status.id, status.lease);
    markJoined(status.id);
  }
}

/** Creates a game of the scenario and joins it with a lease. */
// @spec-link [[rule_game_created_only_on_start]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
export async function startGame(
  scenario: string,
  requests: StartRequests = defaults,
): Promise<StartOutcome> {
  let game: string;
  try {
    game = (await requests.createGame(scenario)).id;
  } catch (err) {
    const error = requestError(err);
    return error instanceof ApiError ? { kind: "create-refused", error } : { kind: "unreachable" };
  }
  let refusal: ApiError;
  try {
    keep(await requests.joinGame(game), requests);
    return { kind: "started", game };
  } catch (err) {
    const error = requestError(err);
    if (!(error instanceof ApiError)) {
      return { kind: "left-behind", game };
    }
    if (error.code === "already_joined") {
      return { kind: "joined-first", game };
    }
    refusal = error;
  }
  try {
    await requests.deleteGame(game);
  } catch (err) {
    const error = requestError(err);
    // A game already gone is no game left behind.
    if (!(error instanceof ApiError && error.code === "no_such_game")) {
      return { kind: "left-behind", game, error: refusal };
    }
  }
  return { kind: "join-refused", game, error: refusal };
}

/** What a resume came to: joined, refused as the server said, or no answer. */
export type ResumeOutcome =
  | { kind: "resumed"; game: string }
  | { kind: "refused"; error: ApiError }
  | { kind: "unreachable" };

/** Joins a waiting game with a lease, from home's Resume. */
// @spec-link [[rule_ui_shows_refusals_in_words]]
export async function resumeGame(
  game: string,
  requests: StartRequests = defaults,
): Promise<ResumeOutcome> {
  try {
    keep(await requests.joinGame(game), requests);
    return { kind: "resumed", game };
  } catch (err) {
    const error = requestError(err);
    return error instanceof ApiError ? { kind: "refused", error } : { kind: "unreachable" };
  }
}
