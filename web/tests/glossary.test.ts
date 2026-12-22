// The glossary (screens/glossary): every key is a lexicon term, and every
// marked term names a key; the term tip and the drawer open and close by
// pointer and by keyboard.
import { readdirSync, readFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { flushPromises, mount, type VueWrapper } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { defineComponent, h, ref } from "vue";
import GlossaryDefinitions from "../src/components/GlossaryDefinitions.vue";
import GlossaryDrawer from "../src/components/GlossaryDrawer.vue";
import TermTip from "../src/components/TermTip.vue";
import { glossary, headTerm, type GlossaryEntry } from "../src/glossary";

// ---- The lexicon test -----------------------------------------------------

interface LexiconTerm {
  /** The forms a key may take to match this term. */
  readonly matches: readonly string[];
  readonly game: boolean;
}

/**
 * The lexicon's Term cells, read as the glossary's matching rule says: bold
 * marks removed, " / " separating forms, a trailing parenthesised qualifier
 * removed or kept; a term marked (later) is left out.
 */
function lexiconTerms(markdown: string): LexiconTerm[] {
  const terms: LexiconTerm[] = [];
  for (const line of markdown.split("\n")) {
    if (!line.startsWith("|") || /^\|\s*(Term\s*\||-)/.test(line)) {
      continue;
    }
    const cell = (line.split("|")[1] ?? "").trim();
    if (cell === "" || cell.includes("**(later)**")) {
      continue;
    }
    const game = cell.includes("**(game)**");
    const plain = cell
      .replace(/\*\*\([^)]*\)\*\*/g, "")
      .replaceAll("**", "")
      .trim();
    const matches = plain.split(" / ").flatMap((form) => {
      const whole = form.trim();
      const bare = whole.replace(/\s*\([^)]*\)$/, "");
      return bare === whole ? [whole] : [whole, bare];
    });
    terms.push({ matches, game });
  }
  return terms;
}

/** The glossary keys that match no lexicon term. */
function keysNotInLexicon(entries: readonly GlossaryEntry[], terms: LexiconTerm[]): string[] {
  return entries
    .map((entry) => entry.key)
    .filter((key) => !terms.some((term) => term.matches.includes(key)));
}

const lexicon = readFileSync(resolve(import.meta.dirname, "../../docs/lexicon.md"), "utf8");

