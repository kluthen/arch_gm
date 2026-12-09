// A briefing's text as the UI reads it (screens/briefing, Paragraphs;
// screens/home, Opening): plain text, never markup. One or more blank
// lines part paragraphs; a single line break inside one is a soft wrap
// from the author's editor, so it and the spaces around it become one
// space.

/** The blank lines that part paragraphs: a break, then one or more lines of spaces only. */
const paragraphBreak = /\r?\n[ \t]*(?:\r?\n[ \t]*)+/;

/** A single line break with the spaces around it. */
const softWrap = /[ \t]*\r?\n[ \t]*/g;

/** briefingParagraphs is the briefing's paragraphs, each on one line. */
export function briefingParagraphs(briefing: string): string[] {
  return briefing
    .split(paragraphBreak)
    .map((p) => p.replace(softWrap, " ").trim())
    .filter((p) => p !== "");
}

/**
 * briefingOpening is the briefing as home's opening shows it, in a
 * pre-line paragraph: one line break per paragraph break, soft wraps as
 * spaces.
 */
export function briefingOpening(briefing: string): string {
  return briefingParagraphs(briefing).join("\n");
}
