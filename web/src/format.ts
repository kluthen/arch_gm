// The Formats (screens/game, Formats): the only place an amount, an
// instant, a speed or a count becomes text. An amount stays the server's
// decimal string: it is written, never computed.
// @spec-link [[entity_ui_game_store]]
// @spec-link [[rule_ui_holds_no_rule]]
// @spec-link [[specification_ui_v03_formats]]
import { fill, messages } from "./messages";

const WEEKDAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"] as const;

const pad = (n: number, width = 2) => String(n).padStart(width, "0");

/** The parts of an instant, in UTC, or at a fixed offset in minutes. */
function parts(instant: string, offsetMinutes = 0) {
  const at = new Date(Date.parse(instant) + offsetMinutes * 60_000);
  if (Number.isNaN(at.getTime())) throw new RangeError(`not an instant: ${instant}`);
  return {
    weekday: WEEKDAYS[at.getUTCDay()] as string,
    date: `${pad(at.getUTCFullYear(), 4)}-${pad(at.getUTCMonth() + 1)}-${pad(at.getUTCDate())}`,
    monthDay: `${pad(at.getUTCMonth() + 1)}-${pad(at.getUTCDate())}`,
    minute: `${pad(at.getUTCHours())}:${pad(at.getUTCMinutes())}`,
    second: `${pad(at.getUTCHours())}:${pad(at.getUTCMinutes())}:${pad(at.getUTCSeconds())}`,
  };
}

/** Game instant: "Tue 2027-01-12 · 14:20:05 UTC". */
export function gameInstant(instant: string): string {
  const p = parts(instant);
  return `${p.weekday} ${p.date} · ${p.second} UTC`;
}

/** Game instant to the minute: "Mon 2027-02-15 · 00:00 UTC" (the run-until hint's game end). */
export function gameMinute(instant: string): string {
  const p = parts(instant);
  return `${p.weekday} ${p.date} · ${p.minute} UTC`;
}

/** An instant as a date field and a time field hold it, in UTC: "2027-01-12", "15:00". */
export function fieldValues(instant: string): { date: string; time: string } {
  const p = parts(instant);
  return { date: p.date, time: p.minute };
}

/** Date: "Mon 2027-02-15". */
export function gameDate(instant: string): string {
  const p = parts(instant);
  return `${p.weekday} ${p.date}`;
}

/**
 * Short time: "14:12:00 UTC", or "Mon 01-11 14:12:00 UTC" when the
 * instant is on another game day than the clock's.
 */
export function shortTime(instant: string, clock: string): string {
  const p = parts(instant);
  if (p.date === parts(clock).date) return `${p.second} UTC`;
  return `${p.weekday} ${p.monthDay} ${p.second} UTC`;
}

/**
 * Clock time, on the map where a Short time does not fit: "18:20", or
 * "Wed 01-13 18:20" when the instant is on another game day than the
 * clock's. Its accessible text adds " UTC".
 */
export function clockTime(instant: string, clock: string): string {
  const p = parts(instant);
  if (p.date === parts(clock).date) return p.minute;
  return `${p.weekday} ${p.monthDay} ${p.minute}`;
}

/** Row time: "01-12 14:20:05", the zone in the column's head. */
export function rowTime(instant: string): string {
  const p = parts(instant);
  return `${p.monthDay} ${p.second}`;
}

/** Minute instant: "Wed 2027-01-20 14:32 UTC". */
export function minuteInstant(instant: string): string {
  const p = parts(instant);
  return `${p.weekday} ${p.date} ${p.minute} UTC`;
}

/** Local time: "15:20" at the server's UTC offset ("+01:00"). */
export function localTime(instant: string, utcOffset: string): string {
  const m = /^([+-])(\d{2}):(\d{2})$/.exec(utcOffset);
  if (m === null) throw new RangeError(`not a UTC offset: ${utcOffset}`);
  const minutes = (Number(m[2]) * 60 + Number(m[3])) * (m[1] === "-" ? -1 : 1);
  return parts(instant, minutes).minute;
}

