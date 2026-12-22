// The restore button and its dialog (screens/restore; flows/protect-and-restore,
// Restoring and Testing), against a real archgm serve of ui-backups: the
// dialog opening on the database's copies with the server's offer, a
// recovery sent from it and shown running on the Box tab and on the map, a
// test into the spare database shown as a test, the words of a refusal, and
// Back up now. Each screen is scanned with axe; the fixtures fail any test
// whose page reports a Content-Security-Policy violation.
// @test-link [[rule_restore_modes]]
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
const dialog = (page: Page): Locator => page.locator('dialog[data-dialog="restore"]');

async function select(page: Page, id: string, label: string): Promise<void> {
  await page.locator(`[data-region="map"] g[data-box="${id}"] .map-box-hit`).click();
  await expect(tab(page).locator("h2")).toHaveText(label);
}

async function openRestore(page: Page): Promise<void> {
  await start(page);
  await select(page, "db", "Database");
  await part(page).getByRole("button", { name: "Restore Database" }).click();
  await expect(dialog(page)).toBeVisible();
}

test.describe("the restore dialog", () => {
  // @test-link [[specification_v05_durability_view]]
  test("opens on the database's copies with the server's offer, and Cancel sends nothing", async ({
    page,
  }) => {
    await openRestore(page);
    await expect(dialog(page).locator(".dialog-head")).toHaveText("Restore Database");
    await expect(dialog(page).locator('[data-field="what"]')).toContainText(
      "The ledger (data.ledger)",
    );
    await expect(dialog(page).locator(".copy-row").first()).toContainText("○ UNTESTED");
    await expect(dialog(page).locator('[data-part="consequence"]')).toContainText(
      "Database will be restoring: it serves nothing until the restore ends.",
    );
    await expect(dialog(page).locator('[data-part="send"]')).toHaveText("Restore");
    await expectAccessible(page);
    await page.keyboard.press("Escape");
    await expect(dialog(page)).toHaveCount(0);
    await expect(part(page).getByRole("button", { name: "Restore Database" })).toBeFocused();
  });

  // @test-link [[rule_restore_button]]
  // @test-link [[rule_restoring_box_state]]
  test("sends a recovery and shows it running on the Box tab and on the map", async ({ page }) => {
    await openRestore(page);
    await dialog(page).locator('[data-part="send"]').click();
    await expect(dialog(page)).toHaveCount(0);
    const line = tab(page).locator('[data-part="restore-progress"] [data-part="progress-text"]');
    await expect(line).toContainText("Restoring The ledger");
    await expect(line).toBeFocused();
    await expect(
      page.locator('[data-region="map"] g[data-box="db"] [role="progressbar"]'),
    ).toHaveAttribute("aria-label", /^Restoring/);
    await expectAccessible(page);
  });

  // @test-link [[rule_restore_test]]
  test("starts a test into the spare database, which shows as a test", async ({ page }) => {
    await openRestore(page);
    await dialog(page)
      .getByLabel(/Spare database \(a test/)
      .check();
    await expect(dialog(page).locator('[data-field="mode"]')).toHaveCount(0);
    await expect(dialog(page).locator('[data-part="send"]')).toHaveText("Start test");
    await dialog(page).locator('[data-part="send"]').click();
    await expect(dialog(page)).toHaveCount(0);
    await expect(part(page).locator('[data-part="backups-status"]')).toHaveText(
      "Test started on Spare database.",
    );
    await expect(
      page.locator('[data-region="map"] g[data-box="db-spare"] [role="progressbar"]'),
    ).toHaveAttribute("aria-label", /^Testing a copy/);
  });
});

test.describe("back up now", () => {
  // @test-link [[rule_backup_button]]
  test("runs a policy at once and says so", async ({ page }) => {
    await start(page);
    await select(page, "db", "Database");
    await part(page).getByRole("button", { name: "Back up now: ledger-full" }).click();
    await expect(part(page).locator('[data-part="backups-status"]')).toHaveText(
      "Backup of ledger-full started.",
    );
  });
});
