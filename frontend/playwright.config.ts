import { defineConfig, devices } from "@playwright/test";

// Tests deliberately require the disposable test stack; no development URL fallback.
if (!process.env.AUTH_TEST_BASE_URL || !process.env.AUTH_TEST_API_URL) {
  throw new Error("Run the isolated auth test stack; see ../TESTING.md");
}
for (const value of [process.env.AUTH_TEST_BASE_URL, process.env.AUTH_TEST_API_URL]) {
  const url = new URL(value);
  if (url.protocol !== "http:" || url.hostname !== "127.0.0.1") {
    throw new Error("Auth tests require the isolated runner's loopback URLs");
  }
}

export default defineConfig({
  testDir: "./tests/auth",
  fullyParallel: true,
  forbidOnly: true,
  retries: 0,
  workers: 2,
  timeout: 30_000,
  globalTimeout: 5 * 60_000,
  expect: { timeout: 10_000 },
  reporter: [["list"], ["html", { open: "never" }]],
  use: {
    baseURL: process.env.AUTH_TEST_BASE_URL,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
    launchOptions: process.env.AUTH_TEST_BROWSER_CHANNEL ? { channel: process.env.AUTH_TEST_BROWSER_CHANNEL } : {},
  },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "chromium-no-js", use: { ...devices["Desktop Chrome"], javaScriptEnabled: false } },
  ],
});
