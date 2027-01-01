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
  await page.getByLabel("Page language").click();
  await page.getByRole("option", { name: /^English/ }).click();
  await page.getByLabel("Search tags").fill("NEWS");
  const news = page.getByRole("checkbox", { name: "News & notes" });
  await news.check();
  await page.emulateMedia({ colorScheme: "dark" });
  await expect(news).toHaveCSS("accent-color", "rgb(180, 184, 188)");
  await page.emulateMedia({ colorScheme: "light" });
  await expect(news).toHaveCSS("accent-color", "rgb(96, 100, 104)");
  await expect(page.getByText("News & notes", { exact: true })).toHaveCount(1);
  await news.uncheck();
  await expect(news).not.toBeChecked();
  await news.check();
  await page.getByLabel("Search tags").fill("Art");
  await page.getByRole("checkbox", { name: "Articles" }).check();
  await page.getByLabel("Search tags").fill("Uncreated tag");
  await expect(page.getByText("No matching tags.")).toBeVisible();
  await page.locator("#source").fill("# Hello");
  await expect(button("Preview")).toHaveCount(0);
  await expect(
    page.locator(".footer").getByRole("button", { name: "Create", exact: true }),
  ).toBeVisible();
  await button("Create").click();
  await page.getByText("Page created.").waitFor();
  expect((await page.request.get("/public/hello")).status()).toBe(404);
  await button("Publish page").click();
  await page.getByText("Page published.").waitFor();
  await button("Set as home page").click();
  await page.getByText("Current home page").waitFor();
  await button("Unset home page").click();
  await expect(button("Set as home page")).toBeVisible();
  expect((await page.request.get("/", { maxRedirects: 0 })).status()).toBe(200);
  await button("Set as home page").click();
  await page.getByText("Current home page").waitFor();
  await page.locator("#source").fill("# Draft");
  await page.getByLabel("Page language").click();
  await page.getByRole("option", { name: /^Русский/ }).click();
  await page.locator("#format").click();
  await page.getByRole("option", { name: /^HTML/ }).click();
  await page
    .locator("#source")
    .fill(
      '<h1>Привет</h1><script>try{parent.document.title="unsafe"}catch{document.body.dataset.result="isolated"}</script>',
    );
  await button("Save").click();
  await page.getByText("Version 1 saved.").waitFor();
  await page.getByLabel("Page language").click();
  await page.getByRole("option", { name: /^English/ }).click();
  assert.equal(await page.locator("#source").inputValue(), "# Draft");
  await page.locator(".version").click();
  assert.equal(
    await page.getByLabel("Revision source").inputValue(),
    "# Hello",
  );
  await button("Close").click();
  await button("Save").click();
  await page.getByText("Version 2 saved.").waitFor();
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
  const create = page.locator("#editor .primary");
  await expect(newPage).toHaveCSS("background-color", "rgb(255, 255, 255)");
  await expect(create).toHaveCSS("background-color", "rgb(255, 255, 255)");
  await expect(create).toHaveCSS("color", "rgb(0, 0, 0)");
  await page.emulateMedia({ colorScheme: "light" });
  await expect(source).toHaveCSS("background-color", "rgb(255, 255, 255)");
  await expect(newPage).toHaveCSS("background-color", "rgb(0, 0, 0)");
  await expect(create).toHaveCSS("background-color", "rgb(0, 0, 0)");
  await expect(create).toHaveCSS("color", "rgb(255, 255, 255)");
  await expect(page.locator(".topbar > :last-child")).toHaveId("theme");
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
  await page.getByRole("button", { name: "Create", exact: true }).click();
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
    .getByRole("navigation", { name: "All pages" })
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

test("only the home page has a home icon in the sidebar", async ({
  page,
  request,
}) => {
  for (const slug of ["welcome", "about-us"]) {
    const response = await request.post("/manage/api/pages", {
      data: { slug, source: "Hello", format: "markdown" },
    });
    expect(response.status()).toBe(201);
  }
  await page.goto("/manage/welcome");
  await page.getByRole("button", { name: "Publish page", exact: true }).click();
  await page.getByRole("button", { name: "Set as home page" }).click();
  const sidebar = page.getByRole("navigation", { name: "All pages" });
  const marked = sidebar.locator('a:has([aria-label="Home page"])');
  await expect(marked).toHaveAttribute("href", "/manage/welcome");
  await sidebar.locator('a[href="/manage/about-us"]').click();
  await expect(page).toHaveURL(/\/manage\/about-us/);
  await expect(marked).toHaveAttribute("href", "/manage/welcome");
});

