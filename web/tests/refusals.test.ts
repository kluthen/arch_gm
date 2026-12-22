// Every refusal in words (flows/connection, Refusals in Words): each code
// of the API's error list has its design words, or the unknown refusal's
// where the design says so; an unknown code shows the server's message.
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { fill, messages } from "../src/messages";
import { diskTooSmallContext, refusalWords, wordings, type RefusalContext } from "../src/refusals";
import { uiMoreBoxesListing } from "./ui-more-boxes";

// The API's error codes, as the server's generated schema lists them.
const schema = JSON.parse(
  readFileSync(resolve(import.meta.dirname, "../../schema/api-v1.schema.json"), "utf8"),
) as { $defs: { error: { properties: { code: { enum: string[] } } } } };
const codes = schema.$defs.error.properties.code.enum;

const words = (text: string) => ({ kind: "words", text });
const unknown = (message: string, code?: string) =>
  code === undefined
    ? { kind: "words", text: `The server refused this: ${message}` }
    : {
        kind: "words",
        text: `The server refused this: ${message}`,
        codeText: `(code: ${code})`,
      };

function refuse(code: string, context: RefusalContext = {}, path?: string) {
  return refusalWords({ code, message: "the server's message", path }, context);
}

describe("the API's error list", () => {
  it("holds the codes of v0.1 and v0.2, and v0.5's disk_too_small and policy codes", () => {
    expect(codes).toContain("action_unavailable");
    expect(codes).toContain("no_such_lease");
    expect(codes).toContain("shutting_down");
    expect(codes).toContain("disk_too_small");
    expect(codes).toContain("policy_exists");
    expect(codes).toContain("too_many_policies");
    expect(codes).toContain("box_down");
    expect(codes).toContain("no_room");
    expect(codes).toContain("restore_running");
    expect(codes).toContain("hardware_work");
    expect(codes.length).toBe(31);
  });

  // @test-link [[module_ui_words]]
  it("is worded code by code, and nothing else is", () => {
    expect(Object.keys(wordings).sort()).toEqual([...codes].sort());
  });
});

describe("each code's words", () => {
  const msg = "the server's message";

  // The words the design gives each code, with the context it needs.
  const cases: [string, RefusalContext, string | undefined, object][] = [
    ["action_unavailable", {}, undefined, words("This action is not available now.")],
    [
      "invalid_params",
      {},
      "until",
      words("The game is already past this instant. Choose a later one."),
    ],
    ["invalid_params", {}, "rule", words(`The server did not accept this rule id: ${msg}`)],
    ["invalid_params", {}, "scenario", words("This scenario is no longer on the server.")],
    [
      "invalid_params",
      {},
      "params.size",
      words(`The server did not accept these settings: ${msg}`),
    ],
    [
      "already_pending",
      { op: "box-action", box: "app server" },
      undefined,
      words(
        "Another action on app server was accepted in this same game second. Wait for it to show, then try again if you still need to.",
      ),
    ],
    [
      "already_pending",
      { op: "alert-action", rule: "cpu-high" },
      undefined,
      words(
        "Another change to rule cpu-high was accepted in this same game second. Wait for it to show, then try again if you still need to.",
      ),
    ],
    ["too_large", {}, undefined, words("The request was too large for the server to read.")],
    [
      "invalid_request",
      {},
      undefined,
      words(
        `The server could not read the request. This is a fault in the interface; please report it with this message: ${msg}`,
      ),
    ],
    [
      "speed_held",
      {},
      "speed",
      { kind: "held", text: "The speed is held at x1 by a firing alert." },
    ],
    ["invalid_speed", {}, "speed", words(`The server did not accept this speed: ${msg}`)],
    [
      "not_joined",
      {},
      undefined,
      words("Nobody is playing this game now, so it cannot be changed."),
    ],
    ["already_joined", {}, undefined, words("Someone else is already playing this game.")],
    [
      "already_joined",
      { op: "join-game" },
      undefined,
      words("Someone else joined this game first. You are watching it."),
    ],
    ["game_ended", {}, undefined, words("This game has ended.")],
    ["forbidden_origin", {}, undefined, { kind: "wrong-address" }],
    ["no_such_lease", {}, undefined, { kind: "game-left" }],
    [
      "invalid_condition",
      {},
      "condition",
      words(`The server could not read this condition: ${msg}`),
    ],
    [
      "unknown_observable",
      { observable: "app.queue" },
      undefined,
      words("This game does not show app.queue, so a rule cannot watch it."),
    ],
    [
      "rule_exists",
      { rule: "cpu-high" },
      undefined,
      words("A rule called cpu-high already exists. Choose another id, or delete that rule first."),
    ],
    [
      "too_many_rules",
      { limit: 32 },
      undefined,
      words("This game already has 32 rules, the most it can hold. Delete one to set another."),
    ],
    ["no_such_rule", { rule: "cpu-high" }, undefined, words("Rule cpu-high no longer exists.")],
    [
      "disk_too_small",
      { op: "box-action", box: "Main database", size: "db-1", disk: "20 GB" },
      "params.size",
      words(
        "The data on Main database does not fit on db-1's 20 GB disk. Choose a size with a larger disk.",
      ),
    ],
    [
      "box_down",
      { box: "Main database" },
      undefined,
      words(
        "Main database is down, so it cannot take a restore of its data now. Restore once it is up.",
      ),
    ],
    [
      "no_room",
      { box: "Main database", into: "Backup database" },
      "into",
      words("Backup database has no room for this copy. Choose another box."),
    ],
    [
      "restore_running",
      { box: "Main database" },
      "target",
      words("A restore or a test already runs on Main database. Wait for it to end."),
    ],
    [
      "hardware_work",
      { box: "Main database" },
      "target",
      words("A rebuild or a reinstall runs on Main database. Restore once it ends."),
    ],
    [
      "not_firing",
      {},
      undefined,
      words("This alert is no longer firing, or was already acknowledged."),
    ],
    [
      "no_such_game",
      { game: "g7" },
      undefined,
      words("There is no game g7 on this server. It may have been deleted."),
    ],
    [
      "internal_error",
      { op: "create" },
      undefined,
      words(
        "This scenario could not be loaded on the server. Its error is on the server's console.",
      ),
    ],
    ["internal_error", {}, undefined, unknown(msg, "internal_error")],
    [
      "shutting_down",
      {},
      undefined,
      words("The server is shutting down. Start it again, then reload this page."),
    ],
    [
      "policy_exists",
      { op: "policy-action", policy: "orders-nightly" },
      "target",
      words("A policy called orders-nightly already exists. Choose another name."),
    ],
    ["policy_exists", {}, "target", unknown(msg, "policy_exists")],
    [
      "too_many_policies",
      { op: "policy-action", policies: 16 },
      "target",
      words("This game already has 16 policies, the most it can hold. Delete one to set another."),
    ],
    ["too_many_policies", {}, "target", unknown(msg, "too_many_policies")],
    // A setting the server refused: its own message, under its field.
    [
      "invalid_params",
      { op: "policy-action" },
      "where.1",
      words(`The server did not accept these settings: ${msg}`),
    ],
    // The codes the UI never meets show as unknown codes.
    ["view_forbidden", {}, undefined, unknown(msg, "view_forbidden")],
    ["author_only", {}, undefined, unknown(msg, "author_only")],
    ["playtest_limit", {}, undefined, unknown(msg, "playtest_limit")],
  ];

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it.each(cases)("%s %o at %s", (code, context, path, expected) => {
    expect(refuse(code, context, path)).toEqual(expected);
  });

  it("covers every code of the list", () => {
    expect(new Set(cases.map(([code]) => code))).toEqual(new Set(codes));
  });
});

