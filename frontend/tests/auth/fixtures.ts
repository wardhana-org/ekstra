import { randomUUID } from "node:crypto";
import { test as base, expect, type Page } from "@playwright/test";

interface TestUser { email: string; username: string; password: string; }

export const test = base.extend<{ user: TestUser }>({
  // No parent fixture is needed; Playwright requires a destructured first argument.
  user: async ({}, provide) => {
    const id = randomUUID();
    await provide({ email: `auth-${id}@example.com`, username: `auth-${id.replaceAll("-", "").slice(0, 16)}`, password: "test-password-12345" });
  },
});
export { expect };

export async function register(page: Page, user: TestUser) {
  await page.goto("/register");
  await page.getByLabel("Email", { exact: true }).fill(user.email);
  await page.getByLabel("Username", { exact: true }).fill(user.username);
  await page.getByLabel("Password", { exact: true }).fill(user.password);
  await page.getByLabel("Confirm password", { exact: true }).fill(user.password);
  await page.getByRole("button", { name: "Create account", exact: true }).click();
  await expect(page).toHaveURL(/\/account$/);
}

export async function login(page: Page, email: string, password: string) {
  await page.goto("/login");
  await page.getByLabel("Email", { exact: true }).fill(email);
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Log in", exact: true }).click();
}

export async function continueSession(page: Page, javaScriptEnabled: boolean | undefined) {
  if (javaScriptEnabled === false) {
    await expect(page).toHaveURL(/\/session(?:\?|$)/);
    await page.getByRole("button", { name: "Continue session", exact: true }).click();
  }
}