describe("the lexicon test", () => {
  const sample = [
    "| Term | Meaning | Instead of |",
    "|---|---|---|",
    "| held (speed) **(game)** | The speed kept at x1. | |",
    "| resize / scale up (vertical scaling) | Moving a box. | |",
    "| delete (an alert rule) | Removing a rule. | |",
    "| **MRR** | Monthly recurring revenue. | |",
    "| observer **(later)** | Someone who watches. | |",
  ].join("\n");
  const terms = lexiconTerms(sample);
  const key = (k: string): GlossaryEntry => ({
    key: k,
    term: k,
    forms: [],
    definition: "",
    game: false,
  });

  it.each(["held", "held (speed)", "resize", "scale up", "scale up (vertical scaling)", "delete"])(
    "matches %s",
    (k) => {
      expect(keysNotInLexicon([key(k)], terms)).toEqual([]);
    },
  );

  it("matches a term with its bold marks removed", () => {
    expect(keysNotInLexicon([key("MRR")], terms)).toEqual([]);
  });

  it.each(["observer", "scale", "resize / scale up", "hold", "an alert rule", "Term", "---"])(
    "fails on %s, absent from the lexicon",
    (k) => {
      expect(keysNotInLexicon([key(k)], terms)).toEqual([k]);
    },
  );

  it("reads the (game) mark", () => {
    expect(terms.map((term) => term.game)).toEqual([true, false, false, false]);
  });

  // @test-link [[rule_on_screen_definitions_from_lexicon]]
  it("passes on the real lexicon", () => {
    expect(keysNotInLexicon(glossary, lexiconTerms(lexicon))).toEqual([]);
  });

  it("marks a game term as the lexicon does", () => {
    const terms = lexiconTerms(lexicon);
    const differing = glossary
      .filter((entry) => {
        const term = terms.find((t) => t.matches.includes(entry.key));
        return term !== undefined && term.game !== entry.game;
      })
      .map((entry) => entry.key);
    expect(differing).toEqual([]);
  });

  // v0.3 MS §14 item 10 and §18 item 11: every new term in the on-screen
  // glossary (screens/glossary, Glossary Entries), from the lexicon.
  it("holds every term v0.3 shows, from the lexicon", () => {
    const v03 = [
      "account",
      "acquisition",
      "billing date",
      "contract segment",
      "contract value",
      "estimate",
      "invoice",
      "local time",
      "marketing push",
      "offer",
      "outlook",
      "payment terms",
      "payroll",
      "prospect",
      "receivable",
      "refund",
      "renewal",
      "self-serve",
      "signal",
      "social mentions, social spike",
      "support ticket",
      "term",
      "user",
    ];
    const keys = glossary.map((entry) => entry.key);
    expect(v03.filter((key) => !keys.includes(key))).toEqual([]);
    expect(keysNotInLexicon(glossary, lexiconTerms(lexicon))).toEqual([]);
  });

  // v0.4 MS §16 item 11: every new term in the on-screen glossary
  // (screens/glossary, Glossary Entries: Sites and hardware entries), from
  // the lexicon.
  it("holds every term v0.4 shows, from the lexicon", () => {
    const v04 = [
      "asset inventory",
      "attended",
      "business hours",
      "contractor",
      "degraded",
      "failure curve",
      "failure rate",
      "failure-rate preset",
      "hardware purchase",
      "install date",
      "internet line",
      "known incident",
      "landlord",
      "lead time",
      "lost array",
      "network outage",
      "next business day",
      "no fault found",
      "office",
      "offline",
      "on site",
      "part",
      "part model",
      "parts shortage, scarce parts",
      "power cut",
      "power supply",
      "RAID, array",
      "rebuild",
      "remote hands",
      "repair ticket",
      "runtime",
      "service fee",
      "service life, expected retirement date",
      "shared premises",
      "shop",
      "site",
      "spare",
      "supplier",
      "supplier interface",
      "support contract",
      "switch",
      "travel cost",
      "unrecoverable read error",
      "unreachable",
      "UPS",
    ];
    const keys = glossary.map((entry) => entry.key);
    expect(v04.filter((key) => !keys.includes(key))).toEqual([]);
    expect(keysNotInLexicon(glossary, lexiconTerms(lexicon))).toEqual([]);
  });

  it("tells a support ticket from a repair ticket: neither takes the bare ticket as a form", () => {
    const support = glossary.find((entry) => entry.key === "support ticket");
    const repair = glossary.find((entry) => entry.key === "repair ticket");
    expect(support?.forms).toEqual(["support tickets"]);
    expect(repair?.forms).toEqual(["repair tickets"]);
    for (const entry of glossary) {
      expect(entry.forms, entry.key).not.toContain("ticket");
      expect(entry.forms, entry.key).not.toContain("tickets");
    }
  });

  it("holds each key once, with its words", () => {
    const keys = glossary.map((entry) => entry.key);
    expect(new Set(keys).size).toBe(keys.length);
    for (const entry of glossary) {
      expect(entry.term).not.toBe("");
      expect(entry.definition).not.toBe("");
    }
  });
});

// ---- The marking test -----------------------------------------------------

function sources(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((item) => {
    const path = join(dir, item.name);
    if (item.isDirectory()) {
      return sources(path);
    }
    return /\.(vue|ts)$/.test(item.name) ? [path] : [];
  });
}

describe("the marking test", () => {
  // @test-link [[rule_on_screen_definitions_from_lexicon]]
  it("finds every marked term in the glossary", () => {
    const keys = new Set(glossary.map((entry) => entry.key));
    const marked: string[] = [];
    for (const file of sources(resolve(import.meta.dirname, "../src"))) {
      const text = readFileSync(file, "utf8");
      for (const match of text.matchAll(/(?<![:\w-])data-term="([^"]+)"/g)) {
        marked.push(match[1] ?? "");
      }
      for (const match of text.matchAll(/<TermTip\b[^>]*?\sterm="([^"]+)"/g)) {
        marked.push(match[1] ?? "");
      }
    }
    expect(marked.filter((key) => !keys.has(key))).toEqual([]);
  });
});

