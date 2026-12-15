// Requests (screens/box-details, Backups; screens/backup-policy), split from the
// durability slice. Every figure is the server's; nothing here computes one.
// @spec-link [[specification_ui_v05_durability_slices]]
// @spec-link [[rule_ui_holds_no_rule]]
import * as api from "../api/client";
import { ApiError, requestError } from "../api/client";
import { messages } from "../messages";
import { fieldWords, type FieldWords, type RefusalContext } from "../refusals";

// --- Sending a backup and a restore -----------------------------------------------------

/** What a sent backup or restore came to: accepted, or refused with its words and path. */
export type SentRequest =
  | { readonly accepted: true; readonly tick: number }
  | {
      readonly accepted: false;
      readonly words: FieldWords | "wrong-address";
      readonly path?: string | undefined;
    };

async function sendKind(
  game: string,
  kind: string,
  target: string,
  params: Record<string, string>,
  context: RefusalContext,
): Promise<SentRequest> {
  try {
    const accepted = await api.postAction(game, { kind, target, params });
    return { accepted: true, tick: accepted.tick };
  } catch (err) {
    const error = requestError(err);
    if (!(error instanceof ApiError)) {
      return { accepted: false, words: { text: messages.home.unreachable } };
    }
    return { accepted: false, words: fieldWords(error, context), path: error.path };
  }
}

/** Back up now: `backup` on the policy, at once, with no parameter (screens/box-details, Back up now). */
export function sendBackup(game: string, policy: string): Promise<SentRequest> {
  return sendKind(game, "backup", policy, {}, { op: "box-action", box: policy });
}

/** The restore button's request, on its box: the parameters as the offer names them. */
export function sendRestore(
  game: string,
  box: string,
  params: Record<string, string>,
  context: RefusalContext,
): Promise<SentRequest> {
  return sendKind(game, "restore", box, params, { op: "box-action", ...context });
}
