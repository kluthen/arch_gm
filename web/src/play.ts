// Leaving a game this tab plays (flows/leave-and-watch, Leaving): leave is
// sent once, without confirmation; whatever the answer, or none within 3
// seconds, the tab forgets its lease. Nothing is sent on unload: a reload
// cannot be told from a close, and the server leaves the game 30 seconds
// after the tab's stream closed. A tab that does not play the game never
// sends a leave.
// @spec-link [[rule_leave_is_the_only_stop]]
// @spec-link [[rule_closing_the_browser_leaves_the_game]]
// @spec-link [[rule_tab_holds_its_game_by_lease]]
import * as api from "./api/client";
import { ApiError, requestError } from "./api/client";
import { forgetLease } from "./api/stream";

/**
 * The games this tab has just joined with a lease, until their screen
 * opens: it says "Game resumed at x1." though the join's speed message came
 * before its stream was open (flows/leave-and-watch, Joining With a Lease).
 */
const joined = new Set<string>();

/** markJoined notes a join with a lease this tab's join step just made. */
export function markJoined(id: string): void {
  joined.add(id);
}

/** takeJoined says whether the game was just joined, and forgets it. */
export function takeJoined(id: string): boolean {
  return joined.delete(id);
}

/** How long a leave's answer is awaited before the app moves on anyway. */
export const LEAVE_WAIT_MS = 3000;

/** What a leave came to: left (answered, refused or not in time), or the game had ended. */
export type LeaveOutcome = "left" | "ended";

export interface LeaveRequests {
  leaveGame(id: string): Promise<unknown>;
  forgetLease(id: string): void;
}

const defaults: LeaveRequests = { leaveGame: api.leaveGame, forgetLease };

/** Sends leave once and forgets the lease, waiting at most LEAVE_WAIT_MS for the answer. */
export async function leaveGame(
  id: string,
  requests: LeaveRequests = defaults,
  wait = LEAVE_WAIT_MS,
): Promise<LeaveOutcome> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const late = new Promise<LeaveOutcome>((done) => {
    timer = setTimeout(() => done("left"), wait);
  });
  const answer = requests.leaveGame(id).then(
    (): LeaveOutcome => "left",
    (err: unknown): LeaveOutcome => {
      const error = requestError(err);
      return error instanceof ApiError && error.code === "game_ended" ? "ended" : "left";
    },
  );
  try {
    return await Promise.race([answer, late]);
  } finally {
    clearTimeout(timer);
    requests.forgetLease(id);
  }
}