// ---- The term tip -----------------------------------------------------------

// ux D88: a capital first letter, unless the term is cased on purpose.
describe("a term's capital first letter", () => {
  it.each([
    ["alert rule", "Alert rule"],
    ["p95 latency", "P95 latency"],
    ["vCPU", "vCPU"],
    ["MRR", "MRR"],
    ["Apdex", "Apdex"],
    ["x", "X"],
    ["", ""],
  ])("shows %j as %j", (term, shown) => {
    expect(headTerm(term)).toBe(shown);
  });
});

describe("the term tip", () => {
  let wrapper: VueWrapper;

  beforeEach(() => {
    vi.useFakeTimers();
    wrapper = mount(
      defineComponent(
        () => () =>
          h("div", [
            h(TermTip, { term: "alert rule" }, () => "Alert rules"),
            h(TermTip, { term: "box" }, () => "box"),
            h("button", { id: "elsewhere" }, "elsewhere"),
          ]),
      ),
      { attachTo: document.body },
    );
  });

  afterEach(() => {
    wrapper.unmount();
    vi.useRealTimers();
  });

  const terms = () => wrapper.findAll("button.term");
  const tips = () => document.body.querySelectorAll(".tip");

  // @test-link [[rule_ui_accessibility]]
  it("is a button around the term's words, described by its definition", () => {
    const term = terms()[0]!;
    expect(term.text()).toBe("Alert rules");
    expect(term.attributes("type")).toBe("button");
    expect(term.attributes("data-term")).toBe("alert rule");
    expect(term.attributes("aria-describedby")).toBe("glossary-def-alert-rule");
    expect(term.attributes("aria-expanded")).toBe("false");
  });

  it("opens on hover after the delay, and closes once the pointer has left", async () => {
    const term = terms()[0]!;
    await term.trigger("pointerenter");
    expect(tips().length).toBe(0);
    vi.runAllTimers();
    await flushPromises();
    expect(tips().length).toBe(1);
    expect(term.attributes("aria-expanded")).toBe("true");
    const tip = tips()[0]!;
    expect(tip.getAttribute("aria-hidden")).toBe("true");
    expect(tip.querySelector(".tip-term")?.textContent).toBe("Alert rule");
    expect(tip.textContent).toContain(glossary.find((e) => e.key === "alert rule")!.definition);
    expect(tip.querySelector(".tip-note")).toBeNull();

    // Onto the tip: it stays.
    await term.trigger("pointerleave");
    tip.dispatchEvent(new Event("pointerenter"));
    vi.runAllTimers();
    await flushPromises();
    expect(tips().length).toBe(1);

    // Off the tip: it closes after the grace.
    tip.dispatchEvent(new Event("pointerleave"));
    await flushPromises();
    expect(tips().length).toBe(1);
    vi.runAllTimers();
    await flushPromises();
    expect(tips().length).toBe(0);
    expect(term.attributes("aria-expanded")).toBe("false");
  });

  it("notes a game term as the game's own word", async () => {
    await terms()[1]!.trigger("click");
    expect(tips()[0]!.querySelector(".tip-term")?.textContent).toBe("Box");
    expect(tips()[0]!.querySelector(".tip-note")?.textContent).toBe(
      "This game's word, not the trade's.",
    );
  });

  it("is pinned by a click, stays when the pointer leaves, and unpins on a second", async () => {
    const term = terms()[0]!;
    await term.trigger("pointerenter");
    await term.trigger("click");
    expect(tips().length).toBe(1);
    await term.trigger("pointerleave");
    vi.runAllTimers();
    await flushPromises();
    expect(tips().length).toBe(1);
    await term.trigger("click");
    expect(tips().length).toBe(0);
  });

  it("closes a pinned tip on a click outside it", async () => {
    await terms()[0]!.trigger("click");
    expect(tips().length).toBe(1);
    // A click on the tip keeps it.
    tips()[0]!.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true }));
    await flushPromises();
    expect(tips().length).toBe(1);
    document
      .getElementById("elsewhere")!
      .dispatchEvent(new PointerEvent("pointerdown", { bubbles: true }));
    await flushPromises();
    expect(tips().length).toBe(0);
  });

  it("shows one tip at a time", async () => {
    await terms()[0]!.trigger("click");
    await terms()[1]!.trigger("click");
    expect(tips().length).toBe(1);
    expect(terms()[0]!.attributes("aria-expanded")).toBe("false");
    expect(terms()[1]!.attributes("aria-expanded")).toBe("true");
  });

  // @test-link [[rule_ui_accessibility]]
  it("opens on keyboard focus, is pinned by Enter, and closes on Escape with focus kept", async () => {
    const term = terms()[0]!;
    (term.element as HTMLButtonElement).focus();
    await flushPromises();
    expect(tips().length).toBe(1);

    // Enter: the button's click, as the browser sends it.
    await term.trigger("keydown", { key: "Enter" });
    await term.trigger("click");
    expect(term.attributes("aria-expanded")).toBe("true");

    document.activeElement!.dispatchEvent(
      new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
    );
    await flushPromises();
    expect(tips().length).toBe(0);
    expect(document.activeElement).toBe(term.element);

    // It stays closed while the pointer comes and goes on the focused term…
    await term.trigger("pointerenter");
    vi.runAllTimers();
    await flushPromises();
    expect(tips().length).toBe(0);

    // …until focus leaves and comes back.
    (term.element as HTMLButtonElement).blur();
    (term.element as HTMLButtonElement).focus();
    await flushPromises();
    expect(tips().length).toBe(1);
  });

  it("closes on blur", async () => {
    const term = terms()[0]!;
    (term.element as HTMLButtonElement).focus();
    await term.trigger("click");
    expect(tips().length).toBe(1);
    (document.getElementById("elsewhere") as HTMLButtonElement).focus();
    await flushPromises();
    expect(tips().length).toBe(0);
  });

  it("is plain words for a key the glossary lacks", () => {
    const plain = mount(TermTip, { props: { term: "no such term" }, slots: { default: "words" } });
    expect(plain.find("button").exists()).toBe(false);
    expect(plain.text()).toBe("words");
  });
});

