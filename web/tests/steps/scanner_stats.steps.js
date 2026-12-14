const { When, Then } = require("@cucumber/cucumber");
const { expect } = require("@playwright/test");

const statsUrl = (world) => `${world.baseUrl}/onboarding-progress/scanner`;
const table = (world) => world.page.getByTestId("stats-table");
const rowFor = (world, name) =>
  table(world)
    .locator("tbody tr")
    .filter({ has: world.page.getByRole("link", { name, exact: true }) });
const projectNames = (world) => table(world).locator("tbody tr td:first-child a").allInnerTexts();

const waitUntilSettled = async (world) => {
  await expect(table(world)).toBeVisible({ timeout: 20000 });
  await expect(world.page.getByTestId("row-spinner")).toHaveCount(0, { timeout: 20000 });
};

// Answers the first stats request with the real data changed by edit(), then lets
// later requests through, so a state the instant test stubs cannot produce can be shown.
const interceptFirstStats = async (world, edit) => {
  let first = true;
  await world.page.route("**/api/scanning/onboarding-stats", async (route) => {
    if (route.request().method() !== "GET" || !first) {
      await route.continue();
      return;
    }
    first = false;
    const response = await route.fetch();
    const json = await response.json();
    edit(json);
    await route.fulfill({ response, json });
  });
};

const openStats = async (world) => {
  await world.page.goto(statsUrl(world), { waitUntil: "domcontentloaded" });
  await expect(
    world.page.getByRole("heading", { name: "SCANNER SERVICES ONBOARDING STATS" })
  ).toBeVisible({ timeout: 15000 });
};

When("I open the scanner services onboarding stats page", async function () {
  await openStats(this);
  await waitUntilSettled(this);
});

When(
  "I open the scanner services onboarding stats page while a read is in progress for {string}",
  async function (name) {
    await interceptFirstStats(this, (json) => {
      json.refreshing = true;
      for (const row of json.rows) {
        if (row.project === name) row.refreshing = true;
      }
    });
    await openStats(this);
    await expect(table(this)).toBeVisible({ timeout: 20000 });
  }
);

When(
  "I open the scanner services onboarding stats page with {string} never read",
  async function (name) {
    await interceptFirstStats(this, (json) => {
      for (const row of json.rows) {
        if (row.project !== name) continue;
        Object.assign(row, {
          scanned: null,
          notAdded: null,
          percentScanned: null,
          nothingToAdd: false,
          readAt: null,
          ageSeconds: null,
          stale: false,
          refreshing: false,
          readFailed: true,
          readFailure: "FOSSA could not be asked right now.",
        });
      }
    });
    await openStats(this);
    await expect(table(this)).toBeVisible({ timeout: 20000 });
  }
);

When("I open the scanner services onboarding stats page with the issue list unavailable", async function () {
  await interceptFirstStats(this, (json) => {
    json.rows = [];
    json.issuesAvailable = false;
    json.issuesReason = "The list of open onboarding issues could not be read from GitHub.";
  });
  await openStats(this);
});

When("I open the scanner services onboarding stats page as a non-staff user", async function () {
  await openStats(this);
});

Then("the stats table has these headings", async function (dataTable) {
  for (const [heading] of dataTable.raw()) {
    await expect(this.page.getByRole("columnheader", { name: heading, exact: true })).toBeVisible();
  }
});

Then(
  "the stats table lists the projects {string}, {string}, {string} and {string}",
  async function (a, b, c, d) {
    for (const name of [a, b, c, d]) {
      await expect(rowFor(this, name)).toHaveCount(1);
    }
  }
);

Then("{string} is not in the stats table", async function (name) {
  await expect(rowFor(this, name)).toHaveCount(0);
});

Then("the project {string} links to {string}", async function (name, href) {
  // The seeded team has the project's name too, so look in the project column.
  await expect(
    table(this).locator("tbody td:first-child").getByRole("link", { name, exact: true })
  ).toHaveAttribute("href", href);
  this.currentProject = name;
});

Then("its service is {string} and its team links to FOSSA", async function (service) {
  const row = rowFor(this, this.currentProject);
  await expect(row.locator("td").nth(1)).toHaveText(service);
  await expect(row.locator("td").nth(2).getByRole("link")).toHaveAttribute(
    "href",
    /^https:\/\/app\.fossa\.com\/account\/settings\/organization\/teams\/\d+$/
  );
});

// Other features send and reconcile invitations for the seeded projects, so the
// counts vary from run to run; what always holds is the form and the arithmetic.
const parseUsers = (text) => {
  const match = text.trim().match(/^(\d+)\/(\d+)(?: \((\d+)%\))?$/);
  expect(match, `registered users "${text}" should read x/y or x/y (d%)`).not.toBeNull();
  return { accepted: Number(match[1]), sent: Number(match[2]), pct: match[3] === undefined ? null : Number(match[3]) };
};

