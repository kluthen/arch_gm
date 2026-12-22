// The offers (screens/offers; flows/offers): open offers sorted by
// deadline with their terms in the server's words, the deadline twice,
// exactly the listing's answers, an answer sent once from its inline
// confirmation, the card moving to Answered offers only when the state
// says so, a refusal in the offer's words, the read-only modes; the
// Offers tab badge, the "Read the offer" link and the offer notices read
// aloud; the speed's offer reason; the initial tab.
import { flushPromises, mount } from "@vue/test-utils";
import { computed, defineComponent, h, reactive, ref } from "vue";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Actions, SpeedMessage, State } from "../src/api/types.gen";
import NoticesStrip from "../src/components/NoticesStrip.vue";
import GameRail from "../src/components/Rail.vue";
import OffersTab from "../src/components/rail/OffersTab.vue";
import {
  gameMode,
  gameScreenKey,
  tryAgainWait,
  type GameScreen,
  type TabRequest,
} from "../src/gameScreen";
import { messages } from "../src/messages";
import { answerBy, answeredSorted, answersFor, openSorted, statusLine } from "../src/offers";
import { fieldWords } from "../src/refusals";
import { SpeedTracker, reasonWords } from "../src/speed";
import {
  GameStore,
  type ActionEntry,
  type GameModel,
  type NoticeRow,
  type Offer,
  type StoreListener,
} from "../src/stores/game";

const offer = (over: Partial<Offer> & Pick<Offer, "id">): Offer => ({
  category: "business",
  title: "Hartley Group wants a pilot",
  offer: "Hartley Group (400 users) will sign a 12-month contract\nat $36,000 a year.",
  requirements: "They expect the service to stay up during UK office hours.",
  opened: "2027-01-04T09:00:00Z",
  deadline: "2027-01-07T09:00:00Z",
  status: "open",
  effects: [
    { kind: "cash", text: "Pays 5000.00 at once." },
    { kind: "add_objective", text: "A new objective: Hartley Group in Accounting firms renews." },
  ],
  ...over,
});

const hartley = offer({ id: "big-deal" });
const kiosk = offer({
  id: "kiosk",
  category: "tech",
  title: "A kiosk vendor offers a discount",
  offer: "Half price on the bigger server.",
  deadline: "2027-01-04T10:44:05Z",
  effects: [{ kind: "unlock_sizes", text: "Makes vm-2 available for App server." }],
});
delete kiosk.requirements;

const answer = (kind: string, target: string): ActionEntry => ({
  kind,
  target,
  target_kind: "offer",
  label: kind === "accept_offer" ? `Accept ${target}` : `Decline ${target}`,
  params: {},
});

const restartApp: ActionEntry = {
  kind: "restart",
  target: "app",
  target_kind: "box",
  label: "Restart App server",
  params: {},
};

const listing = (actions: ActionEntry[]): Actions => ({
  api: 1,
  tick: 60,
  actions,
  more_locked: false,
});

const baseState = {
  api: 1,
  view: "player",
  tick: 60,
  time: "2027-01-04T09:30:00Z",
  start: "2027-01-04T00:00:00Z",
  end: "2027-02-15T00:00:00Z",
  status: "running",
  until: null,
  held_by: [],
  scenario: { id: "ui-offers", title: "Offers", briefing: "", currency: "USD" },
  objectives: [],
  boxes: [{ id: "app", kind: "server", label: "App server", size: { id: "vm-1" }, action: null }],
  lines: [],
  segments: [],
  customers: 0,
  mrr: "0.00",
  cash: "100.00",
  unbilled: "0.00",
  costs: {
    recurring_expenses: [],
    overdraft: "0.00",
    boxes: [],
    hosting_per_month: "0.00",
    expenses_per_month: "0.00",
    total_per_month: "0.00",
    unbilled: "0.00",
  },
  alerts: [],
  offers: [],
  receivables: { total: "0.00", invoices: [] },
  upcoming: [],
} as unknown as State;

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

