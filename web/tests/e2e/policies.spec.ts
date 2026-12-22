// The backups part and the policy editor (screens/box-details, Backups;
// screens/backup-policy), against a real archgm serve of ui-backups: the
// database's tier and policy rows with their summaries, the editor opening
// with its live estimate from the server, a policy created, refused when its
// name is taken, edited and deleted, and the words of each. Each screen is
// scanned with axe; the fixtures fail any test whose page reports a
// Content-Security-Policy violation.
import type { Locator, Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 1000 } });

async function start(page: Page): Promise<void> {
  await page.goto("/scenarios/ui-backups");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(/\/games\/ui-backups-1$/);
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const tab = (page: Page): Locator => page.locator('[data-box-tab="details"]');
const part = (page: Page): Locator => tab(page).locator('[data-part="box-backups"]');
const dialog = (page: Page): Locator => page.locator('dialog[data-dialog="backup-policy"]');

async function select(page: Page, id: string, label: string): Promise<void> {
  await page.locator(`[data-region="map"] g[data-box="${id}"] .map-box-hit`).click();
  await expect(tab(page).locator("h2")).toHaveText(label);
}

test.describe("the backups part", () => {
  // @test-link [[specification_v05_durability_view]]
  test("shows the database's tier and the policies whose source it is", async ({ page }) => {
    await start(page);
    await select(page, "db", "Database");
    await expect(part(page).locator(".tier-line")).toContainText("RPO target 4 h");
    await expect(part(page).locator(".tier-line")).toContainText("RTO target 2 h");
    await expect(part(page).locator(".policy-row")).toHaveCount(3);
    await expect(part(page).locator('[data-policy="ledger-full"] .policy-summary')).toHaveText(
      /^Full, every day at 01:00 UTC → Backups, then Office NAS · kept 14 days/,
    );
    await expect(
      part(page).locator('[data-policy="ledger-full"] [data-line="next-run"]'),
    ).toContainText("Next run");
    await expectAccessible(page);

    await select(page, "backups", "Backups");
    await expect(part(page).locator('[data-part="no-policy"]')).toHaveText(
      "No backup policy protects this box. New policy… sets one.",
    );
  });
});

test.describe("the policy editor", () => {
  // @test-link [[rule_policy_estimate]]
  test("opens on a policy with the server's estimate beside its settings", async ({ page }) => {
    await start(page);
    await select(page, "db", "Database");
    await part(page).getByRole("button", { name: "Edit policy ledger-incr" }).click();
    await expect(dialog(page)).toBeVisible();
    await expect(dialog(page).locator(".dialog-head")).toHaveText("Edit policy ledger-incr");
    const estimate = dialog(page).locator(".policy-estimate");
    await expect(estimate.locator('dd[data-line="rpo"]')).toBeVisible();
    await expect(estimate.locator(".tier-check").first()).toContainText("target 4 h");
    await expect(estimate.locator(".estimate").first()).toHaveText("estimate");
    await expect(dialog(page).locator(".estimate-strip")).toContainText("RPO");
    await expectAccessible(page);
    await page.keyboard.press("Escape");
    await expect(dialog(page)).toHaveCount(0);
  });

  // @test-link [[rule_backup_policy]]
  // @test-link [[rule_set_policy_action]]
  // @test-link [[rule_ui_shows_refusals_in_words]]
  test("creates a policy, and refuses a name already taken", async ({ page }) => {
    await start(page);
    await select(page, "db", "Database");
    await part(page).getByRole("button", { name: "New policy…" }).click();
    await expect(dialog(page).locator(".dialog-head")).toHaveText("New backup policy for Database");
    const name = dialog(page).getByLabel("Name");
    await expect(name).toBeFocused();

    await name.fill("ledger-full");
    await dialog(page).getByRole("button", { name: "Save" }).click();
    await expect(dialog(page).locator('[data-field="name"] .field-error')).toHaveText(
      "A policy called ledger-full already exists. Choose another name.",
    );
    await expect(dialog(page)).toBeVisible();
    await expectAccessible(page);

    await name.fill("ledger-weekly");
    await dialog(page).getByRole("button", { name: "Save" }).click();
    await expect(dialog(page)).toHaveCount(0);
    await expect(part(page).locator('[data-part="backups-status"]')).toHaveText(
      "Policy ledger-weekly saved.",
    );
    const row = part(page).locator('[data-policy="ledger-weekly"]');
    await expect(row).toBeVisible();
    await expect(row.locator(".policy-id")).toBeFocused();
    await expect(row.locator(".policy-summary")).toContainText(
      "Incremental, every day at 02:00 UTC",
    );
    await expect(part(page).locator(".policy-row")).toHaveCount(4);
  });

  test("deletes a policy, its copies kept in a row of their own", async ({ page }) => {
    await start(page);
    await select(page, "db", "Database");
    await part(page).getByRole("button", { name: "Edit policy ledger-full" }).click();
    await dialog(page).getByRole("button", { name: "Delete policy…" }).click();
    await expect(dialog(page).getByRole("button", { name: "Keep it" })).toBeFocused();
    await dialog(page).getByRole("button", { name: "Delete", exact: true }).click();
    await expect(dialog(page)).toHaveCount(0);
    await expect(part(page).locator('[data-part="backups-status"]')).toHaveText(
      "Policy ledger-full deleted.",
    );
    const gone = part(page).locator('[data-policy="ledger-full"]');
    await expect(gone).toContainText("deleted");
    await expect(gone).toContainText("its copies are kept until they expire");
  });

  test("a continuous policy has one destination and no schedule", async ({ page }) => {
    await start(page);
    await select(page, "db", "Database");
    await part(page).getByRole("button", { name: "Edit policy ledger-pitr" }).click();
    await expect(dialog(page).locator(".dest-row")).toHaveCount(1);
    await expect(dialog(page).locator('[data-field="every"]')).toHaveCount(0);
    await expect(dialog(page).locator('[data-part="add-dest"]')).toHaveCount(0);
    await expect(dialog(page).locator('[data-field="where"] legend')).toHaveText("Destination");
  });
});