describe("the unknown refusal", () => {
  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("shows the server's message and the code, for a code not in the list", () => {
    expect(refusalWords({ code: "no_such_thing", message: "nothing here" })).toEqual(
      unknown("nothing here", "no_such_thing"),
    );
  });

  it("shows the server's message alone for an error with no code", () => {
    expect(refusalWords({ message: "bad gateway" })).toEqual(unknown("bad gateway"));
  });

  it("stands in for words whose value the context does not give", () => {
    expect(refuse("no_such_game")).toEqual(unknown("the server's message", "no_such_game"));
    expect(refuse("already_pending")).toEqual(unknown("the server's message", "already_pending"));
    expect(refuse("disk_too_small", { op: "box-action", box: "Main database" })).toEqual(
      unknown("the server's message", "disk_too_small"),
    );
    expect(refuse("already_pending", { op: "box-action" })).toEqual(
      unknown("the server's message", "already_pending"),
    );
  });

  it("is not fooled by a code named after an object's own properties", () => {
    expect(refusalWords({ code: "constructor", message: "m" })).toEqual(
      unknown("m", "constructor"),
    );
  });
});

describe("values in words", () => {
  // @test-link [[module_ui_words]]
  it("are filled as text, once, and never read again", () => {
    expect(refuse("no_such_rule", { rule: "<b>{rule}</b>" })).toEqual(
      words("Rule <b>{rule}</b> no longer exists."),
    );
  });

  it("leave a placeholder with no value as it is", () => {
    expect(fill(messages.refusals.noSuchRule, {})).toBe("Rule {rule} no longer exists.");
  });
});

describe("a refused resize on ui-more-boxes (disk_too_small, path params.size)", () => {
  const sizes =
    uiMoreBoxesListing.actions.find((a) => a.target === "db-main-1")?.params["size"]?.values ?? [];

  it("reads in words naming the box, the size and its disk", () => {
    const context = diskTooSmallContext("Main database", "db-1", sizes);
    expect(refuse("disk_too_small", context, "params.size")).toEqual(
      words(
        "The data on Main database does not fit on db-1's 40 GB disk. Choose a size with a larger disk.",
      ),
    );
  });

  it("falls back to the server's message for a size the listing did not offer", () => {
    const context = diskTooSmallContext("Main database", "db-9", sizes);
    expect(refuse("disk_too_small", context, "params.size")).toEqual(
      unknown("the server's message", "disk_too_small"),
    );
  });
});