interface Sent {
  method: string;
  path: string;
  body: unknown;
}

/** A fetch that answers a posted action with answer, any read with {}. */
function serve(answerWith: () => Response = () => json({ api: 1, tick: 61 })) {
  const sent: Sent[] = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string, init?: RequestInit) => {
      const method = init?.method ?? "GET";
      sent.push({
        method,
        path,
        body: init?.body === undefined ? undefined : JSON.parse(String(init.body)),
      });
      if (method === "POST" && path.endsWith("/actions")) return answerWith();
      return json({});
    }),
  );
  return { posts: () => sent.filter((s) => s.method === "POST") };
}

function screenFor(offers: Offer[], over: Partial<GameModel> = {}) {
  const store = new GameStore("ui-offers-1", { lease: () => null });
  Object.assign(
    store.model,
    {
      state: { ...structuredClone(baseState), offers: structuredClone(offers) },
      status: "running",
      connection: "connected",
      lease: "L",
      actions: listing([
        restartApp,
        ...offers
          .filter((x) => x.status === "open")
          .flatMap((x) => [answer("accept_offer", x.id), answer("decline_offer", x.id)]),
      ]),
      alerts: { api: 1, tick: 60, limit: 32, alerts: [] },
    },
    over,
  );
  const rereads: string[] = [];
  store.reread = (part) => void rereads.push(part);
  const model = store.model;
  const speed = new SpeedTracker({ model, listen: () => () => {} });
  const shown: TabRequest[] = [];
  const screen: GameScreen = {
    store,
    model,
    mode: computed(() => gameMode(model)),
    wait: computed(() => tryAgainWait(model)),
    stale: ref(false),
    speed,
    drawer: ref(null),
    showTab: (r) => void shown.push(r),
    toggleDrawer: () => {},
    suppliers: ref({ at: "top" as const }),
    openSuppliers: () => {},
    leave: async () => {},
  };
  return { screen, model, store, rereads, shown };
}

function mountIn(component: object, props: object, screen: GameScreen) {
  const Host = defineComponent({
    render: () => h("div", { class: "layout-rail-scroll" }, [h(component, props)]),
  });
  return mount(Host, {
    global: { provide: { [gameScreenKey as symbol]: screen } },
    attachTo: document.body,
  });
}

const mountTab = (screen: GameScreen, request: TabRequest = { tab: "offers" }) =>
  mountIn(OffersTab, { request }, screen);

/** Closes an offer in the state, as a re-read brings it. */
function close(model: GameModel, id: string, status: Offer["status"], answered: string): void {
  const s = model.state!;
  model.state = {
    ...s,
    offers: s.offers.map((x) => (x.id === id ? { ...x, status, answered } : x)),
  };
  model.actions = listing(
    (model.actions?.actions ?? []).filter((a) => a.target_kind !== "offer" || a.target !== id),
  );
}

beforeEach(() => {
  serve();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  document.body.innerHTML = "";
});