/** The offset as the server gives it: "(UTC+01:00)". */
export function utcOffset(offset: string): string {
  return `(UTC${offset})`;
}

const grouped = (digits: string) => digits.replace(/\B(?=(\d{3})+(?!\d))/g, ",");

/** Speed: a target speed, "x1" to "x10,000". */
export function speed(target: string): string {
  return /^\d+$/.test(target) ? `x${grouped(target)}` : target;
}

/** An achieved speed, rounded to a whole number: "x612", "x41,200". */
export function achievedSpeed(achieved: number): string {
  return `x${grouped(String(Math.round(achieved)))}`;
}

const symbols = new Map<string, string>();

/** The currency's symbol, as English writes it: "$" for USD. */
export function currencySymbol(currency: string): string {
  let symbol = symbols.get(currency);
  if (symbol === undefined) {
    symbol =
      new Intl.NumberFormat("en-US", { style: "currency", currency })
        .formatToParts(0)
        .find((p) => p.type === "currency")?.value ?? currency;
    symbols.set(currency, symbol);
  }
  return symbol;
}

/**
 * Amount: the server's decimal string with the currency's symbol and
 * thousands separators, two decimals: "$1,234.50", "−$12.00". The string
 * is rewritten, never computed: decimals past the second are kept when
 * they are not zeros.
 */
export function amount(decimal: string, currency: string): string {
  const m = /^(-?)(\d+)(?:\.(\d+))?$/.exec(decimal);
  if (m === null) throw new RangeError(`not a decimal amount: ${decimal}`);
  const [, sign, units = "", fraction = ""] = m;
  const cents = fraction.padEnd(2, "0").replace(/(?<=^\d{2}\d*?)0+$/, "");
  return `${sign === "-" ? "−" : ""}${currencySymbol(currency)}${grouped(units)}.${cents}`;
}

/**
 * Signed amount: "+" for money in, "−" for money out, from the decimal
 * string's own sign: "+$490.00", "−$600.00"; a zero has no sign.
 */
export function signedAmount(decimal: string, currency: string): string {
  const written = amount(decimal, currency);
  if (written.startsWith("−") || isZeroAmount(decimal)) return written;
  return `+${written}`;
}

/** Whether a server's decimal amount is zero, read from its string: "0.00", "-0.00". */
export function isZeroAmount(decimal: string): boolean {
  return /^-?0+(?:\.0+)?$/.test(decimal);
}

/** The estimate mark's word, after an amount whose row is flagged estimate; null otherwise. */
export function estimateMark(estimate: boolean): string | null {
  return estimate ? messages.formats.estimate : null;
}

/** Percentage: a whole percent, "23%". */
export function percent(value: number): string {
  return `${Math.round(value)}%`;
}

/** A range of percentages, in words: "18 to 31%". */
export function percentRange(min: number, max: number): string {
  return `${Math.round(min)} to ${Math.round(max)}%`;
}

/** A whole number with thousands separators, as a count writes it: "1,250". */
export function wholeNumber(n: number): string {
  return `${n < 0 ? "−" : ""}${grouped(String(Math.abs(Math.round(n))))}`;
}

/**
 * Where a server's decimal amount sits on a chart's axis: a position
 * (presentation, MS §7.3), never written, summed or compared as a figure.
 * The amount itself is always shown as the server's string, by amount().
 */
export function decimalPosition(decimal: string): number {
  if (!/^-?\d+(?:\.\d+)?$/.test(decimal)) throw new RangeError(`not a decimal amount: ${decimal}`);
  return Number.parseFloat(decimal);
}

/**
 * A threshold as the player typed it, read as a number only to list which
 * of an observable's worded values a comparison takes in (screens/
 * alert-rules, Value words); null when it is not a decimal. Never sent,
 * written or judged: the server reads the condition as typed.
 */
export function typedThreshold(value: string): number | null {
  const v = value.trim();
  return /^-?\d+(?:\.\d+)?$/.test(v) ? Number.parseFloat(v) : null;
}

