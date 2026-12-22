// The words of a part row and its repair form (screens/site, Part Row and
// Repair Form), shared by the Site tab and the Box tab: a part's name, its
// model facts, its status, its disclosed failure curve, a doer and the
// form's summary. Every figure is the server's (a model's facts, a doer's
// delay and cost, a price, a lead time), written and never computed; a null
// status is "not known", never working.
// @spec-link [[specification_ui_v04_screen_slots]]
// @spec-link [[req_ui_sites_and_hardware]]
import type { ActionEntry } from "./actions";
import { amount, count, countOf, isZeroAmount, span, wholeNumber } from "./format";
import { boxLabel } from "./boxes";
import type { HardwarePart, ShopModel } from "./hardware";
import { siteLabel, supplierOf } from "./hardware";
import { fill, messages } from "./messages";
import { DAY_SECONDS } from "./time";
import type { State } from "./api/types.gen";

const p = messages.parts;
const r = messages.repair;

/**
 * A free place a part may be installed in, with its install_part entry:
 * a site's (its switch, lines, UPS), or a box's free power supply bay.
 */
export interface FreePlace {
  readonly site: string;
  /** The box whose bay is free; absent for a place on the site itself. */
  readonly box?: string;
}

/** A part's row name: its kind word and id, "Disk d1"; an unknown kind shows its id. */
export function partName(part: Pick<HardwarePart, "kind" | "id">): string {
  const kind = p.kinds[part.kind];
  return kind === undefined ? part.id : fill(p.name, { kind, id: part.id });
}

/** A part's kind word as its own words, "Disk", and the rest of the name, " d1". */
export function nameParts(part: Pick<HardwarePart, "kind" | "id">): {
  kind: string | null;
  rest: string;
} {
  const kind = p.kinds[part.kind];
  if (kind === undefined) return { kind: null, rest: part.id };
  const [before = "", after = ""] = p.name.split("{kind}");
  return { kind, rest: `${before}${after.replace("{id}", part.id)}` };
}

const KIND_TERMS: Readonly<Record<string, string>> = {
  disk: "disk",
  psu: "power supply",
  switch: "switch",
  isp_line: "internet line",
  ups: "UPS",
};

/** The glossary key of a part kind's word; undefined for a kind the glossary does not hold. */
export function kindTerm(kind: string): string | undefined {
  return KIND_TERMS[kind];
}

/** A free place's row name: "Free place on The office", "Free power supply bay in App server". */
export function placeName(place: FreePlace, state: Pick<State, "boxes" | "sites"> | null): string {
  if (place.box !== undefined) {
    return fill(p.freeBay, { box: boxLabel(state, place.box) });
  }
  return fill(p.freePlace, { site: siteLabel(state, place.site) });
}

/** Whether the part is the landlord's gear: a landlord's supplier covers it. */
export function isLandlords(state: Pick<State, "suppliers"> | null, part: string): boolean {
  return (state?.suppliers ?? []).some(
    (s) => s.kind === "landlord" && s.covers.parts.includes(part),
  );
}

/** The model facts a row or an option writes figures from. */
type Facts = Pick<
  HardwarePart,
  "kind" | "capacity_gb" | "medium" | "runtime" | "class" | "provider"
> & {
  readonly monthly?: string | null;
};

/**
 * A model's figures by kind: a disk "4,000 GB · HDD", a UPS "50 min
 * runtime", an internet line "Pro · Fibrelink · $70.00 a month" (no
 * provider on the landlord's line, no fee when it pays none); null for a
 * power supply, a switch and any other kind.
 */
// @spec-link [[rule_part_shows_its_model_facts]]
export function modelFigures(facts: Facts, currency: string, landlords = false): string | null {
  const figures: string[] = [];
  switch (facts.kind) {
    case "disk":
      diskFigures(facts, figures);
      break;
    case "ups":
      if (facts.runtime !== undefined) figures.push(fill(p.runtime, { span: span(facts.runtime) }));
      break;
    case "isp_line":
      lineFigures(facts, currency, landlords, figures);
      break;
  }
  return figures.length === 0 ? null : figures.join(p.figures);
}