describe("the offers' words and order", () => {
  it("sorts the open offers by deadline, then title, then id", () => {
    const a = offer({ id: "b", title: "Same", deadline: "2027-01-05T00:00:00Z" });
    const b = offer({ id: "a", title: "Same", deadline: "2027-01-05T00:00:00Z" });
    const c = offer({ id: "c", title: "Earlier", deadline: "2027-01-04T12:00:00Z" });
    const d = offer({ id: "d", status: "accepted", answered: "2027-01-04T10:00:00Z" });
    expect(openSorted({ offers: [a, b, c, d] }).map((x) => x.id)).toEqual(["c", "a", "b"]);
  });

  it("sorts the answered offers newest first, equal instants in reverse state order", () => {
    const at = "2027-01-04T10:00:00Z";
    const offers = [
      offer({ id: "one", status: "declined", answered: at }),
      offer({ id: "two", status: "lapsed", answered: "2027-01-05T10:00:00Z" }),
      offer({ id: "three", status: "accepted", answered: at }),
      offer({ id: "open" }),
    ];
    expect(answeredSorted({ offers }).map((x) => x.id)).toEqual(["two", "three", "one"]);
  });

  it("takes an offer's answers from the listing's offer entries only", () => {
    const l = listing([restartApp, answer("decline_offer", "big-deal")]);
    expect(answersFor(l, "big-deal")).toEqual({
      accept: null,
      decline: answer("decline_offer", "big-deal"),
    });
    expect(answersFor(null, "big-deal")).toEqual({ accept: null, decline: null });
  });

  it("words the deadline to the minute and the status line to the second", () => {
    expect(answerBy(offer({ id: "x", deadline: "2027-02-04T09:00:59Z" }))).toBe(
      "Answer by Thu 2027-02-04 09:00 UTC",
    );
    const accepted = offer({ id: "x", status: "accepted", answered: "2027-02-02T10:14:05Z" });
    expect(statusLine(accepted)).toBe("Accepted Tue 2027-02-02 · 10:14:05 UTC");
    const lapsed = offer({ id: "x", status: "lapsed", answered: "2027-02-04T09:00:00Z" });
    expect(statusLine(lapsed)).toBe("Lapsed Thu 2027-02-04 · 09:00:00 UTC, unanswered");
  });

  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("words an answer's refusals as the offer's", () => {
    const op = { op: "offer-answer" } as const;
    expect(fieldWords({ code: "action_unavailable", message: "x" }, op)).toEqual({
      kind: "words",
      text: "This offer is closed: it was answered or it lapsed.",
    });
    expect(fieldWords({ code: "already_pending", message: "x" }, op)).toEqual({
      kind: "words",
      text: "Another answer to this offer was accepted in this same game second. Wait for it to show.",
    });
    expect(fieldWords({ code: "action_unavailable", message: "x" }, { op: "box-action" })).toEqual({
      kind: "words",
      text: "This action is not available now.",
    });
  });
});