/** A figure the server gives to one decimal, written with it: "2.4", "0.0". */
export function oneDecimal(n: number): string {
  return n.toFixed(1);
}

/** Memory: "2 GB" for a whole number of GB, otherwise "512 MB". */
export function memory(megabytes: number): string {
  return megabytes % 1024 === 0 ? `${megabytes / 1024} GB` : `${megabytes} MB`;
}

/** Counts: "1 customer", "10 customers". */
export function count(n: number, singular: string, plural: string): string {
  return `${grouped(String(n))} ${n === 1 ? singular : plural}`;
}

/** The nouns the Formats count. */
export type Counted = keyof typeof messages.formats.counts;

/**
 * Counts of a noun: "1 account", "120 users", "3 support tickets" (the
 * key "ticket": a customer's, never a bare "ticket"), "4 mentions", "2
 * refunds", "2 spares".
 */
export function countOf(n: number, noun: Counted): string {
  const [singular, plural] = messages.formats.counts[noun];
  return count(n, singular, plural);
}

/**
 * Invoicing: an account's invoicing and payment terms, "Quarterly, net
 * 60"; an invoicing period the UI does not know is written as sent.
 */
export function invoicing(period: string, paymentTermsDays: number): string {
  const p = invoicingParts(period, paymentTermsDays);
  return `${p.lead}${p.invoicing}${p.between}${p.terms}${p.tail}`;
}

/**
 * Invoicing in its parts, for a screen that marks the payment terms as a
 * term or the unknown period as data: the period's words (known false
 * when the UI does not know it, written as sent), the payment terms
 * ("net 60"), and the words around them.
 */
export function invoicingParts(
  period: string,
  paymentTermsDays: number,
): {
  readonly lead: string;
  readonly invoicing: string;
  readonly known: boolean;
  readonly between: string;
  readonly terms: string;
  readonly tail: string;
} {
  const f = messages.formats;
  const words = f.invoicing as Readonly<Record<string, string>>;
  const known = Object.hasOwn(words, period);
  const [lead = "", rest = ""] = f.invoicingTerms.split("{invoicing}");
  const [between = "", tail = ""] = rest.split("{terms}");
  return {
    lead,
    invoicing: known ? (words[period] as string) : period,
    known,
    between,
    terms: fill(f.paymentTerms, { days: grouped(String(paymentTermsDays)) }),
    tail,
  };
}

/**
 * Time left (screens/offers, Time Left): game time from the clock to a
 * deadline, rounded down, "2 d 23 h 14 min left", "23 h 14 min left",
 * "14 min 05 s left", "42 s left", then "deadline reached". Display of two
 * server instants: it decides nothing.
 */
