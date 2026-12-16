import { test, expect } from "./fixtures";

for (const path of ["direct API", "Next.js rewrite"]) {
  test(`blocks a cross-site form through the ${path}`, async ({ page, context, baseURL }) => {
    const target = path === "direct API"
      ? new URL("/auth/login", process.env.AUTH_TEST_DIRECT_API_URL)
      : new URL("/api/auth/login", baseURL);
    const otherSite = new URL("/csrf-check", baseURL);
    otherSite.hostname = "localhost";
    await page.route(otherSite.href, (route) => route.fulfill({
      contentType: "text/html",
      body: `<form method="post" action="${target.href}"><button>Submit</button></form>`,
    }));

    await page.goto(otherSite.href);
    const responsePromise = page.waitForResponse((response) =>
      response.url() === target.href && response.request().method() === "POST",
    );
    await page.getByRole("button", { name: "Submit" }).click();
    const response = await responsePromise;
    expect(response.status()).toBe(403);
    expect(await response.json()).toEqual({ error: "cross-origin request forbidden" });
    expect(await context.cookies()).toEqual([]);
  });
}

test("allows same-origin JSON through the Next.js rewrite", async ({ page, user, javaScriptEnabled }) => {
  test.skip(javaScriptEnabled === false, "Browser fetch requires JavaScript");
  await page.goto("/");
  const status = await page.evaluate(async (details) => {
    const response = await fetch("/api/auth/register", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(details),
    });
    return response.status;
  }, user);
  expect(status).toBe(201);
  await page.goto("/account");
  await expect(page.locator("main")).toContainText(user.email);
});
