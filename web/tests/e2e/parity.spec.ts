// Parity (v0.2 MS §12; definition of done, item 5), against a real archgm
// serve: for each box, the actions the Box tab offers are exactly the
// actions listing's entries for it (kind, label, and a resize's sizes, in
// the listing's order), and "more actions locked" shows when and only when
// the listing's more_locked is true; in the starting state and with an
// action of the player's in progress, on a scenario that locks an action
// and on one that locks none. On a site box (ui-rebuild), the box's
// rebuild_array and install_part entries are its Hardware part's, not its
// Actions': "Rebuild array" when the listing offers the entry, the free bay's
// install with the entry's models and doers; and each part row offers
// exactly its part's entries, a swap with the entry's models and doers
// (by: self, remote_hands, contractor) in the listing's order, a repair
// ticket where the listing has open_ticket. On each site of ui-repair, the
// Site tab offers exactly the listing's site entries and its parts': Go on
// site where the listing has go_on_site, an Order… control for each of
// order_part's models with its max_count as the count's bound, the site's
// install with the entry's models and doers, and each part row's entries,
// a swap with its models and doers. The fixtures fail any test whose page
// reports a Content-Security-Policy violation.
// @test-link [[req_ui_sites_and_hardware]]
// @test-link [[rule_open_ticket_action]]
// @test-link [[rule_unavailable_actions_absent]]
import type { Page } from "@playwright/test";
import { expect, expectAccessible, test } from "./fixtures";

test.use({ viewport: { width: 1440, height: 900 } });

interface Entry {
  kind: string;
  target: string;
  target_kind: string;
  label: string;
  params: Record<string, { type: string; values?: { id: string; max_count?: number }[] }>;
}

/** A box's entries its Hardware part shows, not its Actions part. */
const HARDWARE_KINDS = new Set(["rebuild_array", "install_part", "restore"]);

interface Listing {
  actions: Entry[];
  more_locked: boolean;
}

/** An action as offered: its kind, its label, and a resize's sizes. */
interface Offered {
  kind: string;
  label: string;
  sizes: string[];
}

/** Starts a game of the scenario from its briefing: created and joined with a lease. */
async function start(page: Page, scenario: string): Promise<string> {
  await page.goto(`/scenarios/${scenario}`);
  await page.getByRole("button", { name: "Start the game" }).click();
  await expect(page).toHaveURL(new RegExp(`/games/${scenario}-1$`));
  await expect(page.getByRole("button", { name: "Leave game" })).toBeVisible();
  return `${scenario}-1`;
}

/** The boxes of the map, by label. */
const BOXES = [
  { id: "app", label: "App server" },
  { id: "db", label: "Database" },
];

/** Selects the box on the map, unless it is the one selected (a second click deselects). */
async function select(page: Page, label: string): Promise<void> {
  const title = page.locator('[data-box-tab="details"] h2');
  if ((await title.count()) > 0 && (await title.textContent()) === label) return;
  await page
    .locator('[data-region="map"]')
    .getByRole("button", { name: new RegExp(`^${label},`) })
    .click();
  await expect(page.locator('[data-box-tab="details"] h2')).toHaveText(label);
}

/** The listing, read from the server as the page's origin. */
async function listing(page: Page, game: string): Promise<Listing> {
  return page.evaluate(async (id) => {
    const r = await fetch(`/v1/games/${id}/actions`);
    return (await r.json()) as Listing;
  }, game);
}

/** What the listing offers on a box. */
function expected(l: Listing, box: string): { actions: Offered[]; locked: boolean } {
  return {
    actions: l.actions
      .filter((a) => a.target_kind === "box" && a.target === box && !HARDWARE_KINDS.has(a.kind))
      .map((a) => ({
        kind: a.kind,
        label: a.label,
        sizes: a.kind === "resize" ? (a.params.size?.values ?? []).map((s) => s.id) : [],
      })),
    locked: l.more_locked,
  };
}

/** What the Box tab offers on the selected box. */
async function offered(page: Page): Promise<{ actions: Offered[]; locked: boolean }> {
  const panel = page.locator('[data-box-tab="details"] > [data-part="actions"]');
  await expect(panel.locator('[data-part="actions-loading"]')).toHaveCount(0);
  return panel.evaluate((el) => ({
    actions: [...el.querySelectorAll<HTMLElement>("[data-action]")].map((a) => {
      const kind = a.dataset.kind ?? "";
      const label =
        kind === "resize"
          ? (a.querySelector(".field-label")?.textContent ?? "")
          : (a.querySelector("button")?.textContent ?? a.querySelector("p")?.textContent ?? "");
      return {
        kind,
        label: label.trim(),
        sizes: [...a.querySelectorAll("option")].map((o) => o.value),
      };
    }),
    locked: el.querySelector('[data-part="locked"]') !== null,
  }));
}

