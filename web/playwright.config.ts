// The browser tests (v0.2 MS §12): Playwright against a real archgm serve
// built with the UI, which each test starts itself (tests/e2e/fixtures.ts).
// Run them through make e2e, which builds archgm first; E2E_SPEC picks a
// spec and E2E_BROWSERS the browsers (Chromium alone in CI's every-push
// job, Firefox too at the wave gate).
import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "tests/e2e",
  testMatch: "**/*.spec.ts",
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
