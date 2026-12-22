// The Site tab (screens/site; flows/repair-hardware), against a real
// archgm serve on ui-repair: a site opened from its arrival notice, the
// unattended colo's parts, power and array "not known" while the player
// is at the office, going on site from the tab (sent at once, the trip
// shown where the player is); at the office, a spare ordered from the
// shop with the server's price and lead time, and a disk swapped by each
// doer the listing offers, each with the server's delay and cost as the
// listing gives them. Each screen is scanned with axe; the fixtures fail
// any test whose page reports a Content-Security-Policy violation.
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test, type Cli, type CliResult } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

const game = "ui-repair-1";

function json(r: CliResult): Record<string, unknown> {
  expect(r.status, r.stderr).toBe(0);
  return JSON.parse(r.stdout) as Record<string, unknown>;
}

/** Starts a game of ui-repair from its briefing: created and joined with a lease. */
async function start(page: Page): Promise<void> {
  await page.goto("/scenarios/ui-repair");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${game}$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

/**
 * Sends the player to a site from the command line, a minute away, at x10
 * until the arrival notice shows its "Open site" link.
 */
async function travel(page: Page, cli: Cli, site: string, label: string): Promise<void> {
  json(await cli("act", "go_on_site", site, "--game", game, "--json"));
  json(await cli("speed", "10", "--game", game, "--json"));
  await expect(page.getByRole("button", { name: `Open site: ${label}` })).toBeVisible({
    timeout: 20_000,
  });
  json(await cli("speed", "1", "--game", game, "--json"));
}

/** Opens a site's tab from its notice's link, which moves focus to the tab's heading. */
async function openSite(page: Page, label: string): Promise<void> {
  await page
    .getByRole("button", { name: `Open site: ${label}` })
    .first()
    .click();
  await expect(tab(page).locator("h2")).toHaveText(label);
  await expect(tab(page).locator("h2")).toBeFocused();
}

const tab = (page: Page) => page.locator('[data-panel="site"]');
const row = (page: Page, part: string) => tab(page).locator(`[data-part-id="${part}"]`);

/** The scan, once the rows' entering motion has ended. */
async function scan(page: Page): Promise<void> {
  await page.waitForFunction(() =>
    document.getAnimations().every((a) => a.playState !== "running"),
  );
  await expectAccessible(page);
}

interface Doer {
  id: string;
  delay: number;
  cost: string;
}

/** The listing's doers for a part's swap, as the server gives them. */
async function swapDoers(cli: Cli, part: string): Promise<Doer[]> {
  const listing = json(await cli("actions", "--game", game, "--json")) as {
    actions: { kind: string; target: string; params: { by?: { values: Doer[] } } }[];
  };
  const swap = listing.actions.find((a) => a.kind === "swap_part" && a.target === part);
  return swap?.params.by?.values ?? [];
}

test.describe("the Site tab", () => {
  // @test-link [[req_ui_sites_and_hardware]]
  // @test-link [[rule_hardware_status_known_only_where_someone_looks]]
  // @test-link [[rule_go_on_site_action]]
  // @test-link [[specification_ui_v04_screen_slots]]
  test("goes on site, and shows an unattended site's parts as not known", async ({ page, cli }) => {
    await start(page);
    await travel(page, cli, "colo", "The colo");
    await travel(page, cli, "office", "The office");

    await openSite(page, "The colo");
    await expect(tab(page).locator('[data-part="kind"]')).toHaveText("shared premises");
    await expect(tab(page).locator('[data-part="attended"]')).toHaveCount(0);
    for (const part of ["line2", "d3", "p2"]) {
      await expect(row(page, part).locator('[data-part="status"]')).toHaveText("? NOT KNOWN");
    }
    await expect(tab(page).locator('[data-part="power-state"]')).toHaveText("? NOT KNOWN");
    await expect(tab(page).locator('[data-part="array-state"]')).toHaveText("? NOT KNOWN");
    await expect(tab(page)).not.toContainText("WORKING");
    await expect(tab(page).locator('[data-part="where-line"]')).toHaveText("You are at The office");
    await scan(page);

    const go = tab(page).getByRole("button", { name: "Go on site: The colo" });
    await expect(go).toHaveAccessibleDescription("1 min · $20.00 travel");
    await go.click();
    await expect(tab(page).locator('[data-part="site-status"]')).toHaveText(
      "On your way to The colo.",
    );
    await expect(tab(page).locator('[data-part="where-line"]')).toHaveText(
      /^Travelling here · arrives \d\d:\d\d:\d\d UTC/,
    );
    await expect(tab(page).locator('[data-part="where-line"]')).toBeFocused();
    await expect(go).toHaveCount(0);

    // Escape in the panel deselects and moves focus to the site's head on
    // the map, as Deselect (ux D210).
    await page.keyboard.press("Escape");
    await expect(tab(page)).toHaveCount(0);
    const head = page.locator('[data-region="map"] [data-site="colo"] .map-site-hit');
    await expect(head).toBeFocused();
    await expect(head).toHaveAttribute("aria-pressed", "false");
  });

  // @test-link [[req_ui_sites_and_hardware]]
  // @test-link [[rule_order_part_action]]
  // @test-link [[rule_swap_part_action]]
  // @test-link [[rule_who_acts_on_a_repair]]
  // @test-link [[rule_ui_offers_exactly_the_listing]]
  // @test-link [[specification_ui_v04_screen_slots]]
  test("orders a spare, and swaps a disk by each doer offered with the server's delay and cost", async ({
    page,
    cli,
  }) => {
    await start(page);
    await travel(page, cli, "office", "The office");
    await openSite(page, "The office");
    await expect(tab(page).locator('[data-part="attended"]')).toContainText("You are here");
    await expect(tab(page).locator('[data-part="shelf"]')).toHaveText("3 × 4 TB NAS hard drive");

    // The shop's order form: the count, the server's price and lead time, one send.
    const order = tab(page).getByRole("button", { name: "Order 4 TB NAS hard drive…" });
    await order.click();
    const count = tab(page).getByLabel("How many");
    await expect(count).toBeFocused();
    await count.fill("2");
    await expect(tab(page).locator('[data-shop="order-line"]')).toHaveText(
      "2 × $110.00 each · arrives in about 3 days",
    );
    await scan(page);
    await tab(page).locator('[data-shop="place"]').click();
    await expect(tab(page).locator('[data-part="site-status"]')).toHaveText(
      "Order sent: 2 × 4 TB NAS hard drive.",
    );
    await expect(tab(page).locator('[data-part="orders"]')).toContainText(
      "2 × 4 TB NAS hard drive",
    );
    await expect(order).toBeFocused();

    // A swap by each doer the listing offers, in its order, with its delay and cost.
    const doers = await swapDoers(cli, "d1");
    expect(doers.map((d) => d.id).sort()).toEqual(["contractor", "remote_hands", "self"]);
    const who: Record<string, string> = {
      self: "You, on site",
      remote_hands: "Remote hands",
      contractor: "Contractor",
    };
    const money = (cost: string) => (/^0+(\.0+)?$/.test(cost) ? "no cost" : `$${cost}`);
    for (const [i, doer] of doers.entries()) {
      await row(page, "d1").getByRole("button", { name: "Swap Disk d1…" }).click();
      const form = row(page, "d1").locator(".repair-form");
      const options = form.locator(".doer-option");
      await expect(options).toHaveCount(doers.length);
      const listed = await swapDoers(cli, "d1");
      for (const [j, d] of listed.entries()) {
        const option = options.nth(j);
        await expect(option.locator(".doer-who")).toHaveText(who[d.id] ?? d.id);
        await expect(option.locator(".doer-when")).toHaveText(d.delay === 0 ? "now" : /^in /);
        await expect(option.locator(".doer-cost")).toHaveText(money(d.cost));
      }
      await form.locator(`[data-by="${doer.id}"] input`).check();
      if (i === 0) await scan(page);
      await form.locator('[data-part="confirm"]').click();
      await expect(tab(page).locator('[data-part="site-status"]')).toHaveText(
        "Swap of Disk d1 sent.",
      );
      await expect(form).toHaveCount(0);
      const left = 2 - i;
      await expect(
        tab(page).locator(left > 0 ? '[data-part="shelf"]' : '[data-part="shelf-none"]'),
      ).toHaveText(
        left > 0
          ? `${left} × 4 TB NAS hard drive`
          : "No spare on the shelf. Parts you order arrive here.",
      );
    }

    // A swap's notice opens the box's tab, focus on its heading.
    await page.getByRole("button", { name: "Open box: App server" }).first().click();
    const heading = page.getByRole("tabpanel").locator('h2[data-part="panel-title"]');
    await expect(heading).toHaveText("App server");
    await expect(heading).toBeFocused();

    // Escape in the panel deselects and moves focus to the box on the map,
    // as Deselect (ux D210).
    await page.keyboard.press("Escape");
    await expect(heading).toHaveCount(0);
    const app = page.locator('[data-region="map"] [data-box="app"] .map-box-hit');
    await expect(app).toBeFocused();
    await expect(app).toHaveAttribute("aria-pressed", "false");
  });
});