describe("the Offers tab", () => {
  it("shows the empty state when no offer was ever put", async () => {
    const { screen } = screenFor([]);
    const w = mountTab(screen);
    await flushPromises();
    expect(w.get('[data-part="offers-open-empty"]').text()).toBe(messages.offers.empty);
    expect(w.find('[data-part="offers-answered"]').exists()).toBe(false);
  });

  it("shows an open offer's terms in the server's words, its deadline twice, and the listing's answers", async () => {
    const { screen } = screenFor([hartley, kiosk]);
    const w = mountTab(screen);
    await flushPromises();
    const cards = w.findAll('[data-part="offers-open"] .offer-card');
    // The soonest deadline first.
    expect(cards.map((c) => c.attributes("data-offer"))).toEqual(["kiosk", "big-deal"]);
    const card = cards[1]!;
    expect(card.get('[data-part="offer-head"]').text()).toBe("Business offer◇ OPEN");
    expect(card.get("h4.offer-title").attributes("tabindex")).toBe("-1");
    expect(card.get("article > p.offer-text").text()).toBe(hartley.offer);
    expect(card.get('[data-part="offer-requirements"]').text()).toBe(
      `Requirements${hartley.requirements}`,
    );
    expect(card.findAll(".effect-list li").map((li) => li.text())).toEqual([
      "→Pays 5000.00 at once.",
      "→A new objective: Hartley Group in Accounting firms renews.",
    ]);
    expect(card.findAll(".countdown > span").map((s) => s.text())).toEqual([
      "Answer by Thu 2027-01-07 09:00 UTC",
      "2 d 23 h 30 min left",
    ]);
    expect(cards[0]!.get(".countdown-left").text()).toBe("1 h 14 min left");
    expect(cards[0]!.find('[data-part="offer-requirements"]').exists()).toBe(false);
    const buttons = card.findAll('[data-part="offer-answer"] button');
    expect(buttons.map((b) => [b.text(), b.attributes("aria-label")])).toEqual([
      ["Accept", "Accept the offer: Hartley Group wants a pilot"],
      ["Decline", "Decline the offer: Hartley Group wants a pilot"],
    ]);
  });

  // @test-link [[rule_ui_offers_exactly_the_listing]]
  it("offers exactly the listing's answers: one, or none", async () => {
    const { screen, model } = screenFor([hartley]);
    model.actions = listing([answer("decline_offer", "big-deal")]);
    const w = mountTab(screen);
    await flushPromises();
    expect(w.findAll('[data-part="offer-answer"] button').map((b) => b.text())).toEqual([
      "Decline",
    ]);
    model.actions = listing([restartApp]);
    await flushPromises();
    expect(w.find('[data-part="offer-answer"]').exists()).toBe(false);
  });

  it("asks before sending, Keep deciding and Escape send nothing and give focus back", async () => {
    const { posts } = serve();
    const { screen } = screenFor([hartley]);
    const w = mountTab(screen);
    await flushPromises();
    await w.get('[data-kind="accept_offer"]').trigger("click");
    await flushPromises();
    const confirm = w.get('[data-part="offer-confirm"]');
    expect(confirm.classes()).toEqual(["inline-confirm", "inline-confirm-neutral"]);
    expect(confirm.get("span").text()).toBe("Accept this offer? Its effects apply at once.");
    expect(document.activeElement).toBe(w.get('[data-part="keep-deciding"]').element);
    await confirm.trigger("keydown", { key: "Escape" });
    await flushPromises();
    expect(w.find('[data-part="offer-confirm"]').exists()).toBe(false);
    expect(document.activeElement).toBe(w.get('[data-kind="accept_offer"]').element);

    await w.get('[data-kind="decline_offer"]').trigger("click");
    await flushPromises();
    expect(w.get('[data-part="offer-confirm"] span').text()).toBe(
      "Decline this offer? It closes for good.",
    );
    await w.get('[data-part="keep-deciding"]').trigger("click");
    await flushPromises();
    expect(document.activeElement).toBe(w.get('[data-kind="decline_offer"]').element);
    expect(posts()).toEqual([]);
  });

  it("sends a confirmed answer once, busy until the state shows it answered, then announces it", async () => {
    const { posts } = serve();
    const { screen, model, rereads } = screenFor([hartley, kiosk]);
    const w = mountTab(screen);
    await flushPromises();
    const card = () => w.get('.offer-card[data-offer="big-deal"]');
    await card().get('[data-kind="accept_offer"]').trigger("click");
    await card().get('[data-part="confirm-answer"]').trigger("click");
    await flushPromises();
    expect(posts()).toEqual([
      {
        method: "POST",
        path: "/v1/games/ui-offers-1/actions",
        body: { kind: "accept_offer", target: "big-deal", params: {} },
      },
    ]);
    expect(rereads).toEqual(expect.arrayContaining(["state", "actions"]));
    // Still open in the state: busy, and a second click sends nothing.
    expect(card().attributes("data-busy")).toBe("true");
    const send = card().get('[data-part="confirm-answer"]');
    expect(send.attributes("aria-busy")).toBe("true");
    expect(send.attributes("aria-disabled")).toBe("true");
    expect(send.find(".spinner").exists()).toBe(true);
    await send.trigger("click");
    await flushPromises();
    expect(posts()).toHaveLength(1);

    close(model, "big-deal", "accepted", "2027-01-04T09:31:00Z");
    await flushPromises();
    const moved = w.get('[data-part="offers-answered"] .offer-card[data-offer="big-deal"]');
    expect(moved.attributes("data-status")).toBe("accepted");
    expect(moved.get('[data-part="offer-head"]').text()).toBe("Business offer● ACCEPTED");
    expect(moved.get('[data-part="status-line"]').text()).toBe(
      "Accepted Mon 2027-01-04 · 09:31:00 UTC",
    );
    expect(document.activeElement).toBe(moved.get('[data-part="details-toggle"]').element);
    expect(w.get('[data-part="offers-status"]').text()).toBe(
      "Offer accepted: Hartley Group wants a pilot.",
    );
    expect(w.findAll('[data-part="offers-open"] .offer-card')).toHaveLength(1);
  });

  // @test-link [[rule_offer_answer_actions]]
  // @test-link [[rule_ui_shows_refusals_in_words]]
  it("shows a refusal under the buttons, never resends, and moves it with a closed card", async () => {
    const { posts } = serve(() =>
      json({ api: 1, code: "action_unavailable", message: "offer big-deal is closed" }, 409),
    );
    const { screen, model, rereads } = screenFor([hartley]);
    const w = mountTab(screen);
    await flushPromises();
    await w.get('[data-kind="decline_offer"]').trigger("click");
    await w.get('[data-part="confirm-answer"]').trigger("click");
    await flushPromises();
    expect(posts()).toHaveLength(1);
    expect(rereads).toEqual(expect.arrayContaining(["state", "actions"]));
    const words = w.get('[data-part="offers-open"] [data-part="offer-refusal"] .field-error');
    expect(words.text()).toBe("This offer is closed: it was answered or it lapsed.");
    expect(document.activeElement).toBe(words.element);
    expect(w.find('[data-part="offer-confirm"]').exists()).toBe(false);
    expect(w.find('[data-part="offer-answer"]').exists()).toBe(true);

    close(model, "big-deal", "lapsed", "2027-01-04T09:31:00Z");
    await flushPromises();
    const moved = w.get('[data-part="offers-answered"] .offer-card[data-offer="big-deal"]');
    expect(moved.get('[data-part="offer-head"]').text()).toBe("Business offer△ LAPSED");
    const under = moved.get('[data-part="offer-refusal"] .field-error');
    expect(under.text()).toBe("This offer is closed: it was answered or it lapsed.");
    expect(document.activeElement).toBe(under.element);
    expect(w.get('[data-part="offers-status"]').text()).toBe("");
    expect(posts()).toHaveLength(1);
  });

  it("closes an open confirmation when its offer lapses, focus to the Details toggle", async () => {
    serve();
    const { screen, model } = screenFor([hartley]);
    const w = mountTab(screen);
    await flushPromises();
    await w.get('[data-kind="accept_offer"]').trigger("click");
    await flushPromises();
    close(model, "big-deal", "lapsed", "2027-01-07T09:00:00Z");
    await flushPromises();
    expect(w.find('[data-part="offer-confirm"]').exists()).toBe(false);
    const toggle = w.get('[data-part="details-toggle"]');
    expect(document.activeElement).toBe(toggle.element);
    expect(w.get('[data-part="offers-open-empty"]').text()).toBe(messages.offers.openEmpty);
  });

  it("shows an answered offer's terms behind its toggle, applied or not", async () => {
    const accepted = offer({
      id: "big-deal",
      status: "accepted",
      answered: "2027-01-04T09:31:00Z",
    });
    const { screen } = screenFor([accepted]);
    const w = mountTab(screen);
    await flushPromises();
    const toggle = w.get('[data-part="details-toggle"]');
    const details = w.get('[data-part="answered-details"]');
    expect(toggle.text()).toBe("Show terms");
    expect(toggle.attributes("aria-label")).toBe("Show terms: Hartley Group wants a pilot");
    expect(toggle.attributes("aria-expanded")).toBe("false");
    expect(toggle.attributes("aria-controls")).toBe(details.attributes("id"));
    expect(details.attributes("hidden")).toBeDefined();
    await toggle.trigger("click");
    expect(toggle.attributes("aria-expanded")).toBe("true");
    expect(toggle.text()).toBe("Hide terms");
    expect(details.attributes("hidden")).toBeUndefined();
    expect(details.get('[data-part="offer-effects"] p').text()).toBe("Applied:");
    expect(w.find(".countdown").exists()).toBe(false);
  });

  it("opens on an offer: its title focused, an answered one's terms shown", async () => {
    const lapsed = offer({ id: "kiosk", status: "lapsed", answered: "2027-01-04T09:20:00Z" });
    const { screen } = screenFor([hartley, lapsed]);
    const w = mountTab(screen, { tab: "offers", offer: "big-deal" });
    await flushPromises();
    expect(document.activeElement).toBe(w.get('[data-offer="big-deal"] h4').element);

    const v = mountTab(screen, { tab: "offers", offer: "kiosk" });
    await flushPromises();
    const card = v.get('.offer-card[data-offer="kiosk"]');
    expect(document.activeElement).toBe(card.get("h4").element);
    expect(card.get('[data-part="details-toggle"]').attributes("aria-expanded")).toBe("true");
    expect(card.get('[data-part="offer-effects"] p').text()).toBe("Not applied:");
  });

  // @test-link [[rule_watching_is_read_only]]
  it.each([
    ["watching", { lease: null }],
    ["ended", { status: "ended" as const, connection: "ended" as const }],
  ])("shows no answer while %s; ended drops the time left", async (mode, over) => {
    const { screen } = screenFor([hartley], over);
    const w = mountTab(screen);
    await flushPromises();
    expect(w.find('[data-part="offer-answer"]').exists()).toBe(false);
    expect(w.find('[data-part="offer-confirm"]').exists()).toBe(false);
    expect(w.get(".countdown").text()).toContain("Answer by");
    expect(w.find(".countdown-left").exists()).toBe(mode === "watching");
  });

  it("keeps the answers in place but inert while reconnecting", async () => {
    const { posts } = serve();
    const { screen } = screenFor([hartley], { connection: "reconnecting" });
    const w = mountTab(screen);
    await flushPromises();
    const accept = w.get('[data-kind="accept_offer"]');
    expect(accept.attributes("aria-disabled")).toBe("true");
    const hint = accept.attributes("aria-describedby")!;
    expect(document.getElementById(hint)?.textContent).toBe("Reconnecting…");
    await accept.trigger("click");
    await flushPromises();
    expect(w.find('[data-part="offer-confirm"]').exists()).toBe(false);
    expect(posts()).toEqual([]);
  });

  it("shows a skeleton until the listing is read, and its failure with Try again", async () => {
    const { screen, model, rereads } = screenFor([hartley], { actions: null });
    model.parts.actions = { status: "loading" };
    const w = mountTab(screen);
    await flushPromises();
    expect(w.find('[data-part="offer-answer"] .skeleton').exists()).toBe(true);
    model.parts.actions = { status: "failed", error: new Error("boom") as never };
    await flushPromises();
    expect(w.find('[data-part="offer-answer"]').exists()).toBe(false);
    const error = w.get('[data-part="offers-listing-error"]');
    expect(error.text()).toContain("Could not load the answers to these offers.");
    await error.get("button").trigger("click");
    expect(rereads).toContain("actions");
  });
});