/** The kinds of the selected box's generic Actions part. */
async function offeredKinds(page: Page): Promise<string[]> {
  return page
    .locator('[data-box-tab="details"] > [data-part="actions"] [data-action]')
    .evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.kind ?? ""));
}

/** Each box's offer equals the listing's, read again until both agree. */
// @test-link [[rule_ui_offers_exactly_the_listing]]
// @test-link [[rule_ui_holds_no_rule]]
async function expectParity(page: Page, game: string): Promise<void> {
  for (const box of BOXES) {
    await select(page, box.label);
    await expect(async () => {
      const [l, o] = await Promise.all([listing(page, game), offered(page)]);
      expect(o).toEqual(expected(l, box.id));
    }).toPass({ timeout: 10_000 });
  }
}

/** An enum parameter's values, in the listing's order. */
const ids = (e: Entry, param: string) => (e.params[param]?.values ?? []).map((v) => v.id);

/** The repair form's models and doers, as the page offers them. */
async function formOffer(page: Page, row: string): Promise<{ models: string[]; by: string[] }> {
  const form = page.locator(`${row} form.repair-form`);
  await expect(form).toBeVisible();
  const offer = await form.evaluate((el) => ({
    models: [...el.querySelectorAll<HTMLOptionElement>('[data-part="replacement"] option')].map(
      (o) => o.value,
    ),
    by: [...el.querySelectorAll<HTMLElement>("[data-by]")].map((d) => d.dataset.by ?? ""),
  }));
  await form.locator('[data-part="cancel"]').click();
  await expect(form).toHaveCount(0);
  return offer;
}

/** The selected site box's Hardware part offers exactly the listing's hardware entries. */
// @test-link [[rule_rebuild_array_action]]
// @test-link [[rule_swap_part_action]]
// @test-link [[rule_install_part_action]]
async function expectHardwareParity(page: Page, game: string, box: string): Promise<void> {
  const hardware = page.locator('[data-box-tab="details"] [data-part="hardware"]');
  const l = await listing(page, game);
  const state = await page.evaluate(async (id) => {
    const r = await fetch(`/v1/games/${id}`);
    return (await r.json()) as { inventory: { parts: { id: string; box: string | null }[] }[] };
  }, game);
  const parts = state.inventory.flatMap((i) => i.parts).filter((p) => p.box === box);
  const onBox = l.actions.filter((a) => a.target_kind === "box" && a.target === box);

  const rebuild = onBox.find((a) => a.kind === "rebuild_array");
  const button = hardware.locator('[data-kind="rebuild_array"] button');
  if (rebuild === undefined) await expect(button).toHaveCount(0);
  else await expect(button).toHaveText("Rebuild array");

  const install = onBox.find((a) => a.kind === "install_part");
  const bay = `[data-place="${box}"]`;
  if (install === undefined) {
    await expect(hardware.locator(bay)).toHaveCount(0);
  } else {
    await hardware.locator(`${bay} [data-kind="install_part"]`).click();
    expect(await formOffer(page, bay)).toEqual({
      models: ids(install, "model"),
      by: ids(install, "by"),
    });
  }

  for (const part of parts) {
    const row = `[data-part-id="${part.id}"]`;
    const entries = l.actions.filter((a) => a.target_kind === "part" && a.target === part.id);
    const kinds = await hardware
      .locator(`${row} [data-part="actions"] [data-kind]`)
      .evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.kind));
    expect(kinds, part.id).toEqual(entries.map((e) => e.kind));
    const swap = entries.find((e) => e.kind === "swap_part");
    if (swap !== undefined) {
      await hardware.locator(`${row} button[data-kind="swap_part"]`).click();
      expect(await formOffer(page, row), part.id).toEqual({
        models: ids(swap, "model"),
        by: ids(swap, "by"),
      });
    }
  }
}

/** The game's sites and their parts, as the state gives them. */
async function siteParts(page: Page, game: string): Promise<Map<string, string[]>> {
  const state = await page.evaluate(async (id) => {
    const r = await fetch(`/v1/games/${id}`);
    return (await r.json()) as { inventory: { site: string; parts: { id: string }[] }[] };
  }, game);
  return new Map(state.inventory.map((i) => [i.site, i.parts.map((p) => p.id)]));
}

/**
 * The site, selected from its map frame's head, shows in its Site tab
 * exactly the listing's entries on it and on its parts; the kinds and
 * doers it has checked are returned.
 */
