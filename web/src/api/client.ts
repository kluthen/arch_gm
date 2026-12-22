// The UI's HTTP client: one function per operation the UI sends, on the
// page's own origin under /v1/, taking and returning the generated types.
// It holds no state and computes nothing; a refused request is never sent
// again by itself.
import type {
  ActionRequest,
  Actions,
  AlertLog,
  AlertRequest,
  Alerts,
  Accepted,
  ErrorDocument,
  GameRef,
  GameStatus,
  History,
  Ledger,
  Listing,
  Notices,
  PolicyEstimate,
  Result,
  Scenarios,
  SpeedRequest,
  State,
} from "./types.gen";

/** An error code the server can refuse a request with. */
export type ErrorCode = ErrorDocument["code"];

/** A notice as the notices journal gives it, with its index n. */
export type NoticeEntry = Notices["notices"][number];
/** A ledger entry as the ledger journal gives it, with its index n. */
export type LedgerEntry = Ledger["ledger"][number];
/** An alert-log entry as the alert log gives it, with its index n. */
export type AlertLogEntry = AlertLog["alert_log"][number];
/** An observable's minute sample as the history gives it. */
export type HistorySample = History["samples"][number];
/** A game as the games listing gives it. */
export type GameSummary = Listing["games"][number];
/** A scenario as the scenarios listing gives it. */
export type ScenarioSummary = Scenarios["scenarios"][number];
/** An ended game's result, in the player view. */
export type GameResult = NonNullable<Result>;

/**
 * A request the server answered with something other than a success: its
 * HTTP status and, from its error document, the code, message and path.
 */
export class ApiError extends Error {
  readonly status: number;
  readonly code: ErrorCode | undefined;
  readonly path: string | undefined;

  constructor(status: number, code: ErrorCode | undefined, message: string, path?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.path = path;
  }
}

/** A request that got no answer from the server at all. */
export class Unreachable extends Error {
  constructor(cause?: unknown) {
    super("the server could not be reached", { cause });
    this.name = "Unreachable";
  }
}

const isErrorDocument = (body: unknown): body is ErrorDocument =>
  typeof body === "object" &&
  body !== null &&
  typeof (body as { code?: unknown }).code === "string" &&
  typeof (body as { message?: unknown }).message === "string";

/**
 * requestError is a failed request's error as a screen shows it: an
 * ApiError or Unreachable as the request gave it, or an ApiError without
 * a code for an answer that could not be read.
 */
export function requestError(err: unknown): ApiError | Unreachable {
  if (err instanceof ApiError || err instanceof Unreachable) return err;
  return new ApiError(0, undefined, err instanceof Error ? err.message : String(err));
}

/** apiError reads a response that is not a success into an ApiError. */
// @spec-link [[module_ui_api_client]]
export async function apiError(response: Response): Promise<ApiError> {
  let body: unknown;
  try {
    body = await response.json();
  } catch {
    body = undefined; // no error document: a proxy's or a crash's answer
  }
  if (isErrorDocument(body)) {
    return new ApiError(response.status, body.code, body.message, body.path);
  }
  return new ApiError(response.status, undefined, response.statusText);
}

/** send makes one request, once; Unreachable when no answer comes. */
// @spec-link [[module_ui_api_client]]
export async function send(path: string, init: RequestInit = {}): Promise<Response> {
  let response: Response;
  try {
    response = await fetch(path, init);
  } catch (err) {
    if (err instanceof DOMException && err.name === "AbortError") throw err;
    throw new Unreachable(err);
  }
  if (!response.ok) throw await apiError(response);
  return response;
}

async function request<T>(method: string, path: string, body?: object): Promise<T> {
  const init: RequestInit = { method, headers: { Accept: "application/json" } };
  if (body !== undefined) {
    init.headers = { Accept: "application/json", "Content-Type": "application/json" };
    init.body = JSON.stringify(body);
  }
  const response = await send(path, init);
  return (await response.json()) as T;
}

const game = (id: string) => `/v1/games/${encodeURIComponent(id)}`;
const sinceQuery = (since: number | undefined) => (since === undefined ? "" : `?since=${since}`);