test("create and edit a tag before assigning pages", async ({ page }) => {
  await page.goto("/manage");
  await page.getByRole("link", { name: "Tags", exact: true }).click();
  await page.locator("#theme").click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.getByRole("button", { name: "New tag" }).click();
  const settings = page.getByRole("main");
  await settings.getByLabel("Name").fill("Travel");
  await settings.getByLabel("Description").fill("Trip reports");
  await settings.getByText("Create tag").click();
  await page.getByRole("button", { name: "Travel" }).click();
  await expect(settings.getByLabel("Description")).toHaveValue("Trip reports");

  await settings.getByLabel("Name").fill("Field trips");
  await settings.getByLabel("Description").fill("Reports from the field");
  await settings.getByLabel("Show in public navigation").uncheck();
  await settings.getByText("Save changes").click();
  await expect(settings.getByRole("heading")).toHaveText("Field trips");
  const popup = page.waitForEvent("popup");
  await settings.getByText("View tag").click();
  const publicTag = await popup;
  await expect(publicTag.locator("main")).toContainText(
    "Reports from the field",
  );
  await expect(publicTag.locator("header")).not.toContainText("Field trips");
  await publicTag.close();
  await expect(settings.getByLabel("Name")).toHaveValue("Field trips");
  page.once("dialog", (d) => d.accept());
  await settings.getByText("Delete tag").click();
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
  await page.request.put("/manage/api/pages/reports/visibility", { data: { unpublished: false } });
  await page.goto("/manage?section=languages");
  await expect(page.getByText("Add language")).toHaveCount(0);
  const settings = page.getByRole("main");
  const russian = page.getByRole("button", { name: /Русский/ });
  await russian.click();
  await settings.getByLabel("Enabled on the public site").uncheck();
  await settings.getByText("Save changes").click();
  await expect(russian).toContainText("Disabled");
  await russian.click();
  await settings.getByRole("link", { name: "reports", exact: true }).click();
  await expect(page.getByLabel("Page language")).toContainText("(ru)");
  await expect(page.locator("#source")).toHaveValue("");
  await page.getByLabel("Page language").click();
  await page.getByRole("option", { name: /^English/ }).click();
  await expect(page.locator("#source")).toHaveValue("Reports");
  await page.goto("/manage?section=languages");
  await russian.click();
  await settings.getByLabel("Enabled on the public site").check();
  await settings.getByText("Save changes").click();
  await expect(russian).not.toContainText("Disabled");
  await page.reload();
  await expect(russian).toContainText("Русский");
  await page.getByRole("button", { name: "English" }).click();
  await expect(
    settings.getByRole("link", { name: "reports", exact: true }),
  ).toHaveCount(0);
  await expect(settings.getByText("Delete language")).toHaveCount(0);

  await page.goto("/manage?section=tags");
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await settings.getByLabel("Description").fill("All reports");
  await settings.getByLabel("Language").click();
  await page.getByRole("option", { name: /^Русский/ }).click();
  await settings.getByLabel("Name").fill("Отчёты");
  await settings.getByLabel("Description").fill("Все отчёты");
  await settings.getByLabel("Language").click();
  await page.getByRole("option", { name: /^English/ }).click();
  await expect(settings.getByLabel("Description")).toHaveValue("All reports");
  await settings.getByText("Save changes").click();
  await expect(settings.getByLabel("Description")).toHaveValue("All reports");
  await expect(settings.getByText("Save changes")).toBeEnabled();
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

test("management sections share navigation on mobile", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 800 });
  await page.goto("/manage");
  const bar = page.getByRole("navigation", { name: "Management" });
  const sidebar = page.locator(".library");
  for (const section of ["Tags", "Languages", "Pages"]) {
    const link = bar.getByRole("link", { name: section });
    await link.click();
    await expect(link).toHaveAttribute("aria-current", "page");
    await expect(sidebar.getByRole("searchbox")).toBeVisible();
    await expect(sidebar.locator(".new")).toHaveCount(
      section === "Languages" ? 0 : 1,
    );
    await expect(page.getByRole("main")).toBeVisible();
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
    ).toBeLessThanOrEqual(375);
  }
});