describe("the hidden definitions", () => {
  it("hold one definition per entry, under its id", () => {
    const wrapper = mount(GlossaryDefinitions);
    expect(wrapper.classes()).toContain("visually-hidden");
    expect(wrapper.findAll("span").length).toBe(glossary.length);
    expect(wrapper.find("#glossary-def-alert-rule").text()).toBe(
      glossary.find((e) => e.key === "alert rule")!.definition,
    );
    expect(wrapper.find("#glossary-def-MRR").exists()).toBe(true);
  });
});

// ---- The glossary drawer ----------------------------------------------------

describe("the glossary drawer", () => {
  // The top bar's "Terms" button and the drawer, as the game screen holds
  // them: Terms toggles it, and takes focus back when it closes.
  const Host = defineComponent(() => {
    const open = ref(false);
    const terms = ref<HTMLButtonElement | null>(null);
    const close = () => {
      open.value = false;
      terms.value?.focus();
    };
    return () =>
      h("div", [
        h(
          "button",
          {
            ref: terms,
            id: "terms",
            "aria-expanded": open.value ? "true" : "false",
            "aria-controls": "drawer-glossary",
            onClick: () => (open.value ? close() : (open.value = true)),
          },
          "Terms",
        ),
        open.value ? h(GlossaryDrawer, { onClose: close }) : null,
      ]);
  });

  let wrapper: VueWrapper;
  beforeEach(() => {
    wrapper = mount(Host, { attachTo: document.body });
  });
  afterEach(() => wrapper.unmount());

  const drawer = () => wrapper.find("#drawer-glossary");
  const input = () => wrapper.find<HTMLInputElement>("#drawer-glossary input");

  async function openDrawer() {
    await wrapper.find("#terms").trigger("click");
    await flushPromises();
  }

  // @test-link [[rule_ui_accessibility]]
  it("opens on Terms with focus on the filter, as a non-modal dialog", async () => {
    await openDrawer();
    expect(drawer().attributes("role")).toBe("dialog");
    expect(drawer().attributes("aria-modal")).toBe("false");
    const headingId = drawer().attributes("aria-labelledby")!;
    expect(wrapper.find(`[id="${headingId}"]`).text()).toBe("Terms");
    expect(document.activeElement).toBe(input().element);
    expect(input().attributes("type")).toBe("text");
    expect(input().attributes("autocomplete")).toBe("off");
    const label = wrapper.find("#drawer-glossary label");
    expect(label.text()).toBe("Filter terms");
    expect(label.attributes("for")).toBe(input().attributes("id"));
    expect(wrapper.find(".drawer-body").attributes("tabindex")).toBe("0");
    expect(wrapper.find(".drawer-body").attributes("aria-label")).toBe("Terms list");
  });

  it("lists every term in order, with the game's words marked", async () => {
    await openDrawer();
    const dts = wrapper.findAll("dt");
    expect(dts.length).toBe(glossary.length);
    const shown = dts.map((dt) => dt.text().replace(" (this game's word)", ""));
    const order = [...shown].sort((a, b) => a.localeCompare(b, "en", { sensitivity: "base" }));
    expect(shown).toEqual(order);
    expect(shown[0]).toBe("3-2-1 rule");
    expect(shown[1]).toBe("Account");
    expect(
      wrapper
        .findAll("dt")
        .find((dt) => dt.text().startsWith("Box"))!
        .text(),
    ).toBe("Box (this game's word)");
    expect(wrapper.find(".field-hint").text()).toBe(`${glossary.length} terms`);
    expect(wrapper.find("dd").text()).toBe(
      glossary.find((e) => e.key === "3-2-1 rule")!.definition,
    );
    expect(wrapper.find("#drawer-glossary .term").exists()).toBe(false);
  });

  it("filters on the term and its forms, case ignored, not on definitions", async () => {
    await openDrawer();
    await input().setValue("ACKNOWLEDGED");
    expect(wrapper.findAll("dt").map((dt) => dt.text())).toEqual(["Acknowledge"]);
    expect(wrapper.find(".field-hint").text()).toBe(`1 of ${glossary.length} terms`);

    await input().setValue("vcpus");
    expect(wrapper.findAll("dt").map((dt) => dt.text())).toEqual(["vCPU"]);

    // "whisker" is only in a definition.
    await input().setValue("whisker");
    expect(wrapper.find("dl").exists()).toBe(false);
    expect(wrapper.find(".empty-state").text()).toBe("No term matches “whisker”.");
    expect(wrapper.find(".field-hint").text()).toBe(`0 of ${glossary.length} terms`);
  });

  it("closes on Close, returning focus to Terms, and reopens unfiltered", async () => {
    await openDrawer();
    await input().setValue("box");
    await wrapper.find(".drawer-head button").trigger("click");
    await flushPromises();
    expect(drawer().exists()).toBe(false);
    expect(document.activeElement).toBe(wrapper.find("#terms").element);
    await openDrawer();
    expect(input().element.value).toBe("");
    expect(wrapper.findAll("dt").length).toBe(glossary.length);
  });

  it("closes on Escape anywhere in it", async () => {
    await openDrawer();
    await wrapper.find(".drawer-body").trigger("keydown", { key: "Escape" });
    await flushPromises();
    expect(drawer().exists()).toBe(false);
    expect(document.activeElement).toBe(wrapper.find("#terms").element);
  });

  it("closes on Terms again", async () => {
    await openDrawer();
    await wrapper.find("#terms").trigger("click");
    await flushPromises();
    expect(drawer().exists()).toBe(false);
    expect(wrapper.find("#terms").attributes("aria-expanded")).toBe("false");
  });
});
