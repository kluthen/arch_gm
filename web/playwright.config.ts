// The browser tests (v0.2 MS §12): Playwright against a real archgm serve
// built with the UI, which each test starts itself (tests/e2e/fixtures.ts).
// Run them through make e2e, which builds archgm first; E2E_SPEC picks a
// spec and E2E_BROWSERS the browsers (Chromium alone in CI's every-push
// job, Firefox too at the wave gate). The whole-game UI step's spec runs
// only against a server named by ARCHGM_E2E_URL (tools/image-check.sh, on
// the game image), never in make e2e.
import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "tests/e2e",
  testMatch: "**/*.spec.ts",
  testIgnore: process.env.ARCHGM_E2E_URL === undefined ? "**/whole-game.spec.ts" : [],
  outputDir: "test-results",
  forbidOnly: process.env.CI !== undefined,
  retries: 0,
  reporter: process.env.CI !== undefined ? [["list"], ["github"]] : "list",
  timeout: 60_000,
  use: {
    trace: "retain-on-failure",
  },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "firefox", use: { ...devices["Desktop Firefox"] } },
  ],
});
