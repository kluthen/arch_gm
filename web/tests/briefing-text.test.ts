// A briefing's paragraphs (screens/briefing, Paragraphs; screens/home,
// Opening; ux D103), on first-server's briefing as its author hard-wrapped
// it: a single line break is a soft wrap, blank lines part paragraphs.
// @test-link [[rule_game_created_only_on_start]]
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";
import { briefingOpening, briefingParagraphs } from "../src/briefingText";
import BriefingBody from "../src/components/BriefingBody.vue";
import HomeView from "../src/views/HomeView.vue";

/** first-server's briefing, its literal block read from scenario.yaml. */
function firstServerBriefing(): string {
  const yaml = readFileSync(
    resolve(process.cwd(), "../scenarios/first-server/scenario.yaml"),
    "utf8",
  ).split("\n");
  const at = yaml.indexOf("briefing: |");
  expect(at).toBeGreaterThanOrEqual(0);
  const block: string[] = [];
  for (const line of yaml.slice(at + 1)) {
    if (line !== "" && !line.startsWith("  ")) break;
    block.push(line.slice(2));
  }
  return block.join("\n").replace(/\n+$/, "\n");
}

const first = firstServerBriefing();

const paragraphOne =
  "You run Atelier Planning, a scheduling and invoicing service for small " +
  "architecture practices around Lyon. Ten practices pay EUR 39 a month " +
  "each. They work in office hours, Monday to Friday, on Lyon time " +
  "(UTC+01:00), and they expect the service to be there when they open " +
  "it. A practice that is unhappy with the service cancels its " +
  "subscription; a happy one tells its peers.";

describe("a briefing's paragraphs", () => {
  it("part first-server's briefing at its blank lines, each soft wrap one space", () => {
    expect(first).toContain("small\narchitecture");
    const ps = briefingParagraphs(first);
    expect(ps).toHaveLength(4);
    expect(ps[0]).toBe(paragraphOne);
    expect(ps[3]).toBe(
      "Objectives: stay in business until 22 March 2027, and keep at least eight of your ten practices.",
    );
    for (const p of ps) expect(p).not.toMatch(/\n| {2}/);
  });

  it("make a line break and the spaces around it one space, several blank lines one break", () => {
    expect(briefingParagraphs("a  \n  b\t\n\tc\r\nd\n \n\t\n\ne\n")).toEqual(["a b c d", "e"]);
    expect(briefingParagraphs("\n\n  only  \n\n")).toEqual(["only"]);
    expect(briefingParagraphs("")).toEqual([]);
  });

  it("give home's opening one line break per paragraph break, spaces for soft wraps", () => {
    const opening = briefingOpening(first);
    expect(opening.split("\n")).toEqual(briefingParagraphs(first));
    expect(opening.startsWith(paragraphOne + "\nThe service runs")).toBe(true);
  });
});

describe("the briefing's text", () => {
  it("shows one p per paragraph, soft wraps as spaces, on the page and in the drawer", () => {
    const body = mount(BriefingBody, {
      props: {
        briefing: first,
        objectives: [],
        scenario: { currency: "EUR", start: "2027-03-01T00:00:00Z", end: "2027-03-22T00:00:00Z" },
        part: "text",
      },
    });
    const ps = body.findAll(".prose p");
    expect(ps.map((p) => p.element.textContent)).toEqual(briefingParagraphs(first));
    for (const p of ps) expect(p.classes()).not.toContain("pre-line");
  });
});

describe("home's opening", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("keeps pre-line, one line break per paragraph break", async () => {
    const scenario = {
      id: "first-server",
      title: "Ten customers, one server",
      start: "2027-01-04T00:00:00Z",
      end: "2027-03-22T00:00:00Z",
      currency: "EUR",
      briefing: first,
      objectives: [],
    };
    vi.stubGlobal(
      "fetch",
      vi.fn(async (path: string) =>
        Response.json(
          path === "/v1/scenarios" ? { api: 1, scenarios: [scenario] } : { api: 1, games: [] },
        ),
      ),
    );
    const home = mount(HomeView);
    await flushPromises();
    const opening = home.find("p.line-clamp-3.pre-line");
    expect(opening.element.textContent).toBe(briefingOpening(first));
    home.unmount();
  });
});
