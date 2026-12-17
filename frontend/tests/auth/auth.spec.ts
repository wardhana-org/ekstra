import { test, expect, register, login, continueSession } from "./fixtures";

test("public navigation and protected account routing", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("A home for your creative work");
  await page.locator("main").getByRole("link", { name: "Create an account", exact: true }).click();
  await expect(page).toHaveURL(/\/register$/);
  await page.goto("/account");
  await expect(page).toHaveURL(/\/login$/);
  await page.getByRole("link", { name: "Forgot your password?" }).click();
  await expect(page.locator("main")).toContainText("Password reset is not available yet");
});

test("register, persist session, logout and login", async ({ page, context, user }) => {
  await register(page, user);
  await expect(page.locator("main")).toContainText(user.email);
  const cookies = await context.cookies();
  for (const name of ["access_token", "refresh_token"]) {
    const cookie = cookies.find((cookie) => cookie.name === name);
    expect(cookie).toMatchObject({ httpOnly: true, sameSite: "Lax", path: "/", secure: false });
    expect(cookie!.expires).toBeGreaterThan(Date.now() / 1000);
    expect(await page.content()).not.toContain(cookie!.value);
  }
  await page.reload();
  await expect(page.locator("main")).toContainText(user.username);
  for (const route of ["/login", "/register"]) {
    await page.goto(route);
    await expect(page).toHaveURL(/\/account$/);
  }
  await page.locator("main").getByRole("button", { name: "Log out", exact: true }).click();
  await expect(page).toHaveURL(/\/login\?notice=signed-out$/);
  expect((await context.cookies()).filter((cookie) => cookie.name.endsWith("_token"))).toHaveLength(0);
  // Replaying the old access cookie must fail server-side, too.
  const oldAccess = cookies.find((cookie) => cookie.name === "access_token")!;
  const replay = await page.request.get(`${process.env.AUTH_TEST_API_URL}/auth/me`, { headers: { Cookie: `access_token=${oldAccess.value}` } });
  expect(replay.status()).toBe(401);
  await login(page, user.email, "incorrect-password");
  await expect(page.locator("main").getByRole("alert")).toHaveText("The email or password is incorrect.");
  await login(page, user.email, user.password);
  await expect(page).toHaveURL(/\/account$/);
});

test("registration errors do not authenticate the browser", async ({ page, context, user, playwright }) => {
  await page.goto("/register");
  await page.getByLabel("Email", { exact: true }).fill(user.email);
  await page.getByLabel("Username", { exact: true }).fill(user.username);
  await page.getByLabel("Password", { exact: true }).fill(user.password);
  await page.getByLabel("Confirm password", { exact: true }).fill("different-password");
  await page.getByRole("button", { name: "Create account", exact: true }).click();
  await expect(page.locator("main").getByRole("alert")).toHaveText("Your passwords do not match.");
  expect(await context.cookies()).toHaveLength(0);
  // Seed a separate session through the real API, without authenticating this browser.
  const api = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await api.post("/auth/register", { data: user })).status()).toBe(201);
    await page.goto("/register");
    await page.getByLabel("Email", { exact: true }).fill(user.email);
    await page.getByLabel("Username", { exact: true }).fill(`${user.username}-other`);
    await page.getByLabel("Password", { exact: true }).fill(user.password);
    await page.getByLabel("Confirm password", { exact: true }).fill(user.password);
    await page.getByRole("button", { name: "Create account", exact: true }).click();
    await expect(page.locator("main").getByRole("alert")).toContainText("email already exists");
    await page.goto("/register");
    await page.getByLabel("Email", { exact: true }).fill(`other-${user.email}`);
    await page.getByLabel("Username", { exact: true }).fill(user.username);
    await page.getByLabel("Password", { exact: true }).fill(user.password);
    await page.getByLabel("Confirm password", { exact: true }).fill(user.password);
    await page.getByRole("button", { name: "Create account", exact: true }).click();
    await expect(page.locator("main").getByRole("alert")).toContainText("username is already in use");
    expect(await context.cookies()).toHaveLength(0);
  } finally { await api.dispose(); }
});

test("expired access renews once and blocks external return URLs", async ({ page, context, user, javaScriptEnabled }) => {
  await register(page, user);
  const oldRefresh = (await context.cookies()).find((cookie) => cookie.name === "refresh_token")!.value;
  await context.clearCookies({ name: "access_token" });
  await page.goto("/account");
  await continueSession(page, javaScriptEnabled);
  await expect(page).toHaveURL(/\/account$/);
  expect((await context.cookies()).find((cookie) => cookie.name === "refresh_token")!.value).not.toBe(oldRefresh);
  await context.clearCookies({ name: "access_token" });
  await page.goto("/session?next=https://example.com");
  await continueSession(page, javaScriptEnabled);
  await expect(page).toHaveURL(`${process.env.AUTH_TEST_BASE_URL}/account`);
});

