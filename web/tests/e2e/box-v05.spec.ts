// The Box tab's disk and data (screens/box-details, Gauges: Disk gauge, NAS
// gauge, No metric; Data; Resize), against a real archgm serve of
// ui-more-boxes: a database's CPU, MEM and DISK with the capacity in
// DISK's range line, its Data part by name, the resize offer's disk in use
// beside each size, a NAS's DISK alone and cloud object storage's "not
// monitored" with no history, and the Costs tab's object storage row.
// Each screen is scanned with axe; the fixtures fail any test whose page
// reports a Content-Security-Policy violation.
import type { Locator, Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

async function start(page: Page): Promise<void> {
  await page.goto("/scenarios/ui-more-boxes");
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(/\/games\/ui-more-boxes-1$/);
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
}

const tab = (page: Page): Locator => page.locator('[data-box-tab="details"]');

async function select(page: Page, id: string, label: string): Promise<void> {
  await page.locator(`[data-region="map"] g[data-box="${id}"] .map-box-hit`).click();
  await expect(tab(page).locator("h2")).toHaveText(label);
}

test.describe("the Box tab's disk and data", () => {
  // @test-link [[rule_disk_gauge_host_metric]]
  // @test-link [[rule_resize_offer_shows_disk_usage]]
  test("a database shows CPU, MEM and DISK, its data by name and the disk in use", async ({
    page,
  }) => {
    await start(page);
    await select(page, "db-main-1", "Main database");
    const gauges = tab(page).locator('[data-part="gauges"]');
    await expect(gauges.locator(".gauge-label")).toHaveText(["CPU", "MEM", "DISK"]);
    await expect(gauges.locator('[data-metric="disk"] .stat-sub')).toContainText("of 100 GB");
    await expect(tab(page).locator('[data-part="data"] li')).toContainText("data.orders");
    const offer = tab(page).locator('[data-kind="resize"]');
    await expect(offer.locator('[data-part="disk-in-use"]')).toContainText("Disk in use:");
    await expect(offer.locator("option").first()).toContainText("GB disk");
    await expectAccessible(page);
  });

  // @test-link [[rule_disk_gauge_host_metric]]
  // @test-link [[rule_object_storage_kind]]
  test("a NAS shows DISK alone and cloud object storage is not monitored", async ({ page }) => {
    await start(page);
    await select(page, "nas-1", "Office NAS");
    await expect(tab(page).locator('[data-part="gauges"] .gauge-label')).toHaveText(["DISK"]);
    await expect(tab(page).locator(".kind-tag")).toHaveText("NAS");
    await expectAccessible(page);

    await select(page, "assets-1", "Catalogue images");
    await expect(tab(page).locator('[data-part="gauges"]')).toContainText(
      "not monitored: no basic sensor reads object storage.",
    );
    await expect(tab(page).locator(".gauge")).toHaveCount(0);
    await expect(tab(page).locator('[data-part="history"]')).toHaveCount(0);
    await expect(tab(page).locator('[data-part="size"] .panel-figure')).toContainText(
      "per GB-month",
    );
    await expectAccessible(page);
  });

  // @test-link [[rule_player_view_costs_block]]
  test("the Costs tab words object storage's row per GB stored", async ({ page }) => {
    await start(page);
    await page.getByRole("tab", { name: "Costs" }).click();
    const row = page
      .locator('table[data-table="hosting"] tbody tr')
      .filter({ hasText: "Catalogue images" });
    await expect(row).toContainText("per GB-month · $");
    await expect(row).toContainText(/Billed per GB stored|so far/);
    await expectAccessible(page);
  });
});
