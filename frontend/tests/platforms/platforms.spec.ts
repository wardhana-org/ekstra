import { randomUUID } from "node:crypto";
import { test, expect, register, continueSession } from "../auth/fixtures";
import type { Page } from "@playwright/test";

async function createPlatform(page: Page, slug: string) {
  await page.goto("/creator/new");
  await page.getByLabel("Platform name", { exact: true }).fill("My studio");
  await page.getByLabel("Platform address", { exact: true }).fill(slug);
  await page.getByLabel("Description (optional)", { exact: true }).fill("My creative work");
  await page.getByRole("button", { name: "Create platform", exact: true }).click();
  await expect(page).toHaveURL(/\/creator\?notice=created$/);
}

test("create privately, edit details, launch and hide the public page", async ({ page, user }) => {
  await register(page, user);
  const slug = `studio-${randomUUID()}`;
  await createPlatform(page, slug.toUpperCase());
  await expect(page.locator("main")).toContainText(`/p/${slug}`);
  await expect(page.locator("main").getByText("Private", { exact: true })).toBeVisible();
  expect((await page.goto(`/p/${slug}`))!.status()).toBe(404);
  await page.goto("/creator/settings");
  expect(await page.getByLabel("Platform address", { exact: true }).count()).toBe(0);
  await page.getByLabel("Platform name", { exact: true }).fill("Edited studio");
  const description = "First line\n<script>window.unwanted = true</script>";
  await page.getByLabel("Description (optional)", { exact: true }).fill(description);
  await page.getByRole("button", { name: "Save details", exact: true }).click();
  await expect(page.locator("main").getByRole("status")).toHaveText("Your platform details were saved.");
  // Visibility uses the saved profile, not text still being edited in another form.
  await page.getByLabel("Platform name", { exact: true }).fill("Unsaved name");
  await page.getByRole("button", { name: "Make public", exact: true }).click();
  await expect(page.locator("main").getByRole("status")).toHaveText("Your platform is now public.");
  await expect(page.getByLabel("Platform name", { exact: true })).toHaveValue("Edited studio");
  expect((await page.goto(`/p/${slug}`))!.status()).toBe(200);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Edited studio");
  await expect(page.locator("main")).toContainText("<script>window.unwanted = true</script>");
  await expect(page.locator("main script")).toHaveCount(0);
  await expect(page.locator("main")).not.toContainText(user.email);
  await page.goto("/creator/settings");
  await page.getByRole("button", { name: "Make private", exact: true }).click();
  await expect(page.locator("main").getByRole("status")).toHaveText("Your platform is now private.");
  expect((await page.goto(`/p/${slug}`))!.status()).toBe(404);
  await page.goto("/creator/new");
  await expect(page).toHaveURL(/\/creator$/);
});

test("creator destination survives login errors and registration", async ({ page, user }) => {
  await page.goto("/creator/new");
  await expect(page).toHaveURL(/\/login\?next=%2Fcreator%2Fnew$/);
  await page.getByLabel("Email", { exact: true }).fill(user.email);
  await page.getByLabel("Password", { exact: true }).fill("incorrect-password");
  await page.getByRole("button", { name: "Log in", exact: true }).click();
  await expect(page).toHaveURL(/\/login\?error=credentials&next=%2Fcreator%2Fnew$/);
  await page.locator("main").getByRole("link", { name: "Create an account", exact: true }).click();
  await page.getByLabel("Email", { exact: true }).fill(user.email);
  await page.getByLabel("Username", { exact: true }).fill(user.username);
  await page.getByLabel("Password", { exact: true }).fill(user.password);
  await page.getByLabel("Confirm password", { exact: true }).fill(user.password);
  await page.getByRole("button", { name: "Create account", exact: true }).click();
  await expect(page).toHaveURL(/\/creator\/new$/);
});

