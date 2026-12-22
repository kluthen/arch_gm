// Offers (flows/offers; screens/offers; v0.3 MS §14, item 1), against a
// real archgm serve on ui-offers: an offer's arrival drops the speed to x1
// with its own line, badges the Offers tab and adds its notice, switching
// no tab; "Read the offer" opens it; accepting it from its confirmation
// moves its card to Answered offers; a second offer left unanswered
// lapses; a game entered with an offer open shows the Offers tab first.
// In each state the tab offers exactly the listing's answers (the parity
// of v0.2's MS §12, extended to offers), and each screen is scanned with
// axe; the fixtures fail any test whose page reports a
// Content-Security-Policy violation.
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const GAME = "ui-offers-1";
const HARTLEY = "Hartley Group wants a pilot";
const KIOSK = "A bigger server at a discount";

interface Entry {
  kind: string;
  target: string;
  target_kind: string;
}

/** An answer as offered: the offer it answers and its kind. */
interface Answer {
  target: string;
  kind: string;
}

/** Starts a game of ui-offers from its briefing: created and joined with a lease. */
async function start(page: Page): Promise<void> {
  await page.goto("/scenarios/ui-offers");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${GAME}$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const speedOption = (page: Page, name: string) =>
  page.getByRole("group", { name: "Speed" }).getByRole("button", { name, exact: true });
const offersTab = (page: Page) => page.locator('[data-region="rail-tabs"] [data-tab="offers"]');
const openCards = (page: Page) => page.locator('[data-part="offers-open"] .offer-card');
const answeredCard = (page: Page, offer: string) =>
  page.locator(`[data-part="offers-answered"] .offer-card[data-offer="${offer}"]`);

/** The listing's answers to offers, read from the server as the page's origin. */
// @test-link [[rule_ui_offers_exactly_the_listing]]
async function listed(page: Page): Promise<Answer[]> {
  const entries = await page.evaluate(async (id) => {
    const r = await fetch(`/v1/games/${id}/actions`);
    return ((await r.json()) as { actions: Entry[] }).actions;
  }, GAME);
  return sorted(
    entries
      .filter((e) => e.target_kind === "offer")
      .map((e) => ({ target: e.target, kind: e.kind })),
  );
}

/** The answers the Offers tab offers, on every open card. */
// @test-link [[rule_ui_offers_exactly_the_listing]]
async function offered(page: Page): Promise<Answer[]> {
  return sorted(
    await openCards(page).evaluateAll((cards) =>
      cards.flatMap((card) =>
        [...card.querySelectorAll<HTMLElement>('[data-part="offer-answer"] button')].map((b) => ({
          target: (card as HTMLElement).dataset.offer ?? "",
          kind: b.dataset.kind ?? "",
        })),
      ),
    ),
  );
}

function sorted(answers: Answer[]): Answer[] {
  return answers.sort((a, b) =>
    a.target === b.target ? a.kind.localeCompare(b.kind) : a.target.localeCompare(b.target),
  );
}

/** The Offers tab offers exactly the listing's answers, read again until both agree. */
// @test-link [[rule_ui_offers_exactly_the_listing]]
async function expectParity(page: Page): Promise<void> {
  await expect(offersTab(page)).toHaveAttribute("aria-selected", "true");
  await expect(async () => {
    const [l, o] = await Promise.all([listed(page), offered(page)]);
    expect(o).toEqual(l);
  }).toPass({ timeout: 10_000 });
}

/**
 * The scan, once every motion has ended: a speed option's ground eases in
 * after its text has turned, so a scan during the easing reads light text
 * on a light ground.
 */
async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

/** Runs at x10,000 until an offer drops the speed back to x1. */
// @test-link [[rule_offer_drops_speed_to_x1]]
async function runToOffer(page: Page): Promise<void> {
  await speedOption(page, "x10,000").click();
  await expect(page.locator(".speed-reason")).toHaveText("Dropped to x1: an offer arrived.", {
    timeout: 15_000,
  });
  await expect(speedOption(page, "x1")).toHaveAttribute("aria-pressed", "true");
}

test.describe("offers", () => {
  // @test-link [[rule_offer_answer_actions]]
  // @test-link [[rule_offer_accept_decline_lapse]]
  // @test-link [[ui_game_screen_regions]]
  test("one is accepted, one lapses, the tab offering the listing's answers throughout", async ({
    page,
  }) => {
    await start(page);
    // The tab the game opens on: no rule yet, so Alerts.
    await expect(page.locator('[data-tab="alerts"]')).toHaveAttribute("aria-selected", "true");
    expect(await listed(page)).toEqual([]);

    // The arrival: the drop line, the badge, the notice; no tab switch.
    await runToOffer(page);
    await expect(offersTab(page)).toHaveAccessibleName("Offers, 1 open offer");
    await expect(offersTab(page).locator(".tab-badge-offer")).toHaveText("◇ 1");
    await expect(page.locator('[data-tab="alerts"]')).toHaveAttribute("aria-selected", "true");
    const received = page.locator('.notice-row[data-kind="offer_received"]');
    await expect(received).toHaveCount(1);
    await expect(received.locator(".notice-text")).toContainText(`Offer: “${HARTLEY}”. Answer by`);
    // Any speed is free at once: nothing holds it.
    await expect(speedOption(page, "x100")).not.toHaveAttribute("aria-disabled", "true");

    // Read the offer: the Offers tab on that offer, its title focused.
    await received.getByRole("button", { name: `Read the offer: ${HARTLEY}` }).click();
    await expect(offersTab(page)).toHaveAttribute("aria-selected", "true");
    const hartley = page.locator('.offer-card[data-offer="hartley"]');
    await expect(hartley.locator("h4")).toBeFocused();
    await expect(hartley.locator('[data-part="offer-head"]')).toHaveText("Business offer◇ OPEN");
    await expect(hartley.locator(".effect-list li")).toHaveCount(1);
    await expect(hartley.locator(".countdown > span").first()).toHaveText(
      "Answer by Wed 2027-01-06 01:00 UTC",
    );
    await expect(hartley.locator(".countdown-left")).toHaveText(/^1 d 23 h \d+ min left$/);
    await expectParity(page);
    await scan(page);

    // Accept, from its confirmation.
    await hartley.getByRole("button", { name: `Accept the offer: ${HARTLEY}` }).click();
    const confirm = hartley.locator('[data-part="offer-confirm"]');
    await expect(confirm).toContainText("Accept this offer? Its effects apply at once.");
    await expect(confirm.getByRole("button", { name: "Keep deciding" })).toBeFocused();
    await scan(page);
    await confirm.getByRole("button", { name: "Accept", exact: true }).click();
    const accepted = answeredCard(page, "hartley");
    await expect(accepted).toHaveAttribute("data-status", "accepted");
    await expect(accepted.locator('[data-part="offer-head"]')).toHaveText(
      "Business offer● ACCEPTED",
    );
    await expect(accepted.locator('[data-part="details-toggle"]')).toBeFocused();
    await expect(page.locator('[data-part="offers-status"]')).toHaveText(
      `Offer accepted: ${HARTLEY}.`,
    );
    await expect(offersTab(page).locator(".tab-badge")).toHaveCount(0);
    await expect(page.locator('.notice-row[data-kind="offer_accepted"]')).toHaveCount(1);
    await expect(page.locator('[data-part="offers-open-empty"]')).toHaveText(
      "No open offer. A new one drops the speed to x1 and waits here for your answer.",
    );
    await expectParity(page);
    await scan(page);

    // The second offer arrives while the Offers tab is shown.
    await runToOffer(page);
    const kiosk = page.locator('.offer-card[data-offer="kiosk"]');
    await expect(kiosk.locator('[data-part="offer-head"]')).toHaveText("Tech offer◇ OPEN");
    await expect(kiosk.locator('[data-part="offer-requirements"]')).toHaveCount(0);
    await expectParity(page);

    // Left unanswered at x10,000, it lapses.
    await speedOption(page, "x10,000").click();
    const lapsed = answeredCard(page, "kiosk");
    await expect(lapsed).toHaveAttribute("data-status", "lapsed", { timeout: 15_000 });
    await expect(lapsed.locator('[data-part="offer-head"]')).toHaveText("Tech offer△ LAPSED");
    await expect(lapsed.locator('[data-part="status-line"]')).toHaveText(
      "Lapsed Mon 2027-01-04 · 04:00:00 UTC, unanswered",
    );
    await expect(page.locator('.notice-row[data-kind="offer_lapsed"]')).toHaveCount(1);
    await speedOption(page, "x1").click();
    await expect(openCards(page)).toHaveCount(0);
    await expectParity(page);

    // The lapsed offer's terms, not applied.
    await lapsed.getByRole("button", { name: `Show terms: ${KIOSK}` }).click();
    await expect(lapsed.locator('[data-part="offer-effects"] p').first()).toHaveText(
      "Not applied:",
    );
    await scan(page);
  });

  test("a game entered with an offer open shows the Offers tab first", async ({ page }) => {
    await start(page);
    await runToOffer(page);
    // A new entry: the tab kept for the session forgotten, as on entering.
    await page.evaluate((id) => sessionStorage.removeItem(`archgm.tab.${id}`), GAME);
    await page.reload();
    await expect(offersTab(page)).toHaveAttribute("aria-selected", "true");
    // The speed read again: x1 pressed, its ground easing in.
    await expect(speedOption(page, "x1")).toHaveAttribute("aria-pressed", "true");
    await expect(openCards(page)).toHaveCount(1);
    // The drop is not replayed.
    await expect(page.locator(".speed-reason")).not.toHaveText("Dropped to x1: an offer arrived.");
    await expectParity(page);
    await scan(page);
  });
});