// @test-link [[rule_install_part_action]]
// @test-link [[rule_go_on_site_action]]
// @test-link [[rule_order_part_action]]
async function expectSiteParity(
  page: Page,
  game: string,
  site: { id: string; label: string },
  parts: string[],
): Promise<{ kinds: string[]; doers: string[] }> {
  const map = page.getByRole("group", { name: "Map", exact: true });
  await map.locator(`g.map-site[data-site="${site.id}"] rect.map-site-head`).click();
  const tab = page.locator(`[data-panel="site"][data-site="${site.id}"]`);
  await expect(tab.locator("h2")).toHaveText(site.label);
  await expect(tab.locator('[data-part="go-loading"]')).toHaveCount(0);
  const scope = `[data-panel="site"][data-site="${site.id}"]`;
  const l = await listing(page, game);
  const onSite = l.actions.filter((a) => a.target_kind === "site" && a.target === site.id);
  const checked = { kinds: [] as string[], doers: [] as string[] };
  const check = (e: Entry) => {
    checked.kinds.push(e.kind);
    checked.doers.push(...ids(e, "by"));
  };

  // Go on site, when the listing offers it.
  const go = onSite.find((a) => a.kind === "go_on_site");
  await expect(tab.getByRole("button", { name: `Go on site: ${site.label}` })).toHaveCount(
    go === undefined ? 0 : 1,
  );
  if (go !== undefined) check(go);

  // The shop: an Order… control for each of order_part's models, its
  // count bounded by the model's max_count.
  const order = onSite.find((a) => a.kind === "order_part");
  const ordered = await tab
    .locator('[data-part="shop"] .shop-item:has([data-shop="order"])')
    .evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.model ?? ""));
  const models = order?.params.model?.values ?? [];
  expect(ordered.sort()).toEqual(models.map((m) => m.id).sort());
  for (const m of models) {
    const item = tab.locator(`[data-part="shop"] .shop-item[data-model="${m.id}"]`);
    await item.locator('[data-shop="order"]').click();
    const form = item.locator('[data-shop="order-form"]');
    await expect(form.locator("input")).toHaveAttribute("max", String(m.max_count));
    await form.locator('[data-shop="cancel"]').click();
    await expect(form).toHaveCount(0);
  }
  if (order !== undefined) check(order);

  // The site's install: its models and doers.
  const install = onSite.find((a) => a.kind === "install_part");
  const place = `${scope} [data-place="${site.id}"]`;
  if (install === undefined) {
    await expect(page.locator(place)).toHaveCount(0);
  } else {
    await page.locator(`${place} button[data-kind="install_part"]`).click();
    expect(await formOffer(page, place)).toEqual({
      models: ids(install, "model"),
      by: ids(install, "by"),
    });
    check(install);
  }
  // Nothing on the site the tab does not show.
  expect(
    onSite.filter((a) => !["go_on_site", "order_part", "install_part"].includes(a.kind)),
  ).toEqual([]);

  // Each part row: exactly its part's entries, a swap with its models and doers.
  const rows = await tab
    .locator("[data-part-id]")
    .evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.partId ?? ""));
  expect(rows.sort()).toEqual([...parts].sort());
  for (const part of parts) {
    const row = `${scope} [data-part-id="${part}"]`;
    const entries = l.actions.filter((a) => a.target_kind === "part" && a.target === part);
    const kinds = await page
      .locator(`${row} [data-part="actions"] [data-kind]`)
      .evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.kind));
    expect(kinds, part).toEqual(entries.map((e) => e.kind));
    for (const e of entries) check(e);
    const swap = entries.find((e) => e.kind === "swap_part");
    if (swap !== undefined) {
      await page.locator(`${row} button[data-kind="swap_part"]`).click();
      expect(await formOffer(page, row), part).toEqual({
        models: ids(swap, "model"),
        by: ids(swap, "by"),
      });
    }
  }
  return checked;
}