describe("offers on the game screen", () => {
  // @test-link [[ui_game_screen_regions]]
  it("badges the Offers tab with the open offers, outlined, named in words", async () => {
    const answered = offer({ id: "old", status: "declined", answered: "2027-01-04T09:00:00Z" });
    const { screen, model } = screenFor([hartley, kiosk, answered]);
    const w = mountIn(GameRail, { request: { tab: "customers" }, stale: false }, screen);
    await flushPromises();
    const tab = w.get('[data-tab="offers"]');
    expect(tab.get(".tab-badge").classes()).toEqual(["tab-badge", "tab-badge-offer"]);
    expect(tab.get(".tab-badge").text()).toBe("◇ 2");
    expect(tab.attributes("aria-label")).toBe("Offers, 2 open offers");
    close(model, "kiosk", "accepted", "2027-01-04T09:40:00Z");
    await flushPromises();
    expect(tab.attributes("aria-label")).toBe("Offers, 1 open offer");
    close(model, "big-deal", "lapsed", "2027-01-07T09:00:00Z");
    await flushPromises();
    expect(tab.find(".tab-badge").exists()).toBe(false);
    expect(tab.attributes("aria-label")).toBeUndefined();
  });

  // @test-link [[rule_offer_accept_decline_lapse]]
  // @test-link [[ui_game_screen_regions]]
  it("links an offer notice to its offer and reads an arrival and a lapse aloud", async () => {
    const { screen, model, store, shown } = screenFor([hartley]);
    model.parts.notices = { status: "loaded" };
    let listener: StoreListener = {};
    store.listen = (l) => {
      listener = l;
      return () => {};
    };
    const w = mountIn(NoticesStrip, {}, screen);
    const notice = (kind: string, severity: NoticeRow["severity"], n: number): NoticeRow =>
      ({
        n,
        tick: 60 + n,
        time: "2027-01-04T09:00:00Z",
        kind,
        severity,
        text: "server words",
        fields: [
          { name: "offer", value: "big-deal" },
          { name: "title", value: hartley.title },
          ...(kind === "offer_received" ? [{ name: "deadline", value: hartley.deadline }] : []),
        ],
      }) as unknown as NoticeRow;
    const arrive = (row: NoticeRow) => {
      model.notices = [...model.notices, row];
      listener.message?.({ type: "notice", ...row } as never, row.time);
    };
    arrive(notice("offer_received", "info", 1));
    await flushPromises();
    const link = w.get('[data-kind="offer_received"] button.link');
    expect(link.text()).toBe("Read the offer");
    expect(link.attributes("aria-label")).toBe("Read the offer: Hartley Group wants a pilot");
    const live = () => w.get('[aria-live="polite"]').text();
    expect(live()).toBe(
      "Offer: Offer: “Hartley Group wants a pilot”. Answer by Thu 2027-01-07 09:00 UTC.",
    );
    await link.trigger("click");
    expect(shown).toEqual([{ tab: "offers", offer: "big-deal" }]);

    arrive(notice("offer_accepted", "info", 2));
    await flushPromises();
    expect(live()).toContain("Answer by");
    expect(w.find('[data-kind="offer_accepted"] button.link').exists()).toBe(false);
    arrive(notice("offer_lapsed", "warning", 3));
    await flushPromises();
    expect(live()).toBe(
      "Offer: The offer “Hartley Group wants a pilot” lapsed: it was not answered in time.",
    );
  });
});

