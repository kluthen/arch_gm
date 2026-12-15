// A refusal in words (module_ui_words; flows/connection, Refusals in
// Words): the server's error, and what the refused request concerned when
// the words depend on it, turned into the words to show. This module
// decides words only: where they are shown, and any read that follows a
// refusal, are the screen's; nothing here resends a request.
// @spec-link [[module_ui_words]]
// @spec-link [[rule_ui_shows_refusals_in_words]]
// @spec-link [[specification_ui_v05_store_slices]]
import { fill, messages, type MessageValues } from "./messages";

/**
 * What the words are made from: the client's ApiError has this shape (its
 * code and path are absent when the answer carried none).
 */
export interface RefusedRequest {
  readonly code?: string | undefined;
  readonly message: string;
  readonly path?: string | undefined;
}

/**
 * What the refused request was, where the words depend on it.
 * - create: creating a game (the briefing's start).
 * - join-game: the game screen's Join game, refused while watching.
 * - box-action: a box's action (needs box, the box's label).
 * - alert-action: an alert rule's Acknowledge or Delete (needs rule).
 * - offer-answer: an offer's Accept or Decline.
 * Any other request needs no op.
 */
export type RefusalOp =
  "create" | "join-game" | "box-action" | "alert-action" | "offer-answer" | "policy-action";

export interface RefusalContext {
  readonly op?: RefusalOp;
  /** The game's id, for no_such_game. */
  readonly game?: string;
  /** The box's label, for already_pending on a box action. */
  readonly box?: string;
  /** The rule's id, for already_pending, rule_exists and no_such_rule. */
  readonly rule?: string;
  /** The policy's name, for policy_exists; the policies held, for too_many_policies. */
  readonly policy?: string;
  readonly policies?: number;
  /** The observable the rule form named, for unknown_observable. */
  readonly observable?: string;
  /** The rules endpoint's limit, for too_many_rules. */
  readonly limit?: number;
  /** The box a test restores into, by its label, for no_room under Into. */
  readonly into?: string;
  /** The size sent and its disk in words ("20 GB"), for disk_too_small. */
  readonly size?: string;
  readonly disk?: string;
}

/**
 * The refusal to show.
 * - words: a .field-error line next to the control that caused it; for an
 *   unknown refusal, codeText follows it in .data.
 * - held: the held explanation opens; text is the line under the speed
 *   group when there is no alert to list.
 * - game-left: not worded; the game screen goes to its Game left state.
 * - wrong-address: the whole app gives way to the Wrong address page.
 */
export type Refusal =
  | { readonly kind: "words"; readonly text: string; readonly codeText?: string }
  | { readonly kind: "held"; readonly text: string }
  | { readonly kind: "game-left" }
  | { readonly kind: "wrong-address" };

type Wording = (refused: RefusedRequest, context: RefusalContext) => Refusal;

function words(text: string): Refusal {
  return { kind: "words", text };
}

/** The words with the context's values; the unknown refusal's without them. */
function withValues(
  template: string,
  values: MessageValues | undefined,
  refused: RefusedRequest,
): Refusal {
  return values === undefined ? unknownRefusal(refused) : words(fill(template, values));
}

/** The unknown refusal: the server's own message, then its code if any. */
export function unknownRefusal(refused: RefusedRequest): Refusal {
  const text = fill(messages.refusals.unknown, { message: refused.message });
  if (refused.code === undefined || refused.code === "") {
    return { kind: "words", text };
  }
  return {
    kind: "words",
    text,
    codeText: fill(messages.refusals.unknownCode, { code: refused.code }),
  };
}

const m = messages.refusals;

/**
 * The wording of every code of the API's error list (schema/api-v1's
 * error code enum): its own words, or the unknown refusal's where the
 * design says so.
 */
