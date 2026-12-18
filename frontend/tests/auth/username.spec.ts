import { test, expect, register } from "./fixtures";

for (const supplementary of [false, true]) {
  const kind = supplementary ? "supplementary Unicode" : "ASCII";
  test(`registration accepts 32 ${kind} characters`, async ({ page, user }) => {
    const username = user.username + (supplementary ? "😀" : "a").repeat(32 - user.username.length);
    await register(page, { ...user, username });
    await expect(page.locator("main")).toContainText(username);
  });

  test(`registration rejects 33 ${kind} characters`, async ({ page, context, user }) => {
    const username = user.username + (supplementary ? "😀" : "a").repeat(33 - user.username.length);
    await page.goto("/register");
    await expect(page.getByText("Maximum 32 characters.", { exact: true })).toBeVisible();
    await page.getByLabel("Email", { exact: true }).fill(user.email);
    await page.getByLabel("Username", { exact: true }).fill(username);
    await page.getByLabel("Password", { exact: true }).fill(user.password);
    await page.getByLabel("Confirm password", { exact: true }).fill(user.password);
    await page.getByRole("button", { name: "Create account", exact: true }).click();
    await expect(page).toHaveURL(/\/register\?error=invalid$/);
    await expect(page.locator("main").getByRole("alert")).toHaveText("Check your details and try again.");
    expect((await context.cookies()).filter((cookie) => cookie.name.endsWith("_token"))).toHaveLength(0);
    // The same email must remain available after the rejected submission.
    await register(page, user);
  });
}