describe("the speed's offer reason", () => {
  function tracker() {
    let listener: StoreListener = {};
    const model = reactive({ state: null, alerts: null, alertLog: [] }) as unknown as GameModel;
    const t = new SpeedTracker({
      model,
      listen: (l: StoreListener) => {
        listener = l;
        return () => {};
      },
    });
    const speed = (over: Partial<SpeedMessage>) =>
      listener.message?.(
        {
          type: "speed",
          seq: 1,
          tick: 100,
          status: "running",
          target: "1",
          until: null,
          held_by: [],
          reason: "player",
          ...over,
        },
        "2027-01-04T03:00:00Z",
      );
    return { t, speed };
  }
  const words = (t: SpeedTracker) =>
    t.state.line === null ? null : reasonWords(t.state.line, "2027-01-04T03:30:00Z");

  // @test-link [[rule_offer_drops_speed_to_x1]]
  it("drops to x1 with its own line, nothing held, until the next speed change", () => {
    const { t, speed } = tracker();
    speed({ target: "max", until: "2027-02-01T00:00:00Z" });
    speed({ target: "1", reason: "offer" });
    expect(words(t)).toBe("Dropped to x1: an offer arrived.");
    expect(t.state.held).toEqual([]);
    speed({ target: "100" });
    expect(words(t)).toBeNull();
  });

  it("writes no line for an offer at x1", () => {
    const { t, speed } = tracker();
    speed({ target: "1", reason: "join" });
    speed({ target: "1", reason: "offer" });
    expect(words(t)).toBe("Game resumed at x1.");
  });

  it("says run until stops for an offer", () => {
    expect(messages.speed.popoverText).toBe(
      "As fast as this computer allows, until an alert fires, an offer arrives or the bound is reached. Then back to x1.",
    );
  });
});