/** A disk's figures, onto figures: its capacity, then its medium. */
function diskFigures(facts: Facts, figures: string[]): void {
  if (facts.capacity_gb !== undefined) {
    figures.push(fill(p.capacity, { gb: wholeNumber(facts.capacity_gb) }));
  }
  if (facts.medium !== undefined) figures.push(p.media[facts.medium] ?? facts.medium);
}

/** An internet line's figures, onto figures: its class, its provider, its fee. */
// @spec-link [[rule_part_shows_its_model_facts]]
function lineFigures(facts: Facts, currency: string, landlords: boolean, figures: string[]): void {
  if (facts.class !== undefined) figures.push(p.classes[facts.class] ?? facts.class);
  if (facts.provider !== undefined && !landlords) figures.push(facts.provider);
  if (facts.monthly !== undefined && facts.monthly !== null) {
    figures.push(fill(p.monthly, { amount: amount(facts.monthly, currency) }));
  }
}

/** A status chip: "● WORKING", "◆ FAILED", "? NOT KNOWN" for null, never working. */
// @spec-link [[rule_ui_holds_no_rule]]
export function statusChip(status: string | null): { readonly cls: string; readonly text: string } {
  if (status === "working") return { cls: "chip-ok", text: p.status.working as string };
  if (status === "failed") return { cls: "chip-crit", text: p.status.failed as string };
  if (status === null) return { cls: "chip-unknown", text: p.statusUnknown };
  // A status the UI does not know: as sent, never as working.
  return { cls: "chip-unknown", text: status.replaceAll("_", " ").toUpperCase() };
}

type Curve = NonNullable<HardwarePart["failure_curve"]>;

const YEAR = 365 * DAY_SECONDS;

/** A band's age in years, as the catalogue writes it (a year of 365 days). */
function years(seconds: number): string {
  const y = seconds / YEAR;
  return Number.isInteger(y) ? String(y) : y.toFixed(2).replace(/\.?0+$/, "");
}

/** A curve's rate in its unit: "1.3% a year", "1 outage a year". */
function curveRate(unit: Curve["unit"] | string, rate: number): string {
  if (unit === "per_year") return count(rate, p.curvePerYear[0], p.curvePerYear[1]);
  return fill(p.curveAfr, { rate: String(rate) });
}

/**
 * A disclosed failure curve's rows, one per band: "Age 0–8 years" and
 * "1.3% a year"; a curve of one band from age 0 has no age, its rate alone
 * ("1 outage a year").
 */
export function curveRows(curve: Curve): { readonly age: string | null; readonly rate: string }[] {
  const bands = curve.bands;
  if (bands.length === 1 && bands[0]?.from === 0) {
    return [{ age: null, rate: curveRate(curve.unit, bands[0].rate) }];
  }
  return bands.map((band, i) => {
    const next = bands[i + 1];
    const age =
      next === undefined
        ? fill(p.curveAgeFrom, { from: years(band.from) })
        : fill(p.curveAge, { from: years(band.from), to: years(next.from) });
    return { age, rate: curveRate(curve.unit, band.rate) };
  });
}

/** The words an open_ticket entry's supplier goes by, from the view's suppliers. */
export function ticketSupplier(state: Pick<State, "suppliers"> | null, entry: ActionEntry) {
  const id = entry.supplier?.id ?? "";
  const supplier = supplierOf(state, id);
  return {
    id,
    label: supplier?.label ?? entry.supplier?.label ?? id,
    clock: supplier?.clock ?? null,
  };
}

// --- The repair form ------------------------------------------------------------

/** An enum value of the listing: a model or a doer. */
export type Choice = NonNullable<ActionEntry["params"][string]["values"]>[number];

/** The entry's models, in the listing's order. */
export function modelChoices(entry: ActionEntry): Choice[] {
  return entry.params.model?.values ?? [];
}

/** The entry's doers, in the listing's order, the default first; none for a line's subscription. */
export function doerChoices(entry: ActionEntry): Choice[] {
  return entry.params.by?.values ?? [];
}

