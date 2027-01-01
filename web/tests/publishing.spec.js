import { test, expect } from "@playwright/test";
import assert from "node:assert/strict";

test("publish a multilingual site and isolate HTML", async ({
  page,
  browser,
  baseURL,
}) => {
  const button = (name) => page.getByRole("button", { name, exact: true });
  await page.request.put("/manage/api/languages/ru", {
    data: { enabled: true },
  });
  for (const name of ["News & notes", "Articles"]) {
    await page.request.post("/manage/api/tags", { data: { name } });
  }
  await page.goto("/manage");
  await page.locator("#editor #slug").fill("hello");
  await page.getByLabel("Page language").selectOption("en");
  await page.getByLabel("Search tags").fill("NEWS");
  const news = page.getByRole("checkbox", { name: "News & notes" });
  await news.check();
  await expect(page.getByText("News & notes", { exact: true })).toHaveCount(1);
  await news.uncheck();
  await expect(news).not.toBeChecked();
  await news.check();
  await page.getByLabel("Search tags").fill("Art");
  await page.getByRole("checkbox", { name: "Articles" }).check();
  await page.getByLabel("Search tags").fill("Uncreated tag");
  await expect(page.getByText("No matching tags.")).toBeVisible();
  await page.locator("#source").fill("# Hello");
  await button("Preview").click();
  await page.frameLocator("iframe").locator("h1").waitFor();
  await button("Close").click();
  await button("Publish page").click();
  await page.getByText("Page published.").waitFor();
  await button("Set as home page").click();
  await page.getByText("Current home page").waitFor();
  await page.locator("#source").fill("# Draft");
  await page.getByLabel("Page language").selectOption("ru");
  await page.locator("#format").selectOption("html");
  await page
    .locator("#source")
    .fill(
      '<h1>Привет</h1><script>try{parent.document.title="unsafe"}catch{document.body.dataset.result="isolated"}</script>',
    );
  await button("Preview").click();
  await page.frameLocator("iframe").locator("h1").waitFor();
  assert.equal(
    await page
      .frameLocator("iframe")
      .locator("body")
      .getAttribute("data-result"),
    null,
  );
  await button("Close").click();
  await button("Publish version").click();
  await page.getByText("Version 1 published.").waitFor();
  await page.getByLabel("Page language").selectOption("en");
  assert.equal(await page.locator("#source").inputValue(), "# Draft");
  await page.locator(".version").click();
  assert.equal(
    await page.getByLabel("Revision source").inputValue(),
    "# Hello",
  );
  await button("Close").click();
  await button("Publish version").click();
  await page.getByText("Version 2 published.").waitFor();
  await page.goto("/manage/hello?language=en&version=1");
  await expect(page.getByLabel("Revision source")).toHaveValue("# Hello");
  await button("Close").click();
  await expect(page.locator("#source")).toHaveValue("# Draft");
  await page.setViewportSize({ width: 375, height: 812 });
  assert(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  );
  await page.goto("/");
  assert.equal(await page.locator("h1").innerText(), "Draft");
  await page.locator("#theme").click();
  await page.getByText("News & notes").click();
  await page.getByText("hello").click();
  await page.getByRole("combobox", { name: "Language" }).selectOption("ru");
  await page
    .frameLocator("iframe")
    .locator('body[data-result="isolated"]')
    .waitFor();
  assert.equal(await page.title(), "hello");
  const plain = await browser.newPage({ baseURL, javaScriptEnabled: false });
  await plain.goto("/");
  assert.equal(await plain.locator("h1").innerText(), "Draft");
  assert(await plain.locator("#theme").isHidden());

  await plain.goto("/manage/hello?language=ru");
  await expect(plain.locator("noscript p")).toBeVisible();
  await plain.close();
});

test("theme follows the system until changed and syncs across pages", async ({
  page,
  context,
}) => {
  await page.emulateMedia({ colorScheme: "dark" });
  await page.goto("/manage");
  const source = page.locator("#editor #source");
  await expect(source).toHaveCSS("background-color", "rgb(0, 0, 0)");
  const newPage = page.locator("#editor .new");
  const publish = page.locator("#editor .primary");
  await expect(newPage).toHaveCSS("background-color", "rgb(255, 255, 255)");
  await expect(publish).toHaveCSS("background-color", "rgb(255, 255, 255)");
  await page.emulateMedia({ colorScheme: "light" });
  await expect(source).toHaveCSS("background-color", "rgb(255, 255, 255)");
  await expect(newPage).toHaveCSS("background-color", "rgb(0, 0, 0)");
  await expect(publish).toHaveCSS("background-color", "rgb(0, 0, 0)");
  await expect(page.locator(".toolbar .actions > :last-child")).toHaveId(
    "theme",
  );
  await expect(page.locator("#theme span:visible")).toHaveCSS(
    "mask-image",
    /svg/,
  );
  await page.getByRole("button", { name: "Dark mode" }).click();
  await expect(source).toHaveCSS("background-color", "rgb(0, 0, 0)");

  const reader = await context.newPage();
  await reader.emulateMedia({ colorScheme: "light" });
  await reader.goto("/");
  await expect(reader.locator("body")).toHaveCSS(
    "background-color",
    "rgb(0, 0, 0)",
  );
  await reader.getByRole("button", { name: "Light mode" }).click();
  await expect(source).toHaveCSS("background-color", "rgb(255, 255, 255)");
  await page.emulateMedia({ colorScheme: "dark" });
  await page.reload();
  await expect(source).toHaveCSS("background-color", "rgb(255, 255, 255)");
});