export const wordings: Readonly<Record<string, Wording>> = {
  action_unavailable: (_refused, context) =>
    words(context.op === "offer-answer" ? m.offerClosed : m.actionUnavailable),
  invalid_params: (refused) => {
    switch (refused.path) {
      case "until":
        return words(m.invalidParamsUntil);
      case "rule":
        return words(fill(m.invalidParamsRule, { message: refused.message }));
      case "scenario":
        return words(m.invalidParamsScenario);
      default:
        return words(fill(m.invalidParamsSettings, { message: refused.message }));
    }
  },
  already_pending: (refused, context) => {
    if (context.op === "box-action") {
      return withValues(
        m.alreadyPendingBox,
        context.box === undefined ? undefined : { box: context.box },
        refused,
      );
    }
    if (context.op === "offer-answer") return words(m.alreadyPendingOffer);
    if (context.op === "alert-action") {
      return withValues(
        m.alreadyPendingRule,
        context.rule === undefined ? undefined : { rule: context.rule },
        refused,
      );
    }
    return unknownRefusal(refused);
  },
  too_large: () => words(m.tooLarge),
  invalid_request: (refused) => words(fill(m.invalidRequest, { message: refused.message })),
  speed_held: () => ({ kind: "held", text: m.speedHeld }),
  invalid_speed: (refused) => words(fill(m.invalidSpeed, { message: refused.message })),
  not_joined: () => words(m.notJoined),
  already_joined: (_refused, context) =>
    words(context.op === "join-game" ? m.joinedFirst : m.alreadyJoined),
  game_ended: () => words(m.gameEnded),
  forbidden_origin: () => ({ kind: "wrong-address" }),
  no_such_lease: () => ({ kind: "game-left" }),
  invalid_condition: (refused) => words(fill(m.invalidCondition, { message: refused.message })),
  unknown_observable: (refused, context) =>
    withValues(
      m.unknownObservable,
      context.observable === undefined ? undefined : { observable: context.observable },
      refused,
    ),
  rule_exists: (refused, context) =>
    withValues(
      m.ruleExists,
      context.rule === undefined ? undefined : { rule: context.rule },
      refused,
    ),
  too_many_rules: (refused, context) =>
    withValues(
      m.tooManyRules,
      context.limit === undefined ? undefined : { limit: context.limit },
      refused,
    ),
  no_such_rule: (refused, context) =>
    withValues(
      m.noSuchRule,
      context.rule === undefined ? undefined : { rule: context.rule },
      refused,
    ),
  not_firing: () => words(m.notFiring),
  disk_too_small: (refused, context) =>
    withValues(
      m.diskTooSmall,
      context.box === undefined || context.size === undefined || context.disk === undefined
        ? undefined
        : { box: context.box, size: context.size, disk: context.disk },
      refused,
    ),
  policy_exists: (refused, context) =>
    withValues(
      m.policyExists,
      context.policy === undefined ? undefined : { policy: context.policy },
      refused,
    ),
  too_many_policies: (refused, context) =>
    withValues(
      m.tooManyPolicies,
      context.policies === undefined ? undefined : { limit: context.policies },
      refused,
    ),
  no_such_game: (refused, context) =>
    withValues(
      m.noSuchGame,
      context.game === undefined ? undefined : { game: context.game },
      refused,
    ),
  internal_error: (refused, context) =>
    context.op === "create" ? words(m.scenarioNotLoaded) : unknownRefusal(refused),
  shutting_down: () => words(m.shuttingDown),
  // Codes the UI never meets: they answer requests it does not make, or a
  // server it is not served by.
  view_forbidden: unknownRefusal,
  author_only: unknownRefusal,
  playtest_limit: unknownRefusal,
};

/**
 * The restore button's refusals (MS v0.5 §21.3; screens/restore, Refused),
 * worded apart from the API's error list: the server sends these codes
 * though the schema's list does not name them yet.
 */
const restoreWordings: Readonly<Record<string, Wording>> = {
  box_down: (refused, context) =>
    withValues(
      messages.restore.boxDown,
      context.box === undefined ? undefined : { box: context.box },
      refused,
    ),
  no_room: (refused, context) => {
    const into = refused.path === "into" || refused.path === "params.into";
    const name = into ? context.into : context.box;
    return withValues(
      into ? messages.restore.noRoomInto : messages.restore.noRoomBox,
      name === undefined ? undefined : { box: name },
      refused,
    );
  },
  restore_running: (refused, context) =>
    withValues(
      messages.restore.running,
      context.box === undefined ? undefined : { box: context.box },
      refused,
    ),
  hardware_work: (refused, context) =>
    withValues(
      messages.restore.hardwareWork,
      context.box === undefined ? undefined : { box: context.box },
      refused,
    ),
};

/**
 * The words for a refusal. An unknown code, or an error with no code, gets
 * the unknown refusal's words; so do words that need a value the context
 * does not give.
 */
export function refusalWords(refused: RefusedRequest, context: RefusalContext = {}): Refusal {
  const code = refused.code;
  const wording =
    code === undefined
      ? undefined
      : Object.hasOwn(wordings, code)
        ? wordings[code]
        : Object.hasOwn(restoreWordings, code)
          ? restoreWordings[code]
          : undefined;
  return wording === undefined ? unknownRefusal(refused) : wording(refused, context);
}

/** A refusal's words as a .field-error shows them. */
export interface FieldWords {
  readonly text: string;
  readonly codeText?: string;
}

/**
 * The words a .field-error shows for a refusal, or "wrong-address" when
 * the whole app gives way. A refusal a field never meets (held, game left)
 * gets the unknown refusal's words.
 */
export function fieldWords(
  refused: RefusedRequest,
  context: RefusalContext = {},
): FieldWords | "wrong-address" {
  const refusal = refusalWords(refused, context);
  if (refusal.kind === "wrong-address") return "wrong-address";
  if (refusal.kind === "words") return refusal;
  const unknown = unknownRefusal(refused);
  return unknown.kind === "words" ? unknown : { text: refused.message };
}

/**
 * The context of a refused resize (`disk_too_small`, path `params.size`):
 * the box's label, the size sent by its id and that size's disk in words
 * ("20 GB"), from the sizes the listing offered. A size the listing does
 * not give, or one with no disk, leaves the disk out, and the refusal
 * then shows as the unknown one with the server's own message.
 */
export function diskTooSmallContext(
  box: string,
  size: string,
  sizes: readonly { readonly id: string; readonly disk_gb?: number | undefined }[],
): RefusalContext {
  const diskGb = sizes.find((s) => s.id === size)?.disk_gb;
  return {
    op: "box-action",
    box,
    size,
    ...(diskGb === undefined ? {} : { disk: `${diskGb} GB` }),
  };
}