Then(
  "the registered users for {string} read as accepted of sent, with a percentage only when some were sent",
  async function (name) {
    const cell = rowFor(this, name).getByTestId("invited");
    await expect(cell).toHaveText(/^\d+\/\d+( \(\d+%\))?$/);
    const { accepted, sent, pct } = parseUsers(await cell.innerText());
    expect(accepted).toBeLessThanOrEqual(sent);
    if (sent === 0) {
      expect(pct).toBeNull();
      return;
    }
    let expected = Math.floor((accepted * 100 * 2 + sent) / (sent * 2));
    if (accepted > 0 && expected === 0) expected = 1;
    if (accepted < sent && expected >= 100) expected = 99;
    expect(pct).toBe(expected);
  }
);

Then(
  "the registered users for {string} count at least {int} sent, including invitations that did not succeed",
  async function (name, minimum) {
    const { sent } = parseUsers(await rowFor(this, name).getByTestId("invited").innerText());
    expect(sent).toBeGreaterThanOrEqual(minimum);
  }
);

Then(
  "the registered users for {string} show {int} members on the team",
  async function (name, members) {
    await expect(rowFor(this, name).getByTestId("team-members")).toHaveText(`${members} members`);
  }
);

Then(
  "the registered users for {string} show {int} members on the team, kept from the last good read",
  async function (name, members) {
    const row = rowFor(this, name);
    await expect(row.getByTestId("read-failed")).toBeVisible();
    await expect(row.getByTestId("team-members")).toHaveText(`${members} members`);
  }
);

Then(
  "for {string} the scanned repos note {int} imported project not counted",
  async function (name, count) {
    const note = rowFor(this, name).getByTestId("uncounted");
    await expect(note.locator("summary")).toHaveText(`+${count} not counted`);
    this.uncountedNote = note;
  }
);

Then("the note lists {string} as not on GitHub", async function (title) {
  const note = this.uncountedNote;
  await note.locator("summary").click();
  const item = note.locator("li").filter({ hasText: title });
  await expect(item).toBeVisible();
  await expect(item).toContainText("(not on GitHub)");
});

Then(
  "for {string} the scanned repos are {int}, the repos not added are {int} and the percentage is {int}%",
  async function (name, scanned, notAdded, pct) {
    const row = rowFor(this, name);
    await expect(row.getByTestId("scanned-cell")).toContainText(String(scanned));
    await expect(row.getByTestId("not-added-cell")).toHaveText(String(notAdded));
    await expect(row.getByTestId("percent-cell")).toHaveText(`${pct}%`);
    this.currentProject = name;
  }
);

Then("for {string} the repos not added and the percentage are unavailable", async function (name) {
  const row = rowFor(this, name);
  await expect(row.getByTestId("not-added-cell")).toHaveText("unavailable");
  await expect(row.getByTestId("percent-cell")).toHaveText("unavailable");
});

Then("the rows are in this order", async function (dataTable) {
  const expected = dataTable.raw().map(([name]) => name);
  await expect.poll(() => projectNames(this)).toEqual(expected);
});

When("I sort by {string}", async function (heading) {
  await this.page.getByRole("columnheader", { name: heading, exact: true }).getByRole("button").click();
});

When("I sort by {string} again", async function (heading) {
  await this.page.getByRole("columnheader", { name: heading, exact: true }).getByRole("button").click();
});

When("I filter the stats by project name {string}", async function (text) {
  await this.page.getByLabel("Filter by project name").fill(text);
});

Then("the stats table lists only {string}", async function (name) {
  await expect.poll(() => projectNames(this)).toEqual([name]);
});

Then("the stats table says no projects match", async function () {
  await expect(this.page.getByText("No projects match the filter.")).toBeVisible();
});

When("I clear the project filter and choose the service {string}", async function (service) {
  await this.page.getByLabel("Filter by project name").fill("");
  await this.page.getByLabel("Filter by service").selectOption(service);
});

Then("the stats table lists {int} projects", async function (count) {
  await expect(table(this).locator("tbody tr td:first-child a")).toHaveCount(count);
});

Then("that row says the latest read failed and shows a reading from 3 hours ago", async function () {
  const row = rowFor(this, "Project Fossa Invites");
  const note = row.getByTestId("read-failed");
  await expect(note).toBeVisible();
  await expect(note).toContainText("latest read failed");
  await expect(note).toContainText("3 h ago");
});

Then("the page says when the data was last read", async function () {
  await expect(this.page.getByTestId("last-read")).toContainText("Data last read");
});

Then("that row shows a spinner", async function () {
  await expect(
    rowFor(this, "Project Fossa Partial").getByTestId("row-spinner")
  ).toBeVisible({ timeout: 5000 });
});

