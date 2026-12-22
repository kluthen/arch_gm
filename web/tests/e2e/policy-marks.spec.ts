// The policy rows' marks and the policy cap (screens/box-details, Policy
// Rows and Restore and New Policy; screens/backup-policy), against a real
// archgm serve of ui-backup-marks: a continuous policy's chip reading
// stopped from the shipping_stopped notice to the shipping_caught_up one, a
// broken backup revealed by a test marking every policy of its data until
// one is saved again, and New policy… inert with its reason in a game that
// holds as many policies as it can. Each screen is scanned with axe; the
// fixtures fail any test whose page reports a Content-Security-Policy
// violation.
// @test-link [[rule_set_policy_action]]
import type { Locator, Page } from "@playwright/test";
import { expect, expectAccessible, test, type Cli } from "./fixtures";

test.use({ viewport: { width: 1440, height: 1000 } });

const game = "ui-backup-marks-1";

async function start(page: Page): Promise<void> {
  await page.goto("/scenarios/ui-backup-marks");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${game}$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const tab = (page: Page): Locator => page.locator('[data-box-tab="details"]');
const part = (page: Page): Locator => tab(page).locator('[data-part="box-backups"]');
const dialog = (page: Page): Locator => page.locator('dialog[data-dialog="backup-policy"]');

async function select(page: Page, id: string, label: string): Promise<void> {
  await page.locator(`[data-region="map"] g[data-box="${id}"] .map-box-hit`).click();
  await expect(tab(page).locator("h2")).toHaveText(label);
}

/** Runs the game to an instant, at the fastest speed, which then holds. */
async function runTo(cli: Cli, instant: string): Promise<void> {
  const out = await cli("speed", "max", "--until", instant, "--game", game, "--json");
  expect(out.status).toBe(0);
}

test.describe("the policy rows' marks", () => {
  // @test-link [[rule_ui_holds_no_rule]]
  // @test-link [[rule_continuous_backup]]
  // @test-link [[specification_v05_durability_view]]
  test("a continuous policy's chip reads stopped while its target is unreachable", async ({
    page,
    cli,
  }) => {
    await start(page);
    await select(page, "db", "Database");
    const row = part(page).locator('[data-policy="ledger-pitr"]');
    const chip = row.locator('[data-part="shipping-chip"]');
    await expect(chip).toHaveText("● SHIPPING");

    await runTo(cli, "2027-01-04T11:00:00Z");
    await expect(chip).toHaveText("△ STOPPED", { timeout: 30_000 });
    await expect(row.locator('[data-line="shipping-stopped"]')).toHaveText(
      "Shipping stopped: log segments wait on Database's disk.",
    );
    await expectAccessible(page);

    await runTo(cli, "2027-01-04T16:00:00Z");
    await expect(chip).toHaveText("● SHIPPING", { timeout: 30_000 });
    await expect(row.locator('[data-line="shipping-stopped"]')).toHaveCount(0);
  });

  // @test-link [[rule_broken_backup]]
  // @test-link [[specification_v05_durability_view]]
  // @test-link [[specification_ui_v05_durability_slices]]
  test("a revealed broken backup marks every policy of its data until one is saved", async ({
    page,
    cli,
  }) => {
    await start(page);
    await select(page, "db", "Database");
    await runTo(cli, "2027-01-06T06:00:00Z");
    const marked = part(page).locator('.policy-row[data-broken="true"]');
    await expect(marked).toHaveCount(3, { timeout: 30_000 });
    for (const id of ["ledger-full", "ledger-incr", "ledger-pitr"]) {
      await expect(part(page).locator(`[data-policy="${id}"] .policy-broken`)).toHaveText(
        "◆ A copy of The ledger was found unusable: save this policy again to fix its runs",
      );
    }
    await expect(part(page).locator('[data-policy="img-db-01"]')).not.toHaveAttribute(
      "data-broken",
      "true",
    );
    await expectAccessible(page);

    await part(page).getByRole("button", { name: "Edit policy ledger-full" }).click();
    await expect(dialog(page).locator(".policy-broken")).toContainText(
      "A copy of The ledger was found unusable.",
    );
    await expect(dialog(page).locator(".estimate-strip")).toContainText("RPO");
    await expectAccessible(page);
    await dialog(page).getByRole("button", { name: "Save" }).click();
    await expect(dialog(page)).toHaveCount(0);
    await cli("speed", "10", "--game", game, "--json");
    await expect(marked).toHaveCount(0, { timeout: 30_000 });
  });
});

test.describe("the policy cap", () => {
  // @test-link [[rule_ui_offers_exactly_the_listing]]
  // @test-link [[rule_backup_policy]]
  // @test-link [[specification_ui_v05_durability_slices]]
  test("New policy… is inert with its reason while the game holds as many as it can", async ({
    page,
  }) => {
    await start(page);
    await select(page, "db", "Database");
    const button = part(page).getByRole("button", { name: "New policy…" });
    await expect(button).toHaveAttribute("aria-disabled", "true");
    const hint = part(page).locator('[data-part="limit-reached"]');
    await expect(hint).toHaveText(
      "This game holds 16 policies, the most it can. Delete one to set another.",
    );
    await expect(button).toHaveAccessibleDescription(/This game holds 16 policies/);
    await button.click({ force: true });
    await expect(dialog(page)).toHaveCount(0);
    await expectAccessible(page);
    await part(page).getByRole("button", { name: "Edit policy ledger-full" }).click();
    await expect(dialog(page)).toBeVisible();
  });
});