/** A model in a sentence, with its article: "a 4 TB NAS hard drive", "an 8-port switch". */
export function withArticle(label: string): string {
  return fill(/^(?:[aeiou]|8|11(?!\d)|18(?!\d))/i.test(label) ? r.an : r.a, { model: label });
}

/** A doer's who: "You, on site", "You, after travelling", "Remote hands", "Contractor", an unknown one as sent. */
// @spec-link [[rule_who_acts_on_a_repair]]
export function doerWho(by: string, onSite: boolean): string {
  if (by === "self") return onSite ? r.selfOnSite : r.selfAway;
  return r.who[by] ?? by;
}

/** A doer's when, the server's delay: "now", "in 40 min". */
export function doerWhen(delay: number | undefined): string {
  return delay === undefined || delay <= 0 ? r.now : fill(r.inSpan, { span: span(delay) });
}

/** A doer's cost, the server's: "no cost" for zero, "$40.00". */
export function doerCost(cost: string | undefined, currency: string): string {
  return cost === undefined || isZeroAmount(cost) ? r.noCost : amount(cost, currency);
}

/**
 * A replacement's option: the model's label and figures from its model
 * facts, then the spares on the site's shelf, "4 TB NAS hard drive ·
 * 4,000 GB · 1 spare"; a line its monthly fee from the listing, "Pro
 * internet line · $70.00 a month".
 */
export function modelOption(
  choice: Choice,
  facts: ShopModel | undefined,
  spares: number,
  currency: string,
): string {
  const label = choice.label ?? facts?.label ?? choice.id;
  const words = [label];
  if (facts?.kind === "isp_line") {
    if (choice.price !== undefined) {
      words.push(fill(p.monthly, { amount: amount(choice.price, currency) }));
    }
    return words.join(p.figures);
  }
  // A disk's option names its capacity alone; a UPS its runtime.
  let figures: string | null = null;
  if (facts?.kind === "disk") {
    figures =
      facts.capacity_gb === undefined
        ? null
        : modelFigures({ kind: "disk", capacity_gb: facts.capacity_gb }, currency);
  } else if (facts !== undefined) {
    figures = modelFigures(facts, currency);
  }
  if (figures !== null) words.push(figures);
  words.push(spares === 0 ? r.noSpare : countOf(spares, "spare"));
  return words.join(p.figures);
}

/** What the form's summary says. */
export interface SummaryInput {
  readonly kind: "swap" | "install";
  readonly by: Choice;
  /** The player is on the form's site. */
  readonly onSite: boolean;
  /** The part swapped, by its row name. */
  readonly part?: string;
  readonly model: string;
  /** Where a part is installed: the site's label, or the box's. */
  readonly site: string;
  readonly box?: string;
  readonly currency: string;
}

/**
 * The summary sentence, restating the choice with the server's delay and
 * cost: "Remote hands swap Disk d1 for a 4 TB NAS hard drive now, for
 * $40.00."; "You travel to The office and swap … on arrival, in 40 min,
 * for $6.00."
 */
export function summary(s: SummaryInput): string {
  const model = withArticle(s.model);
  const what =
    s.kind === "swap"
      ? fill(r.swapWhat, { part: s.part ?? "", model })
      : fill(r.installWhat, {
          model,
          place:
            s.box === undefined ? fill(r.onSite, { site: s.site }) : fill(r.inBox, { box: s.box }),
        });
  const verbs = s.kind === "swap" ? r.swapVerb : r.installVerb;
  const plural = r.plural.includes(s.by.id);
  const verb = plural ? verbs[0] : verbs[1];
  const cost =
    s.by.cost === undefined || isZeroAmount(s.by.cost)
      ? r.atNoCost
      : fill(r.forCost, { amount: amount(s.by.cost, s.currency) });
  const when = doerWhen(s.by.delay);
  if (s.by.id === "self" && !s.onSite) {
    return fill(r.travel, { site: s.site, verb: verbs[0], what, when, cost });
  }
  const who = r.subject[s.by.id] ?? s.by.id;
  return fill(r.act, { who, verb, what, when, cost });
}