Then("when the read finishes the spinner goes and the figures stay", async function () {
  await expect(this.page.getByTestId("row-spinner")).toHaveCount(0, { timeout: 20000 });
  await expect(rowFor(this, "Project Fossa Partial").getByTestId("scanned-cell")).toContainText("2");
});

Then(
  "for {string} the scanned repos, repos not added and percentage are unavailable, not zero",
  async function (name) {
    const row = rowFor(this, name);
    await expect(row.getByTestId("scanned-cell")).toContainText("unavailable");
    await expect(row.getByTestId("not-added-cell")).toHaveText("unavailable");
    await expect(row.getByTestId("percent-cell")).toHaveText("unavailable");
    await expect(row.getByTestId("scanned-cell")).not.toHaveText(/^0$/);
  }
);

Then("its registered users and team are still shown", async function () {
  const row = rowFor(this, "Project Fossa Partial");
  await expect(row.getByTestId("invited")).toHaveText(/^\d+\/\d+/);
  await expect(row.locator("td").nth(2).getByRole("link")).toBeVisible();
});

When("I choose Refresh", async function () {
  this.refreshRequest = this.page.waitForRequest(
    (request) =>
      request.url().includes("/api/scanning/onboarding-stats/refresh") && request.method() === "POST",
    { timeout: 15000 }
  );
  await this.page.getByRole("button", { name: "Refresh" }).click();
});

Then("a fresh read of the projects is requested", async function () {
  await this.refreshRequest;
});

Then("the page says the list of open issues is unavailable and shows no rows", async function () {
  await expect(this.page.getByTestId("issues-unavailable")).toContainText(
    "The list of open onboarding issues is unavailable."
  );
  await expect(this.page.getByTestId("stats-table")).toHaveCount(0);
});

When("I open the home page", async function () {
  const me = this.page.waitForResponse((r) => r.url().includes("/api/me"), { timeout: 15000 });
  await this.page.goto(this.baseUrl, { waitUntil: "domcontentloaded" });
  await me;
});

When("I choose the ONBOARDING PROGRESS link", async function () {
  await this.page.getByRole("link", { name: "ONBOARDING PROGRESS", exact: true }).click();
});

Then("the scanner services onboarding stats page is open", async function () {
  await expect(this.page).toHaveURL(/\/onboarding-progress\/scanner$/, { timeout: 15000 });
  await expect(
    this.page.getByRole("heading", { name: "SCANNER SERVICES ONBOARDING STATS" })
  ).toBeVisible();
});

Then("there is no ONBOARDING PROGRESS link", async function () {
  await expect(this.page.getByRole("link", { name: "ONBOARDING PROGRESS", exact: true })).toHaveCount(0);
});

Then("the page says it is for staff only", async function () {
  await expect(this.page.getByTestId("stats-forbidden")).toContainText("staff only");
  await expect(this.page.getByTestId("stats-table")).toHaveCount(0);
});

Then("the stats page has no horizontal scroll", async function () {
  const overflow = await this.page.evaluate(() => {
    const wrap = document.querySelector("table")?.parentElement;
    return {
      page: document.documentElement.scrollWidth - document.documentElement.clientWidth,
      table: wrap ? wrap.scrollWidth - wrap.clientWidth : 0,
    };
  });
  expect(overflow.page).toBeLessThanOrEqual(0);
  expect(overflow.table).toBeLessThanOrEqual(0);
});

const tableVisibleInTheme = async (world, theme) => {
  await world.page.evaluate((t) => document.documentElement.setAttribute("data-theme", t), theme);
  await expect(table(world)).toBeVisible();
  const colors = await table(world).evaluate((el) => {
    const header = el.querySelector("th button");
    return {
      text: getComputedStyle(header).color,
      background: getComputedStyle(el.closest("section") || el.parentElement).backgroundColor,
    };
  });
  expect(colors.text).not.toBe(colors.background);
};

Then("the stats table is visible in the light theme", async function () {
  await tableVisibleInTheme(this, "light");
});

Then("the stats table is visible in the dark theme", async function () {
  await tableVisibleInTheme(this, "dark");
});

Then("the page says it tracks onboarding and not scan results", async function () {
  const note = this.page.getByTestId("what-this-tracks");
  await expect(note).toContainText("tracks onboarding only");
  await expect(note).toContainText("does not show scan results");
});

Then("the repository columns explain that they count repositories imported into the service", async function () {
  for (const heading of ["REPOS IMPORTED", "% IMPORTED"]) {
    const button = this.page.getByRole("columnheader", { name: heading, exact: true }).getByRole("button");
    await expect(button).toHaveAttribute("title", /not scan results/);
    await expect(button).toHaveAttribute("title", /imported into the service/);
  }
});