/** GET /v1/games: the games the server holds. */
export const listGames = () => request<Listing>("GET", "/v1/games");

/** GET /v1/scenarios: the scenarios a player can start. */
export const listScenarios = () => request<Scenarios>("GET", "/v1/scenarios");

/** POST /v1/games: a new game of the scenario. */
export const createGame = (scenario: string) => request<GameRef>("POST", "/v1/games", { scenario });

/** GET /v1/games/{id}: the game's state, in the player view. */
// @spec-link [[rule_ui_reads_player_view_only]]
export const getGame = (id: string) => request<State>("GET", game(id));

/** DELETE /v1/games/{id}. */
export const deleteGame = (id: string) => request<GameRef>("DELETE", game(id));

/** POST /v1/games/{id}/join with a lease; the answer carries the lease id. */
export const joinGame = (id: string) =>
  request<GameStatus>("POST", `${game(id)}/join`, { lease: true });

/** POST /v1/games/{id}/leave. */
export const leaveGame = (id: string) => request<GameStatus>("POST", `${game(id)}/leave`);

/** PUT /v1/games/{id}/speed: a ladder speed, or max until a bound. */
export const setSpeed = (id: string, body: SpeedRequest) =>
  request<GameStatus>("PUT", `${game(id)}/speed`, body);

/** POST /v1/games/{id}/alerts/{rule}/ack: acknowledges a firing alert. */
export const ackAlert = (id: string, rule: string) =>
  request<Accepted>("POST", `${game(id)}/alerts/${encodeURIComponent(rule)}/ack`);

/** POST /v1/games/{id}/alerts: sets an alert rule, its condition in v0.1's syntax. */
export const setAlert = (id: string, body: AlertRequest) =>
  request<Accepted>("POST", `${game(id)}/alerts`, body);

/** DELETE /v1/games/{id}/alerts/{rule}: deletes a rule, resolving its alert. */
export const deleteAlert = (id: string, rule: string) =>
  request<Accepted>("DELETE", `${game(id)}/alerts/${encodeURIComponent(rule)}`);

/** GET /v1/games/{id}/alerts: the alert rules. */
export const getAlerts = (id: string) => request<Alerts>("GET", `${game(id)}/alerts`);

/** GET /v1/games/{id}/actions: the actions listing. */
export const getActions = (id: string) => request<Actions>("GET", `${game(id)}/actions`);

/** POST /v1/games/{id}/actions: one of the listing's actions, on its box. */
export const postAction = (id: string, body: ActionRequest) =>
  request<Accepted>("POST", `${game(id)}/actions`, body);

/**
 * POST /v1/games/{id}/policies/estimate: the estimate of an unsaved policy,
 * read-only (nothing is saved, no game time moves); `target` is the policy
 * it would replace, none for a new one.
 */
export const estimatePolicy = (
  id: string,
  body: { target?: string; params: Record<string, unknown> },
) => request<PolicyEstimate>("POST", `${game(id)}/policies/estimate`, body);

/** GET /v1/games/{id}/notices: the notices at or after since, or all. */
export const getNotices = (id: string, since?: number) =>
  request<Notices>("GET", `${game(id)}/notices${sinceQuery(since)}`);

/** GET /v1/games/{id}/alert-log: the alert log at or after since, or all. */
export const getAlertLog = (id: string, since?: number) =>
  request<AlertLog>("GET", `${game(id)}/alert-log${sinceQuery(since)}`);

/** GET /v1/games/{id}/history/{observable}: its minute samples from from to the game's time. */
export const getHistory = (id: string, observable: string, from: string) =>
  request<History>(
    "GET",
    `${game(id)}/history/${encodeURIComponent(observable)}?from=${encodeURIComponent(from)}`,
  );

/** GET /v1/games/{id}/result: the end-of-game result; null while the game has not ended. */
export const getResult = (id: string) => request<GameResult | null>("GET", `${game(id)}/result`);

/** GET /v1/games/{id}/ledger: the ledger at or after since, or all. */
export const getLedger = (id: string, since?: number) =>
  request<Ledger>("GET", `${game(id)}/ledger${sinceQuery(since)}`);