test("switch sections in place and preserve history and draft warnings", async ({
  page,
}) => {
  await page.goto("/manage");
  const bar = page.getByRole("navigation", { name: "Management" });
  await bar.evaluate((element) => {
    window.managementBar = element;
  });
  async function active(name) {
    await expect(bar.getByRole("link", { name })).toHaveAttribute(
      "aria-current",
      "page",
    );
    assert(await bar.evaluate((element) => element === window.managementBar));
  }
  await page.locator("#source").fill("Keep this draft");
  page.once("dialog", (dialog) => dialog.dismiss());
  await bar.getByText("Tags").click();
  await expect(page.locator("#source")).toHaveValue("Keep this draft");
  page.once("dialog", (dialog) => dialog.accept());
  await bar.getByText("Tags").click();
  await active("Tags");
  await bar.getByText("Languages").click();
  await active("Languages");
  await page.goBack();
  await active("Tags");
  await page.goForward();
  await active("Languages");
  await bar.getByText("Pages").click();
  await active("Pages");
  await expect(page.locator("#source")).toHaveValue("");
});

test("save while unpublished and restore the latest version", async ({ page }) => {
  const button = (name) => page.getByRole("button", { name, exact: true });
  await page.request.post("/manage/api/pages", {
    data: { slug: "hidden-story", format: "markdown", source: "First" },
  });
  await page.goto("/manage/hidden-story");
  await button("Publish page").click();
  await button("Unpublish page").click();
  await expect(button("Save")).toBeEnabled();
  await page.reload();
  await page.locator("#source").fill("Updated story");
  const pending = new Promise((resolve) =>
    page.route("**/manage/api/pages/hidden-story/versions", resolve),
  );
  await button("Save").click();
  const request = await pending;
  await expect(button("Save")).toBeDisabled();
  await expect(page.locator(".canvas")).toHaveCSS("opacity", "1");
  await expect(page.locator("#source")).toHaveCSS("opacity", "1");
  await request.continue();
  await expect(page.getByRole("status")).toHaveText("Version 2 saved.");
  expect((await page.request.get("/public/hidden-story")).status()).toBe(404);
  await button("Publish page").click();
  await expect(button("Unpublish page")).toBeEnabled();
  await page.goto("/public/hidden-story");
  await expect(page.getByText("Updated story")).toBeVisible();
});

test("language save feedback floats without moving the form", async ({
  page,
}) => {
  await page.goto("/manage?section=languages");
  await expect(page.getByText("Pages to translate (")).toBeVisible();
  const save = page.getByRole("button", { name: "Save changes" });
  const before = await save.boundingBox();
  await save.click();
  await expect(page.getByRole("status")).toContainText("settings saved.");
  const toast = page.locator(".toast");
  await expect(toast).toHaveCSS("position", "fixed");
  await expect(toast).toHaveCSS("right", "16px");
  await expect(toast).toHaveCSS("bottom", "16px");
  expect(await save.boundingBox()).toEqual(before);

  await page.route("**/manage/api/languages/*", (route) =>
    route.fulfill({ status: 422, json: { error: "Cannot save language" } }),
  );
  await save.click();
  await expect(page.getByRole("alert")).toHaveText("Cannot save language");
  await expect(page.getByRole("status")).toHaveCount(0);
  expect(await save.boundingBox()).toEqual(before);
  await page.getByRole("button", { name: "Dismiss notification" }).click();
  await expect(toast).toHaveCount(0);
});

test("cancel and confirm page deletion", async ({ page }) => {
  const created = await page.request.post("/manage/api/pages", {
    data: { slug: "temporary", language: "en", source: "Draft", format: "markdown" },
  });
  expect(created.status()).toBe(201);
  await page.goto("/manage/temporary");
  const remove = page.getByRole("button", { name: "Delete page" });
  page.once("dialog", (dialog) => dialog.dismiss());
  await remove.click();
  await expect(remove).toBeEnabled();
  expect((await page.request.get("/manage/api/pages/temporary")).status()).toBe(200);
  page.once("dialog", (dialog) => dialog.accept());
  await remove.click();
  await expect(page).toHaveURL("/manage");
  await expect(page.locator('a[href="/manage/temporary"]')).toHaveCount(0);
  await expect(remove).toHaveCount(0);
  expect((await page.request.get("/manage/api/pages/temporary")).status()).toBe(404);
});
