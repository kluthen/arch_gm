// Words and formatting (screens/box-details, Backups; screens/backup-policy), split from the
// durability slice. Every figure is the server's; nothing here computes one.
import type { State } from "../api/types.gen";
import { fieldNumber, shortTime } from "../format";
import { boxLabel } from "../boxes";
import { siteLabel } from "../hardware";
import { fill, messages } from "../messages";
import { DAY_SECONDS, HOUR_SECONDS, MINUTE_SECONDS, dayParts } from "../time";
import { sourceBox, destinationBox, type View, type Policy, type Report } from "../durability";

const m = messages.backups;

// --- Words ---------------------------------------------------------------------

/** A destination worded by its box: "Backups", "the removable disks of Office server". */
export function destinationWords(view: Pick<State, "boxes">, target: string): string {
  return target.startsWith("removable.")
    ? fill(m.removableOf, { box: boxLabel(view, destinationBox(target)) })
    : boxLabel(view, target);
}

const UNIT_SECONDS: Readonly<Record<string, number>> = {
  d: DAY_SECONDS,
  h: HOUR_SECONDS,
  m: MINUTE_SECONDS,
  s: 1,
};

/** A setting's duration ("14d", "6h", "1h30m") in whole seconds; null when it is not one. */
export function settingSeconds(text: string): number | null {
  if (!/^(\d+[dhms])+$/.test(text)) return null;
  let total = 0;
  for (const [, n, unit] of text.matchAll(/(\d+)([dhms])/g)) {
    total += (fieldNumber(n ?? "") ?? 0) * (UNIT_SECONDS[unit ?? ""] ?? 0);
  }
  return total;
}

/** A setting's duration in the editor's words: "7 days", "1 day", "6 h", "90 min". */
export function settingWords(text: string): string {
  const seconds = settingSeconds(text);
  if (seconds === null) return text;
  if (seconds % DAY_SECONDS === 0)
    return fill(seconds === DAY_SECONDS ? m.oneDay : m.nDays, { n: seconds / DAY_SECONDS });
  if (seconds % HOUR_SECONDS === 0) return fill(m.nHours, { n: seconds / HOUR_SECONDS });
  if (seconds % MINUTE_SECONDS === 0) return fill(m.nMinutes, { n: seconds / MINUTE_SECONDS });
  return text;
}

/** A schedule's words: "every day", "every hour", "every 6 h", "every 7 days". */
export function everyWords(text: string): string {
  const seconds = settingSeconds(text);
  if (seconds === DAY_SECONDS) return m.everyDay;
  if (seconds === HOUR_SECONDS) return m.everyHour;
  return fill(m.everyN, { n: settingWords(text) });
}

/** A server duration in seconds, in the Duration form: "6 h 40 min", "3 d 2 h", "under 1 min". */
// @spec-link [[rule_ui_holds_no_rule]]
export function duration(seconds: number): string {
  const { d, h, m: min } = dayParts(seconds);
  if (d > 0) return h > 0 ? fill(m.durDaysHours, { d, h }) : fill(m.durDays, { d });
  if (h > 0) return min > 0 ? fill(m.durHoursMin, { h, m: min }) : fill(m.durHours, { h });
  if (min > 0) return fill(m.durMin, { m: min });
  return m.durUnder;
}

/** An amount of data in GB as the server sent it, with thousands separators: "1.2 GB", "1,450 GB". */
// @spec-link [[rule_ui_holds_no_rule]]
export function dataSize(gb: number): string {
  return fill(messages.box.gigabytes, {
    n: gb.toLocaleString("en-US", { maximumFractionDigits: 3 }),
  });
}

/** The summary sentence of a policy, in the editor's words (screens/box-details, Policy Rows). */
// @spec-link [[specification_ui_v05_durability_slices]]
export function summary(view: View, policy: Policy): string {
  const s = policy.settings;
  const parts: string[] = [m.kinds[s.kind]];
  if (s.method === "dump") parts.push(m.logicalSuffix);
  if (s.kind === "continuous") parts.push(m.shipped);
  else if (s.every !== undefined) {
    parts.push(", ", everyWords(s.every), s.at === undefined ? "" : fill(m.at, { time: s.at }));
  }
  if (s.kind === "incremental" && s.full_every !== undefined) {
    parts.push(fill(m.fullEvery, { n: settingWords(s.full_every) }));
  }
  const source = sourceBox(view, s.what);
  parts.push(
    m.arrow,
    s.where
      .map((w) =>
        w === source ? fill(m.itself, { box: boxLabel(view, w) }) : destinationWords(view, w),
      )
      .join(m.then),
  );
  parts.push(fill(m.kept, { n: settingWords(s.retention) }));
  if (s.object_lock !== undefined) parts.push(fill(m.locked, { n: settingWords(s.object_lock) }));
  if (s.carry_to !== undefined) parts.push(fill(m.carried, { site: siteLabel(view, s.carry_to) }));
  if (s.test_every !== undefined) {
    parts.push(
      fill(m.tested, {
        n: settingWords(s.test_every),
        box: s.test_into === undefined ? "" : boxLabel(view, s.test_into),
      }),
    );
  }
  return parts.join("");
}

/** A failed run's reason in words, as the notices word it; an unknown reason as sent. */
function reasonWords(view: Pick<State, "boxes">, report: Report, source: string | null): string {
  const target = report.target === undefined ? "" : destinationWords(view, report.target);
  switch (report.reason) {
    case "target_full":
      return fill(m.reasonFull, { destination: target });
    case "unreachable":
      return fill(m.reasonUnreachable, { destination: target });
    case "line_down":
      return fill(m.reasonLine, { destination: target });
    case "source_down":
      return fill(m.reasonSource, { box: source === null ? "" : boxLabel(view, source) });
    default:
      return report.reason ?? "";
  }
}

/** The last run's line: its words, whether it failed and whether it carries the failure glyph. */
export interface RunLine {
  readonly text: string;
  readonly result: Report["outcome"] | "none";
  readonly glyph: boolean;
}

export function lastRun(view: View, policy: Policy, clock: string): RunLine | null {
  if (policy.settings.kind === "continuous") return null;
  const r = policy.reports.at(-1);
  if (r === undefined) return { text: m.noRun, result: "none", glyph: false };
  const time = shortTime(r.start, clock);
  switch (r.outcome) {
    case "succeeded":
      return {
        text: fill(m.runSucceeded, { time, size: dataSize(r.gb) }),
        result: r.outcome,
        glyph: false,
      };
    case "failed":
      return {
        text: fill(m.runFailed, {
          time,
          reason: reasonWords(view, r, sourceBox(view, policy.settings.what)),
        }),
        result: r.outcome,
        glyph: true,
      };
    case "skipped":
      return { text: fill(m.runSkipped, { time }), result: r.outcome, glyph: false };
    case "stopped":
      return { text: fill(m.runStopped, { time }), result: r.outcome, glyph: false };
  }
}

/** A run's "Reported" cell: the tool's result as it reported it, never more. */
// @spec-link [[specification_ui_v05_durability_slices]]
export function reportedWords(view: View, policy: Policy, r: Report): string {
  const words = m.reported[r.outcome] ?? r.outcome;
  if (r.outcome !== "failed") return words;
  return fill(words, { reason: reasonWords(view, r, sourceBox(view, policy.settings.what)) });
}