test("duplicate slugs show an error and each browser manages only its own platform", async ({ page, user, playwright, context }) => {
  const slug = `taken-${randomUUID()}`;
  const seed = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await seed.post("/auth/register", { data: { ...user, email: `other-${user.email}`, username: `other-${user.username}` } })).status()).toBe(201);
    expect((await seed.post("/platforms", { data: { name: "Other owner's private platform", slug } })).status()).toBe(201);
    await register(page, user);
    await page.goto("/creator");
    await expect(page.locator("main")).not.toContainText("Other owner's private platform");
    await page.goto("/creator/new");
    await page.getByLabel("Platform name", { exact: true }).fill("My studio");
    await page.getByLabel("Platform address", { exact: true }).fill(slug);
    await page.getByRole("button", { name: "Create platform", exact: true }).click();
    await expect(page.locator("main").getByRole("alert")).toContainText("already in use");
    await createPlatform(page, `mine-${randomUUID()}`);
    const cookieHeader = (await context.cookies()).map((cookie) => `${cookie.name}=${cookie.value}`).join("; ");
    const again = await page.request.post(`${process.env.AUTH_TEST_API_URL}/platforms`, { headers: { Cookie: cookieHeader }, data: { name: "Extra", slug: `extra-${randomUUID()}` } });
    expect(again.status()).toBe(409);
    const other = await seed.get("/me/platform");
    expect((await other.json()).platform.name).toBe("Other owner's private platform");
  } finally { await seed.dispose(); }
});

test("session renewal returns to creator settings and invalid return URLs stay local", async ({ page, context, user, javaScriptEnabled, baseURL }) => {
  await register(page, user);
  await createPlatform(page, `session-${randomUUID()}`);
  await context.clearCookies({ name: "access_token" });
  await page.goto("/creator/settings");
  await continueSession(page, javaScriptEnabled);
  await expect(page).toHaveURL(/\/creator\/settings$/);
  await expect(page.getByLabel("Platform name", { exact: true })).toHaveValue("My studio");
  await context.clearCookies({ name: "access_token" });
  await page.goto("/session?next=//example.com");
  await continueSession(page, javaScriptEnabled);
  await expect(page).toHaveURL(`${baseURL}/account`);
});

test("platform service failure preserves session and a manual retry succeeds", async ({ page, user, context, playwright }) => {
  await register(page, user);
  await createPlatform(page, `outage-${randomUUID()}`);
  await page.goto("/creator/settings");
  const before = await context.cookies();
  const token = before.find((cookie) => cookie.name === "refresh_token")!.value;
  const control = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await control.post("/__test/unavailable", { data: { token } })).ok()).toBe(true);
    await page.getByLabel("Platform name", { exact: true }).fill("Failed edit");
    await page.getByRole("button", { name: "Save details", exact: true }).click();
    await expect(page.locator("main").getByRole("alert")).toContainText("cannot load your platform");
    expect(await context.cookies()).toEqual(before);
    await expect(page.locator("main").getByRole("status")).toHaveCount(0);
  } finally {
    await control.delete("/__test/unavailable", { data: { token } });
    await control.dispose();
  }
  await page.goto("/creator/settings");
  await expect(page.getByLabel("Platform name", { exact: true })).toHaveValue("My studio");
  await page.getByLabel("Platform name", { exact: true }).fill("Successful retry");
  await page.getByRole("button", { name: "Save details", exact: true }).click();
  await expect(page.locator("main").getByRole("status")).toHaveText("Your platform details were saved.");
});

test("a rejected mutation returns to a safe GET without automatically replaying", async ({ page, user, context, playwright }) => {
  await register(page, user);
  await createPlatform(page, `replay-${randomUUID()}`);
  await page.goto("/creator/settings");
  const token = (await context.cookies()).find((cookie) => cookie.name === "refresh_token")!.value;
  const control = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await control.post("/__test/reject-mutation", { data: { token } })).ok()).toBe(true);
    await page.getByLabel("Platform name", { exact: true }).fill("Must not be replayed");
    await page.getByRole("button", { name: "Save details", exact: true }).click();
    await expect(page).toHaveURL(/\/creator\/settings$/);
    await expect(page.getByLabel("Platform name", { exact: true })).toHaveValue("My studio");
    await page.reload();
    await expect(page.getByLabel("Platform name", { exact: true })).toHaveValue("My studio");
  } finally {
    await control.delete("/__test/reject-mutation", { data: { token } });
    await control.dispose();
  }
});
