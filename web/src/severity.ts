// A notice's severity chip (screens/game, Notices Strip).
import { messages } from "./messages";

const words = messages.notices.severity;

/** The severity chip's class and words: an outline chip, never the alert's tag. */
export function severityChip(severity: string): { className: string; text: string } {
  switch (severity) {
    case "warning":
      return { className: "chip chip-warn", text: words.warning };
    case "critical":
      return { className: "chip chip-crit", text: words.critical };
    case "info":
      return { className: "chip chip-info", text: words.info };
  }
  return { className: "chip chip-info", text: severity.toUpperCase() };
}