test("invalid refresh ends the session and clears cookies", async ({ page, context, baseURL, javaScriptEnabled }) => {
  await context.addCookies([{ name: "refresh_token", value: "invalid-token", url: baseURL!, httpOnly: true, sameSite: "Lax" }]);
  await page.goto("/account");
  await continueSession(page, javaScriptEnabled);
  await expect(page).toHaveURL(/\/login\?notice=expired$/);
  await expect(page.getByRole("status")).toContainText("Your session ended");
  expect(await context.cookies()).toHaveLength(0);
});

test("concurrent refresh conflict preserves cookies and offers a retry", async ({ page, context, user, playwright, baseURL }) => {
  await register(page, user);
  const oldRefresh = (await context.cookies()).find((cookie) => cookie.name === "refresh_token")!;
  await context.clearCookies({ name: "access_token" });
  // Suppress automatic submission, so a second client can rotate twice first.
  await page.goto("/session?error=service");
  const api = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await api.post("/auth/refresh", { headers: { Cookie: `refresh_token=${oldRefresh.value}` } })).status()).toBe(204);
    // The API context's cookie jar now holds R2; exchange it for R3 while the browser still has R1.
    expect((await api.post("/auth/refresh")).status()).toBe(204);
    await page.getByRole("button", { name: "Continue session", exact: true }).click();
    await expect(page).toHaveURL(/\/session\?error=conflict/);
    await expect(page.locator("main").getByRole("alert")).toContainText("Another request renewed this session");
    expect((await context.cookies()).find((cookie) => cookie.name === "refresh_token")!.value).toBe(oldRefresh.value);
    // Model the winning response arriving in this browser, then retry.
    const fresh = (await api.storageState()).cookies;
    await context.addCookies(fresh.map((cookie) => ({ ...cookie, domain: new URL(baseURL!).hostname })));
    await page.getByRole("button", { name: "Continue session", exact: true }).click();
    await expect(page).toHaveURL(/\/account$/);
    await expect(page.locator("main")).toContainText(user.email);
  } finally { await api.dispose(); }
});

test("service failures preserve cookies and allow logout retry", async ({ page, context, user, playwright }) => {
  await register(page, user);
  const before = await context.cookies();
  const token = before.find((cookie) => cookie.name === "refresh_token")!.value;
  const control = await playwright.request.newContext({ baseURL: process.env.AUTH_TEST_API_URL });
  try {
    expect((await control.post("/__test/unavailable", { data: { token } })).ok()).toBe(true);
    await page.locator("main").getByRole("button", { name: "Log out", exact: true }).click();
    await expect(page).toHaveURL(/\/account\?error=logout$/);
    await expect(page.locator("main").getByRole("alert")).toContainText("cannot load your account");
    expect(await context.cookies()).toEqual(before);
    await page.goto("/session");
    await expect(page.locator("main").getByRole("alert")).toContainText("cannot reach the sign-in service");
    await page.getByRole("button", { name: "Continue session", exact: true }).click();
    await expect(page).toHaveURL(/\/session\?error=service/);
    expect(await context.cookies()).toEqual(before);
  } finally {
    await control.delete("/__test/unavailable", { data: { token } });
    await control.dispose();
  }
  await page.goto("/account");
  await page.locator("main").getByRole("button", { name: "Log out", exact: true }).click();
  await expect(page).toHaveURL(/\/login\?notice=signed-out$/);
});

test("separate browsers never share an authenticated account", async ({ browser, page, user, baseURL, javaScriptEnabled }) => {
  await register(page, user);
  const other = await browser.newContext({ baseURL, javaScriptEnabled });
  try {
    const otherPage = await other.newPage();
    await otherPage.goto("/account");
    await expect(otherPage).toHaveURL(/\/login$/);
    await expect(otherPage.locator("body")).not.toContainText(user.email);
    const otherUser = { ...user, email: `other-${user.email}`, username: `other-${user.username}` };
    await register(otherPage, otherUser);
    await expect(otherPage.locator("main")).toContainText(otherUser.email);
    await expect(otherPage.locator("main").getByText(user.email, { exact: true })).toHaveCount(0);
    await page.reload();
    await expect(page.locator("main")).toContainText(user.email);
    await expect(page.locator("main")).not.toContainText(otherUser.email);
  } finally { await other.close(); }
});