test("show only the editor shell during startup and offer retry on failure", async ({
  page,
}) => {
  const request = new Promise((resolve) =>
    page.route("**/manage/api/pages", resolve),
  );
  await page.goto("/manage");
  const route = await request;
  await expect(page.locator("#basic")).toHaveCount(0);
  await expect(page.getByRole("status")).toBeVisible();
  await route.abort();
  await expect(page.getByRole("alert")).toBeVisible();
});

test("keep the editor visible until the next page is ready", async ({
  page,
}) => {
  await page.goto("/manage");
  await page.locator("#slug").fill("steady");
  await page.locator("#source").fill("Still here");
  await page.evaluate(() => {
    window.originalDocument = document;
  });

  async function pauseCatalog() {
    let capture;
    const pending = new Promise((resolve) => {
      capture = resolve;
    });
    await page.route("**/manage/api/pages", (route) => {
      if (route.request().method() === "GET") capture(route);
      else return route.continue();
    });
    return { pending };
  }

  const { pending } = await pauseCatalog();
  await page.getByRole("button", { name: "Publish page" }).click();
  const publish = await pending;
  await expect(page.locator("#source")).toHaveValue("Still here");
  await expect(page.locator("#loading")).toHaveCount(0);
  await publish.continue();
  await expect(page.locator("h1")).toHaveText("steady");
  await page.unroute("**/manage/api/pages");

  const next = await pauseCatalog();
  await page.getByText("New page", { exact: true }).click();
  const route = await next.pending;
  await expect(page.locator("h1")).toHaveText("steady");
  await expect(page.locator("#source")).toHaveValue("Still here");
  await route.continue();
  await page.unroute("**/manage/api/pages");
  await expect(page.locator("h1")).toHaveText("New page");
  await page.goBack();
  await expect(page.locator("h1")).toHaveText("steady");
  await page.goForward();
  await expect(page.locator("h1")).toHaveText("New page");
  await page.getByRole("link", { name: "steady" }).click();
  await expect(page.locator("#source")).toHaveValue("Still here");
  assert(await page.evaluate(() => document === window.originalDocument));
  await page.locator("#source").fill("Unsaved");
  page.once("dialog", (dialog) => dialog.dismiss());
  await page.locator(".new").click();
  await expect(page.locator("#source")).toHaveValue("Unsaved");
  page.once("dialog", (dialog) => dialog.dismiss());
  await page.goBack();
  await expect(page).toHaveURL(/manage\/steady$/);
  await expect(page.locator("#source")).toHaveValue("Unsaved");
});

test("find published pages by title or slug", async ({ page, request }) => {
  for (const [slug, title] of [
    ["trail-log", "Field Notes"],
    ["no-title", ""],
  ]) {
    const response = await request.post("/manage/api/pages", {
      data: { slug, title, source: "Hello", format: "markdown" },
    });
    expect(response.status()).toBe(201);
  }
  await page.goto("/manage");
  const search = page.getByRole("searchbox", { name: "Find a page" });
  const links = page
    .getByRole("navigation", { name: "Published pages" })
    .locator("a");
  await expect(links.filter({ hasText: "no-title" })).toBeVisible();
  for (const query of ["  fIeLd  ", "TRAIL"]) {
    await search.fill(query);
    await expect(links).toHaveText(["Field Notes"]);
    await expect(links).toHaveAttribute("href", "/manage/trail-log");
  }
  await search.fill("missing-page");
  await expect(page.getByText("No matching pages.")).toBeVisible();
});

test("create and edit a tag before assigning pages", async ({ page }) => {
  await page.goto("/manage");
  await page.getByText("Manage tags").click();
  await page.locator("#theme").click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.getByRole("button", { name: "New tag" }).click();
  const dialog = page.getByRole("dialog");
  async function expectCompactDialog() {
    const extraSpace = await dialog.evaluate((element) => {
      const buttons = element.querySelector(".actions");
      return (
        element.getBoundingClientRect().bottom -
        buttons.getBoundingClientRect().bottom -
        parseFloat(getComputedStyle(element).paddingBottom)
      );
    });
    expect(extraSpace).toBeLessThan(2);
  }
  await expectCompactDialog();
  await dialog.getByLabel("Name").fill("Travel");
  await dialog.getByLabel("Description").fill("Trip reports");
  await dialog.getByText("Create tag").click();
  await page
    .locator("section")
    .filter({ hasText: "Travel" })
    .getByText("Edit")
    .click();
  await expect(dialog.getByLabel("Description")).toHaveValue("Trip reports");
  await expectCompactDialog();
  await dialog.getByLabel("Name").fill("Field trips");
  await dialog.getByLabel("Description").fill("Reports from the field");
  await dialog.getByLabel("Show in public navigation").uncheck();
  await dialog.getByText("Save changes").click();
  await page.getByRole("link", { name: "Field trips" }).click();
  await expect(page.locator("main")).toContainText("Reports from the field");
  await expect(page.locator("header")).not.toContainText("Field trips");
  await page.goto("/manage?section=tags");
  await page
    .locator("section")
    .filter({ hasText: "Field trips" })
    .getByText("Edit")
    .click();
  page.once("dialog", (d) => d.accept());
  await dialog.getByText("Delete tag").click();
  await expect(page.getByText("Field trips")).toHaveCount(0);
});

