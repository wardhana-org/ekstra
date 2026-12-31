import { randomUUID } from "node:crypto";
import type { Page } from "@playwright/test";
import { test, expect, register, continueSession } from "../auth/fixtures";

async function setup(page: Page) {
  await page.goto("/creator/new");
  await page.getByLabel("Platform name", { exact: true }).fill("Video studio");
  await page.getByLabel("Platform address", { exact: true }).fill(`draft-${randomUUID()}`);
  await page.getByRole("button", { name: "Create platform", exact: true }).click();
  await expect(page).toHaveURL(/\/creator\?notice=created$/);
  await page.getByRole("link", { name: "Content", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Video drafts", exact: true })).toBeVisible();
}

async function createDraft(page: Page) {
  await page.getByRole("link", { name: "New video", exact: true }).click();
  await expect(page).toHaveURL(/\/creator\/content\/new\?compose=[0-9a-f-]+$/);
  await page.getByRole("button", { name: "Create video draft", exact: true }).click();
  await expect(page).toHaveURL(/\/creator\/content\/[0-9]+\?notice=created$/);
}

test("create, edit and reopen a private video draft without storage", async ({ page, user }) => {
  await register(page, user);
  await setup(page);
  await expect(page.getByText("No video drafts yet.", { exact: true })).toBeVisible();
  await createDraft(page);
  const editor = page.url().split("?")[0];
  await expect(page.getByLabel("Title", { exact: true })).toHaveValue("Untitled video");
  await expect(page.getByText("Video uploads are not available yet.", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: /publish|upload/i })).toHaveCount(0);
  await page.getByLabel("Title", { exact: true }).fill("My first video");
  const summary = "<script>window.unwanted = true</script>\nA plain-text summary";
  await page.getByLabel("Summary (optional)", { exact: true }).fill(summary);
  await page.getByRole("button", { name: "Save draft", exact: true }).click();
  await expect(page.locator("main").getByRole("status")).toHaveText("Your draft details were saved.");
  await expect(page.getByLabel("Title", { exact: true })).toHaveValue("My first video");
  await expect(page.getByLabel("Summary (optional)", { exact: true })).toHaveValue(summary);
  await expect(page.locator("main script")).toHaveCount(0);
  await page.getByRole("link", { name: "Back to content", exact: true }).click();
  await expect(page.getByRole("link", { name: "My first video", exact: true })).toHaveCount(1);
  await page.getByRole("link", { name: "My first video", exact: true }).click();
  await expect(page).toHaveURL(editor);
  await page.getByLabel("Title", { exact: true }).fill("😀".repeat(255));
  await page.getByRole("button", { name: "Save draft", exact: true }).click();
  await expect(page.locator("main").getByRole("status")).toHaveText("Your draft details were saved.");
  await page.getByLabel("Title", { exact: true }).fill("😀".repeat(256));
  await page.getByRole("button", { name: "Save draft", exact: true }).click();
  await expect(page.locator("main").getByRole("alert")).toContainText("1–255 characters");
  await expect(page.getByLabel("Title", { exact: true })).toHaveValue("😀".repeat(255));
});

test("lost creation response preserves the compose key and creates one draft", async ({ page, user, context, playwright }) => {
  await register(page, user); await setup(page);
  await page.getByRole("link", { name: "New video", exact: true }).click();
  const compose = new URL(page.url()).searchParams.get("compose");
  const token = (await context.cookies()).find((c) => c.name === "refresh_token")!.value;
  const control = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await control.post("/__test/lose-draft-response", { data: { token } })).ok()).toBe(true);
    await page.getByRole("button", { name: "Create video draft", exact: true }).click();
    await expect(page.locator("main").getByRole("alert")).toContainText("could not confirm");
    expect(new URL(page.url()).searchParams.get("compose")).toBe(compose);
    await page.getByRole("button", { name: "Create video draft", exact: true }).click();
    await expect(page).toHaveURL(/\/creator\/content\/[0-9]+\?notice=created$/);
    await page.getByRole("link", { name: "Back to content", exact: true }).click();
    await expect(page.getByRole("link", { name: "Untitled video", exact: true })).toHaveCount(1);
  } finally { await control.delete("/__test/lose-draft-response", { data: { token } }); await control.dispose(); }
});

test("stale editor cannot overwrite a newer saved draft", async ({ page, user, context }) => {
  await register(page, user); await setup(page); await createDraft(page);
  const editor = page.url().split("?")[0];
  const other = await context.newPage();
  try {
    await other.goto(editor);
    await page.getByLabel("Title", { exact: true }).fill("Winning edit");
    await page.getByRole("button", { name: "Save draft", exact: true }).click();
    await expect(page.locator("main").getByRole("status")).toHaveText("Your draft details were saved.");
    await other.getByLabel("Title", { exact: true }).fill("Stale edit");
    await other.getByRole("button", { name: "Save draft", exact: true }).click();
    await expect(other.locator("main").getByRole("alert")).toContainText("This draft changed");
    await expect(other.getByLabel("Title", { exact: true })).toHaveValue("Winning edit");
  } finally { await other.close(); }
});

