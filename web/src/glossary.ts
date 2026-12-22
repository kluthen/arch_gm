// The glossary (screens/glossary, The Glossary File): every game term the
// UI marks or shows on a control, with its definition from the lexicon.
// The term tip, the hidden definitions and the drawer all read it; no
// screen writes a definition of its own.
import { ref } from "vue";
import entries from "./glossary.json";

export interface GlossaryEntry {
  /** The lexicon term, as the lexicon test matches it. */
  // @spec-link [[rule_on_screen_definitions_from_lexicon]]
  readonly key: string;
  /** How the tip and the drawer write it. */
  readonly term: string;
  /** Other words the UI shows for it, for the drawer's filter. */
  readonly forms: readonly string[];
  /** Plain words, from the lexicon's meaning. */
  // @spec-link [[rule_on_screen_definitions_from_lexicon]]
  readonly definition: string;
  /** Whether the lexicon marks it a term of this game, not of the trade. */
  readonly game: boolean;
}

// @spec-link [[rule_on_screen_definitions_from_lexicon]]
export const glossary: readonly GlossaryEntry[] = entries;

const byKey = new Map(glossary.map((entry) => [entry.key, entry]));

/** The entry of a glossary key, if there is one. */
export function entryFor(key: string): GlossaryEntry | undefined {
  return byKey.get(key);
}

/** The id of a key's hidden definition: glossary-def-{key, spaces as "-"}. */
export function definitionId(key: string): string {
  return `glossary-def-${key.replaceAll(" ", "-")}`;
}

/**
 * A term as the tip and the drawer show it: its first letter raised when
 * lower case, unless its second character is an upper-case letter ("vCPU").
 */
export function headTerm(term: string): string {
  const [first = "", second = ""] = term;
  if (!/^\p{Ll}$/u.test(first) || /^\p{Lu}$/u.test(second)) return term;
  return first.toUpperCase() + term.slice(first.length);
}

/** The term tip shown, one at a time: its owner's token, or null. */
export const shownTip = ref<symbol | null>(null);