test("tag changes save independently of drafts and revisions", async ({
  page,
}) => {
  await page.request.post("/manage/api/tags", { data: { name: "Settings" } });
  const path = "/manage/api/pages/tag-settings";
  await page.request.post("/manage/api/pages", {
    data: { slug: "tag-settings", format: "markdown", source: "Published" },
  });
  await page.goto("/manage/tag-settings");
  const source = page.locator("#source");
  await source.fill("Unpublished changes");
  const option = page.getByRole("checkbox", { name: "Settings" });
  for (const assigned of [true, false]) {
    const saved = page.waitForResponse((r) => r.url().endsWith(path + "/tags"));
    await option.setChecked(assigned);
    expect((await saved).ok()).toBe(true);
    const current = await (await page.request.get(path)).json();
    expect(current.tags).toEqual(assigned ? ["Settings"] : []);
    expect(current.source).toBe("Published");
    expect(current.versions).toHaveLength(1);
    await expect(source).toHaveValue("Unpublished changes");
  }
  await page.route("**" + path + "/tags", (route) =>
    route.fulfill({ status: 422, json: { error: "Tag unavailable" } }),
  );
  await option.click();
  await expect(page.getByRole("alert")).toHaveText("Tag unavailable");
  await expect(option).not.toBeChecked();
  await expect(source).toHaveValue("Unpublished changes");
});

test("manage languages and persist the reader choice across tags", async ({
  page,
}) => {
  await page.request.post("/manage/api/tags", { data: { name: "Reports" } });
  await page.request.post("/manage/api/pages", {
    data: {
      slug: "reports",
      tags: ["Reports"],
      source: "Reports",
      format: "markdown",
    },
  });
  await page.goto("/manage?section=languages");
  await expect(page.getByText("Add language")).toHaveCount(0);
  const dialog = page.getByRole("dialog");
  const russian = page.locator("section").filter({ hasText: "Русский" });
  await russian.getByText("Edit").click();
  await dialog.getByLabel("Enabled on the public site").uncheck();
  await dialog.getByText("Save changes").click();
  await expect(russian).toContainText("Disabled");
  await russian.getByText("Edit").click();
  await dialog.getByRole("link", { name: "reports", exact: true }).click();
  await expect(page.getByLabel("Page language")).toHaveValue("ru");
  await expect(page.locator("#source")).toHaveValue("");
  await page.getByLabel("Page language").selectOption("en");
  await expect(page.locator("#source")).toHaveValue("Reports");
  await page.goto("/manage?section=languages");
  await russian.getByText("Edit").click();
  await dialog.getByLabel("Enabled on the public site").check();
  await dialog.getByText("Save changes").click();
  await expect(dialog).toHaveCount(0);
  await page.reload();
  await expect(russian).toContainText("Русский");
  await page
    .locator("section")
    .filter({ hasText: "English" })
    .getByText("Edit")
    .click();
  await expect(
    dialog.getByRole("link", { name: "reports", exact: true }),
  ).toHaveCount(0);
  await expect(dialog.getByText("Delete language")).toHaveCount(0);
  await dialog.getByText("Cancel").click();
  await page.goto("/manage?section=tags");
  const tag = page.locator("section").filter({ hasText: "Reports" }).first();
  await tag.getByText("Edit").click();
  await dialog.getByLabel("Description").fill("All reports");
  await dialog.getByLabel("Language").selectOption("ru");
  await dialog.getByLabel("Name").fill("Отчёты");
  await dialog.getByLabel("Description").fill("Все отчёты");
  await dialog.getByLabel("Language").selectOption("en");
  await expect(dialog.getByLabel("Description")).toHaveValue("All reports");
  await dialog.getByText("Save changes").click();
  await expect(tag).toContainText("All reports");
  await page.goto("/public/reports");
  const other = await page.context().newPage();
  await other.goto("/tags?tag=Reports");
  await page.getByRole("combobox", { name: "Language" }).selectOption("ru");
  await expect(other.locator("h1")).toHaveText("Отчёты");
  await page.getByRole("link", { name: "Отчёты" }).click();
  await expect(page.locator("h1")).toHaveText("Отчёты");
  await expect(page.locator(".tag-description")).toHaveText("Все отчёты");
  await expect(page.locator(".brand")).toHaveText("Главная");
});