test.describe("parity with the actions listing", () => {
  test("in the starting state, with nothing locked", async ({ page }) => {
    const game = await start(page, "ui-quiet");
    await expectParity(page, game);
    const l = await listing(page, game);
    expect(l.more_locked).toBe(false);
    expect(l.actions.length).toBeGreaterThan(0);
    await expect(page.locator('[data-part="locked"]')).toHaveCount(0);
    await expectAccessible(page);
  });

  test("in the starting state, with an action locked", async ({ page }) => {
    const game = await start(page, "ui-locked");
    await expectParity(page, game);
    const l = await listing(page, game);
    expect(l.more_locked).toBe(true);
    await expect(page.locator('[data-part="locked"]')).toHaveText("⋯ More actions locked");
    await expectAccessible(page);
  });

  // @test-link [[rule_site_box_never_resized]]
  test("on a site box's hardware: the repairs and their doers", async ({ page }) => {
    const game = await start(page, "ui-rebuild");
    await expectParity(page, game);
    await select(page, "App server");
    const l = await listing(page, game);
    // Every v0.4 repair and doer is on offer in this state.
    const kinds = new Set(l.actions.map((a) => a.kind));
    for (const k of ["rebuild_array", "install_part", "swap_part", "open_ticket"]) {
      expect(kinds.has(k), k).toBe(true);
    }
    const doers = new Set(l.actions.flatMap((a) => ids(a, "by")));
    expect([...doers].sort()).toEqual(["contractor", "remote_hands", "self"]);
    // A site box is never offered a resize.
    expect(l.actions.some((a) => a.kind === "resize" && a.target === "app")).toBe(false);
    // The listing holds still in the starting state: nothing is in progress.
    await expect(page.locator('[data-part="hardware"] [data-kind="rebuild_array"]')).toBeVisible();
    await expectHardwareParity(page, game, "app");
    await expectAccessible(page);
  });

  test("on the Site tab: each site's entries, its shop, its install and its parts", async ({
    page,
  }) => {
    const game = await start(page, "ui-repair");
    const parts = await siteParts(page, game);
    const kinds = new Set<string>();
    const doers = new Set<string>();
    for (const site of [
      { id: "office", label: "The office" },
      { id: "colo", label: "The colo" },
    ]) {
      const checked = await expectSiteParity(page, game, site, parts.get(site.id) ?? []);
      for (const k of checked.kinds) kinds.add(k);
      for (const d of checked.doers) doers.add(d);
    }
    // Every Site tab entry and doer was checked.
    expect([...kinds].sort()).toEqual([
      "go_on_site",
      "install_part",
      "open_ticket",
      "order_part",
      "swap_part",
    ]);
    expect([...doers].sort()).toEqual(["contractor", "remote_hands", "self"]);
    await expectAccessible(page);
  });

  // @test-link [[rule_restore_button]]
  // @test-link [[rule_backup_button]]
  test("on the backups part: the restore button and each policy's back up now", async ({
    page,
  }) => {
    const game = await start(page, "ui-backups");
    const backups = page.locator('[data-box-tab="details"] [data-part="box-backups"]');
    const policies = await page.evaluate(async (id) => {
      const r = await fetch(`/v1/games/${id}`);
      const state = (await r.json()) as {
        durability: { policies: { id: string; source: string; continuous?: boolean }[] };
      };
      return state.durability.policies;
    }, game);
    for (const box of [
      { id: "app", label: "App server" },
      { id: "db", label: "Database" },
      { id: "backups", label: "Backups" },
    ]) {
      await select(page, box.label);
      await expect(async () => {
        const l = await listing(page, game);
        // The restore button is on the box exactly when the listing has its entry.
        const restore = l.actions.filter((a) => a.kind === "restore" && a.target === box.id);
        await expect(backups.getByRole("button", { name: `Restore ${box.label}` })).toHaveCount(
          restore.length,
        );
        // Back up now is on a policy row exactly when the listing offers backup on it.
        const offered = new Set(l.actions.filter((a) => a.kind === "backup").map((a) => a.target));
        for (const p of policies.filter((x) => x.source === box.id)) {
          await expect(
            backups.getByRole("button", { name: `Back up now: ${p.id}` }),
            p.id,
          ).toHaveCount(offered.has(p.id) ? 1 : 0);
        }
        // Neither is in the generic Actions list.
        const generic = await offeredKinds(page);
        expect(generic).not.toContain("restore");
        expect(generic).not.toContain("backup");
      }).toPass({ timeout: 10_000 });
    }
    await expectAccessible(page);
  });

  for (const scenario of ["ui-quiet", "ui-locked"]) {
    test(`with the player's action in progress (${scenario})`, async ({ page }) => {
      const game = await start(page, scenario);
      await select(page, "App server");
      await page.getByRole("button", { name: "Restart App server" }).click();
      await expect(page.locator('[data-part="progress"] p')).toHaveText(
        /^Restarting · up at .* UTC$/,
      );
      // The listing omits the restarting box's actions; the tab follows it.
      await expect(async () => {
        const l = await listing(page, game);
        expect(l.actions.filter((a) => a.target === "app")).toEqual([]);
      }).toPass({ timeout: 10_000 });
      await expect(page.locator('[data-part="actions-none"]')).toHaveText(
        "Actions return when the box is up.",
      );
      await expectParity(page, game);
      await expectAccessible(page);
    });
  }
});
