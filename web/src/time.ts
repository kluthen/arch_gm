// Seconds of game time split for display: the one place days, hours and
// minutes are cut from a count of seconds. Display of a server duration; it
// decides nothing (rule_ui_holds_no_rule).
// @spec-link [[rule_ui_holds_no_rule]]

/** Seconds in a day, an hour and a minute. */
export const DAY_SECONDS = 86_400;
export const HOUR_SECONDS = 3600;
export const MINUTE_SECONDS = 60;

/** A count of seconds as whole days, then the hours, minutes and seconds left in the day. */
export interface DayParts {
  readonly d: number;
  readonly h: number;
  readonly m: number;
  readonly s: number;
}

/** The days, hours, minutes and seconds of a count of seconds, rounded down. */
export function dayParts(seconds: number): DayParts {
  const total = Math.floor(seconds);
  return {
    d: Math.floor(total / DAY_SECONDS),
    h: Math.floor((total % DAY_SECONDS) / HOUR_SECONDS),
    m: Math.floor((total % HOUR_SECONDS) / MINUTE_SECONDS),
    s: total % MINUTE_SECONDS,
  };
}
