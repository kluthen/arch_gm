// The measurements' Playwright run (v0.2 build plan, "Measurements and
// hand checks"), kept out of make e2e: its testDir is this directory, which
// the default config's tests/e2e does not include. Run on the reference
// machine, idle, after make build:
//   cd web && ARCHGM_BIN=../bin/archgm npx playwright test \
//     --config tests/measure/playwright.config.ts [--project=chromium]
import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: ".",
  testMatch: "**/*.spec.ts",
  outputDir: "../../test-results/measure",
  retries: 0,
  workers: 1,
  reporter: "list",
  timeout: 10 * 60_000,
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "firefox", use: { ...devices["Desktop Firefox"] } },
  ],
});