test("inactive platform renders existing drafts read-only", async ({ page, user, context, playwright }) => {
  await register(page, user); await setup(page); await createDraft(page);
  const editor = page.url().split("?")[0];
  const token = (await context.cookies()).find((c) => c.name === "refresh_token")!.value;
  const control = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await control.post("/__test/inactive-platform", { data: { token } })).ok()).toBe(true);
    await page.goto(editor);
    await expect(page.locator("main").getByRole("alert")).toHaveText("This draft is read-only.");
    await expect(page.getByRole("button", { name: "Save draft", exact: true })).toHaveCount(0);
    await page.goto("/creator/content");
    await expect(page.getByRole("link", { name: "Untitled video", exact: true })).toBeVisible();
    await expect(page.getByRole("link", { name: "New video", exact: true })).toHaveCount(0);
  } finally { await control.delete("/__test/inactive-platform", { data: { token } }); await control.dispose(); }
});

test("draft editor return path survives login and external destinations remain rejected", async ({ page, user }) => {
  await register(page, user); await setup(page); await createDraft(page);
  const editor = new URL(page.url()).pathname;
  await page.context().clearCookies();
  await page.goto(editor);
  await expect(page).toHaveURL(new RegExp(`/login\\?next=${encodeURIComponent(editor)}$`));
  await page.getByLabel("Email", { exact: true }).fill(user.email);
  await page.getByLabel("Password", { exact: true }).fill(user.password);
  await page.getByRole("button", { name: "Log in", exact: true }).click();
  await expect(page).toHaveURL(new RegExp(`${editor}$`));
  await page.goto("/login?next=https%3A%2F%2Fattacker.example");
  await expect(page).toHaveURL(/\/account$/);
});

test("renewal preserves the compose intent and editor destination", async ({ page, user, context, javaScriptEnabled }) => {
  await register(page, user); await setup(page);
  await page.getByRole("link", { name: "New video", exact: true }).click();
  await expect(page).toHaveURL(/\/creator\/content\/new\?compose=[0-9a-f-]+$/);
  const composePath = new URL(page.url()).pathname + new URL(page.url()).search;
  await context.clearCookies({ name: "access_token" });
  await page.goto(composePath);
  await continueSession(page, javaScriptEnabled);
  await expect(page).toHaveURL(`${process.env.AUTH_TEST_BASE_URL}${composePath}`);
  await page.getByRole("button", { name: "Create video draft", exact: true }).click();
  await expect(page).toHaveURL(/\/creator\/content\/[0-9]+\?notice=created$/);
  const editor = page.url().split("?")[0];
  await context.clearCookies({ name: "access_token" });
  await page.goto(editor);
  await continueSession(page, javaScriptEnabled);
  await expect(page).toHaveURL(editor);
  await expect(page.getByLabel("Title", { exact: true })).toHaveValue("Untitled video");
});

test("service failures preserve cookies and rejected writes are not replayed", async ({ page, user, context, playwright }) => {
  await register(page, user); await setup(page); await createDraft(page);
  const editor = page.url().split("?")[0];
  const before = await context.cookies();
  const token = before.find((c) => c.name === "refresh_token")!.value;
  const control = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await control.post("/__test/unavailable", { data: { token } })).ok()).toBe(true);
    await page.goto(editor);
    await expect(page.locator("main").getByRole("alert")).toContainText("cannot load your drafts");
    expect(await context.cookies()).toEqual(before);
    await control.delete("/__test/unavailable", { data: { token } });
    await page.getByRole("link", { name: "Try again", exact: true }).click();
    await expect(page.getByLabel("Title", { exact: true })).toHaveValue("Untitled video");
    expect((await control.post("/__test/reject-mutation", { data: { token } })).ok()).toBe(true);
    await page.getByLabel("Title", { exact: true }).fill("Must not replay");
    await page.getByRole("button", { name: "Save draft", exact: true }).click();
    await expect(page).toHaveURL(editor);
    await expect(page.getByLabel("Title", { exact: true })).toHaveValue("Untitled video");
  } finally {
    await control.delete("/__test/unavailable", { data: { token } });
    await control.delete("/__test/reject-mutation", { data: { token } });
    await control.dispose();
  }
});

test("20 draft cap is shown and confirmed discard frees a slot", async ({ page, user, context }) => {
  await register(page, user); await setup(page);
  const api = process.env.AUTH_TEST_API_URL!;
  const owned = await context.request.get(`${api}/me/platform`);
  expect(owned.ok()).toBe(true);
  const { platform } = await owned.json();
  for (let i = 0; i < 20; i++) {
    const created = await context.request.post(`${api}/platforms/${platform.id}/content`, {
      data: { contentType: "VIDEO" }, headers: { "Idempotency-Key": randomUUID() },
    });
    expect(created.status()).toBe(201);
  }
  await page.goto("/creator/content");
  await expect(page.getByText("Platform drafts: 20 / 20", { exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: "New video", exact: true })).toHaveCount(0);
  await page.getByRole("link", { name: "Untitled video", exact: true }).first().click();
  const editor = page.url();
  await page.getByRole("link", { name: "Discard draft", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Discard video draft?", exact: true })).toBeVisible();
  await page.getByRole("link", { name: "Keep draft", exact: true }).click();
  await expect(page).toHaveURL(editor);
  await page.getByRole("link", { name: "Discard draft", exact: true }).click();
  await page.getByRole("button", { name: "Discard draft", exact: true }).click();
  await expect(page.locator("main").getByRole("status")).toHaveText("Your draft was discarded.");
  await expect(page.getByText("Platform drafts: 19 / 20", { exact: true })).toBeVisible();
  await createDraft(page);
  await page.getByRole("link", { name: "Back to content", exact: true }).click();
  await expect(page.getByText("Platform drafts: 20 / 20", { exact: true })).toBeVisible();
});