export function timeLeft(deadline: string, clock: string): string {
  const f = messages.formats;
  const ms = Date.parse(deadline) - Date.parse(clock);
  if (Number.isNaN(ms)) throw new RangeError(`not an instant: ${deadline} or ${clock}`);
  const total = Math.floor(ms / 1000);
  if (total <= 0) return f.deadlineReached;
  const d = Math.floor(total / 86_400);
  const h = Math.floor((total % 86_400) / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  if (d > 0) return fill(f.timeLeftDays, { d, h, m });
  if (h > 0) return fill(f.timeLeftHours, { h, m });
  if (m > 0) return fill(f.timeLeftMinutes, { m, s: pad(s) });
  return fill(f.timeLeftSeconds, { s });
}

/**
 * An objective's instant (screens/briefing, Objective Wording): its date,
 * "Mon 2027-02-15", or the minute instant when it is not midnight UTC.
 */
export function objectiveInstant(at: string): string {
  const p = parts(at);
  return p.second === "00:00:00" ? gameDate(at) : minuteInstant(at);
}

/**
 * The objective an outcome's reason names ("objective_failed:1"): its
 * index in the scenario, from 0, and its number as every screen shows it,
 * from 1; null for any other reason.
 */
export function failedObjective(reason: string): { index: number; number: string } | null {
  const m = /^objective_failed:(\d+)$/.exec(reason);
  if (m === null) return null;
  const index = Number(m[1]);
  return { index, number: String(index + 1) };
}

/**
 * A notice field's whole number, as its canonical form writes it ("3"): a
 * count of customers or an objective's index; null when it is not one.
 */
export function wholeField(value: string): number | null {
  return /^\d+$/.test(value) ? Number(value) : null;
}

/**
 * A span of game time in seconds, read in minutes (Formats: Wait): "2 d 6
 * h 18 min", "6 h 18 min", "40 min", "under 1 min" (above zero).
 */
export function span(seconds: number): string {
  const f = messages.formats;
  const total = Math.floor(seconds);
  const d = Math.floor(total / 86_400);
  const h = Math.floor((total % 86_400) / 3600);
  const m = Math.floor((total % 3600) / 60);
  if (d > 0) return fill(f.spanDays, { d, h, m });
  if (h > 0) return fill(f.spanHours, { h, m });
  if (m > 0) return fill(f.spanMinutes, { m });
  return f.spanUnder;
}

/** A lead time in seconds: "10 days", "1 day" when whole days, else as a span. */
export function leadTime(seconds: number): string {
  if (seconds > 0 && seconds % 86_400 === 0) {
    const [one, many] = messages.formats.wholeDays;
    return count(seconds / 86_400, one, many);
  }
  return span(seconds);
}

/**
 * A wait in the rail (Formats: Wait): the server's instant, as a Short time
 * on the clock's game day and a Minute instant otherwise, and the time left
 * to it, " · 40 min left", recomputed from the clock (display only); no
 * time left once the instant is past.
 */
export function wait(instant: string, clock: string): { at: string; left: string | null } {
  const at =
    parts(instant).date === parts(clock).date ? shortTime(instant, clock) : minuteInstant(instant);
  const ms = Date.parse(instant) - Date.parse(clock);
  if (Number.isNaN(ms)) throw new RangeError(`not an instant: ${instant} or ${clock}`);
  if (ms <= 0) return { at, left: null };
  return { at, left: ` · ${fill(messages.formats.waitLeft, { span: span(ms / 1000) })}` };
}

/** Adds whole calendar months, in UTC. */
function addMonths(ms: number, months: number): number {
  const at = new Date(ms);
  at.setUTCMonth(at.getUTCMonth() + months);
  return at.getTime();
}

/**
 * A date's distance from the clock (screens/site, Part Row: More info), in
 * whole years, else whole months, else days, counted between game days:
 * "4 years ago", "in 21 days", "2 months ago", "today" on the clock's game
 * day. Display of two instants: no mark, no judgement.
 */
export function distance(instant: string, clock: string): string {
  const f = messages.formats;
  const day = (ms: number) => ms - (((ms % 86_400_000) + 86_400_000) % 86_400_000);
  const a = day(Date.parse(instant));
  const b = day(Date.parse(clock));
  if (Number.isNaN(a) || Number.isNaN(b))
    throw new RangeError(`not an instant: ${instant} or ${clock}`);
  const from = Math.min(a, b);
  const to = Math.max(a, b);
  if (to === from) return f.today;
  let months = 0;
  while (addMonths(from, months + 1) <= to) months += 1;
  let words: string;
  if (months >= 12) words = count(Math.floor(months / 12), f.years[0], f.years[1]);
  else if (months > 0) words = count(months, f.months[0], f.months[1]);
  else words = count(Math.floor((to - from) / 86_400_000), f.wholeDays[0], f.wholeDays[1]);
  return fill(a < b ? f.distanceAgo : f.distanceIn, { span: words });
}

/**
 * A number field's text (a typed setting, or a count in a server duration
 * such as "14d") read as a number; null when it is not one. For a field the
 * player types and bounds, never for an amount.
 */
export function fieldNumber(text: string | number): number | null {
  const t = String(text).trim();
  return /^\d+(\.\d+)?$/.test(t) ? Number(t) : null;
}
