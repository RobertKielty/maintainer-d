const { When, Then } = require("@cucumber/cucumber");
const { expect } = require("@playwright/test");

const resolveProjectId = async (world, name) => {
  const response = await world.page.request.get(
    `${world.bffBaseUrl}/api/search?query=${encodeURIComponent(name)}`
  );
  if (!response.ok()) {
    throw new Error(`Failed to search project: ${response.status()}`);
  }
  const data = await response.json();
  const project = (data.projects || []).find((item) => item.name === name);
  if (!project) {
    throw new Error(`Project ${name} not found in search results.`);
  }
  return project.id;
};

const panel = (world) => world.page.getByTestId("fossa-scanning-report");

When("I open the FOSSA section of project {string}", async function (name) {
  this.projectId = await resolveProjectId(this, name);
  await this.page.goto(`${this.baseUrl}/projects/${this.projectId}/fossa`, {
    waitUntil: "domcontentloaded",
  });
  await expect(panel(this)).toBeVisible({ timeout: 15000 });
  // Wait for the report to settle: either its loading message goes or a result shows.
  await expect(this.page.getByTestId("scanning-loading")).toHaveCount(0, { timeout: 15000 });
});

When("I open the FOSSA section of project {string} while the report is slow", async function (name) {
  this.projectId = await resolveProjectId(this, name);
  this.releaseReport = null;
  const gate = new Promise((resolve) => {
    this.releaseReport = resolve;
  });
  await this.page.route("**/scanning/fossa", async (route) => {
    await gate;
    await route.continue();
  });
  await this.page.goto(`${this.baseUrl}/projects/${this.projectId}/fossa`, {
    waitUntil: "domcontentloaded",
  });
  await expect(panel(this)).toBeVisible({ timeout: 15000 });
});

Then("the repositories imported figure reads {string} and {int}%", async function (figure, pct) {
  const progress = this.page.getByTestId("repos-progress");
  await expect(progress).toContainText(figure);
  await expect(progress).toContainText(`(${pct}%)`);
});

Then("the maintainers onboarded figure reads {string} and {int}%", async function (figure, pct) {
  const progress = this.page.getByTestId("maintainers-progress");
  await expect(progress).toContainText(figure);
  await expect(progress).toContainText(`(${pct}%)`);
});

Then(
  "the imported repositories include {string} and {string} as links",
  async function (first, second) {
    const list = this.page.getByTestId("imported-repos");
    for (const title of [first, second]) {
      await expect(list.getByRole("link", { name: title, exact: true })).toHaveAttribute(
        "href",
        `https://github.com/${title}`
      );
    }
  }
);

Then("the imported repositories include {string} as a link", async function (title) {
  const list = this.page.getByTestId("imported-repos");
  await expect(list.getByRole("link", { name: title, exact: true })).toHaveAttribute(
    "href",
    `https://github.com/${title}`
  );
});

Then("the imported repository {string} is shown as plain text, not a link", async function (title) {
  const list = this.page.getByTestId("imported-repos");
  await expect(list.getByText(title, { exact: true })).toBeVisible();
  await expect(list.getByRole("link", { name: title, exact: true })).toHaveCount(0);
});

Then("the repositories not imported are {string}", async function (names) {
  const list = this.page.getByTestId("not-imported-repos");
  const expected = names.split(",").map((n) => n.trim());
  await expect(list.getByRole("listitem")).toHaveCount(expected.length);
  for (const name of expected) {
    await expect(list.getByRole("link", { name, exact: true })).toBeVisible();
  }
  await expect(list).toContainText("need not be imported");
});

Then("the .project and archived repositories are in neither the figure nor the lists", async function () {
  const text = await panel(this).innerText();
  expect(text).not.toMatch(/\.project/);
  expect(text).not.toMatch(/\blegacy\b/);
});

Then(
  "the section says the comparison with GitHub is unavailable because the project has no GitHub org",
  async function () {
    const note = this.page.getByTestId("comparison-unavailable");
    await expect(note).toContainText("Comparison with GitHub unavailable");
    await expect(note).toContainText("The project has no GitHub org recorded.");
    await expect(this.page.getByTestId("not-imported-repos")).toHaveCount(0);
  }
);

Then("the section says no repositories have been imported yet", async function () {
  await expect(this.page.getByTestId("imported-repos")).toContainText(
    "No repositories have been imported yet."
  );
});

Then(
  "the section says the repository report is unavailable because FOSSA could not be asked",
  async function () {
    const notice = this.page.getByTestId("scanning-unavailable");
    await expect(notice).toContainText("The repository report is unavailable.");
    await expect(notice).toContainText("FOSSA could not be asked right now.");
    // Raw upstream error text is never shown.
    await expect(panel(this)).not.toContainText("HTTP 503");
  }
);

Then(
  "the section shows no repository figure, no imported list and no not-imported list",
  async function () {
    await expect(this.page.getByTestId("repos-progress")).toHaveCount(0);
    await expect(this.page.getByTestId("imported-repos")).toHaveCount(0);
    await expect(this.page.getByTestId("not-imported-repos")).toHaveCount(0);
    await expect(panel(this)).not.toContainText(/\b0 imported\b/);
  }
);

Then("the section shows a loading message for the report", async function () {
  await expect(this.page.getByTestId("scanning-loading")).toBeVisible();
});

Then("the FOSSA team table is already shown", async function () {
  await expect(this.page.getByRole("heading", { name: "CNCF FOSSA TEAM" })).toBeVisible();
  await expect(this.page.getByTestId("imported-repos")).toHaveCount(0);
});

Then("the report appears when it arrives", async function () {
  this.releaseReport();
  await expect(this.page.getByTestId("scanning-loading")).toHaveCount(0, { timeout: 15000 });
  await expect(this.page.getByTestId("repos-progress")).toBeVisible();
});

const visibleInTheme = async (world, theme) => {
  await world.page.evaluate((t) => document.documentElement.setAttribute("data-theme", t), theme);
  const figure = world.page.getByTestId("repos-progress");
  await expect(figure).toBeVisible();
  const colors = await figure.evaluate((el) => {
    const style = getComputedStyle(el);
    return { color: style.color, background: getComputedStyle(el.parentElement).backgroundColor };
  });
  expect(colors.color).not.toBe(colors.background);
  await expect(world.page.getByTestId("imported-repos")).toBeVisible();
};

Then("the scanner onboarding progress panel is visible in the light theme", async function () {
  await visibleInTheme(this, "light");
});

Then("the scanner onboarding progress panel is visible in the dark theme", async function () {
  await visibleInTheme(this, "dark");
});

Then("the FOSSA section has no horizontal scroll", async function () {
  const overflow = await this.page.evaluate(() => ({
    page: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    panel: (() => {
      const el = document.querySelector('[data-testid="fossa-scanning-report"]');
      return el ? el.scrollWidth - el.clientWidth : 0;
    })(),
  }));
  expect(overflow.page).toBeLessThanOrEqual(0);
  expect(overflow.panel).toBeLessThanOrEqual(0);
});
