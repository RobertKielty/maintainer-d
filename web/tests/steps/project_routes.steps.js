const { Given, When, Then } = require("@cucumber/cucumber");
const { expect } = require("@playwright/test");

const routeProjectName = "Project Atlas";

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

Given("a project exists with reconciliation routes", function () {
  this.projectName = routeProjectName;
});

When("I open the project github route", async function () {
  this.projectId = await resolveProjectId(this, this.projectName);
  await this.page.goto(`${this.baseUrl}/projects/${this.projectId}/github`, {
    waitUntil: "domcontentloaded",
  });
  await expect(this.page.getByRole("heading", { name: this.projectName })).toBeVisible({
    timeout: 15000,
  });
});

When("I open the DOT-PROJECT ROLL CALL route", async function () {
  const link = this.page.locator('[class*="projectMenu"]').getByRole("link", {
    name: "DOT-PROJECT ROLL CALL",
    exact: true,
  });
  await link.click();
  await expect(this.page).toHaveURL(new RegExp(`/projects/${this.projectId}/dot-project$`), {
    timeout: 15000,
  });
});

Then("the project route navigation exposes these routes", async function (table) {
  const projectNav = this.page.locator('[class*="projectMenu"]');
  const routeHeader = this.page.locator('[class*="collapsibleHeader"]');
  const contentColumn = this.page.locator('[class*="contentColumn"]');
  for (const row of table.hashes()) {
    const link = projectNav.getByRole("link", { name: row.label, exact: true });
    await expect(link).toBeVisible({ timeout: 15000 });
    await link.click();
    await expect(this.page).toHaveURL(
      new RegExp(`/projects/${this.projectId}${row["path-suffix"]}$`),
      { timeout: 15000 }
    );
    await expect(routeHeader.getByRole("heading", { name: row.heading, exact: true })).toBeVisible({
      timeout: 15000,
    });
    await expect(contentColumn.getByText(row["body-snippet"], { exact: false })).toBeVisible({
      timeout: 15000,
    });
  }
});

Then("the legacy roll call shows a dot-project migration note", async function () {
  await expect(
    this.page.getByText(
      "This project has a maintainer file in its .project repo. Use DOT-PROJECT ROLL CALL to track the migration from the legacy maintainer file.",
      { exact: false }
    )
  ).toBeVisible({ timeout: 15000 });
});

Then("the project route navigation shows a red X on LEGACY ROLL CALL", async function () {
  const link = this.page
    .locator('[class*="projectMenu"]')
    .getByRole("link", { name: "LEGACY ROLL CALL", exact: true });
  await expect(link.locator("text=✕")).toBeVisible({ timeout: 15000 });
});

Then("the project route navigation shows a green tick on DOT-PROJECT ROLL CALL", async function () {
  const link = this.page
    .locator('[class*="projectMenu"]')
    .getByRole("link", { name: "DOT-PROJECT ROLL CALL", exact: true });
  await expect(link.locator("text=✓")).toBeVisible({ timeout: 15000 });
});

Then("the dot-project roll call shows the persisted discovery summary", async function () {
  const contentColumn = this.page.locator('[class*="contentColumn"]');
  await expect(contentColumn.getByText("Discovery details", { exact: true })).toBeVisible({
    timeout: 15000,
  });
  await expect(contentColumn.getByText("Schema version", { exact: true })).toBeVisible({ timeout: 15000 });
  await expect(contentColumn.getByText("1.0.0", { exact: true })).toBeVisible({ timeout: 15000 });
  await expect(contentColumn.getByText("Maintainer count", { exact: true })).toBeVisible({ timeout: 15000 });
  await expect(
    contentColumn.locator('[class*="dotProjectSummaryCard"]').filter({ hasText: "Maintainer count" }).getByText("7", {
      exact: true,
    })
  ).toBeVisible({ timeout: 15000 });
});

Then("the dot-project roll call lists the tracked .project files", async function () {
  const contentColumn = this.page.locator('[class*="contentColumn"]');
  const trackedFilesTable = contentColumn.locator("table").first();
  await expect(trackedFilesTable.getByRole("columnheader", { name: "Artifact", exact: true })).toBeVisible({
    timeout: 15000,
  });
  await expect(trackedFilesTable.getByRole("columnheader", { name: "Notes", exact: true })).toBeVisible({
    timeout: 15000,
  });
  await expect(trackedFilesTable.getByRole("columnheader", { name: "Status", exact: true })).toHaveCount(0);
  await expect(trackedFilesTable.getByRole("columnheader", { name: "Link", exact: true })).toHaveCount(0);
  for (const label of [".project repo", "project.yaml", "MAINTAINERS.yaml", "SECURITY.md"]) {
    const link = trackedFilesTable.getByRole("link", { name: new RegExp(label.replace(".", "\\.")) });
    await expect(link).toBeVisible({ timeout: 15000 });
    await expect(link).toHaveAttribute("href", /https:\/\/github\.com\/project-atlas\/\.project/);
  }
  await expect(
    trackedFilesTable
      .getByRole("row", { name: /\.project repo/ })
      .getByText("https://github.com/project-atlas/.project", { exact: true })
  ).toBeVisible({ timeout: 15000 });
  await expect(trackedFilesTable.getByRole("cell", { name: /CONTRIBUTING\.md NOT FOUND/ })).toBeVisible({
    timeout: 15000,
  });
  await expect(trackedFilesTable.getByRole("cell", { name: /GOVERNANCE\.md NOT FOUND/ })).toBeVisible({
    timeout: 15000,
  });
});

Then("the dot-project roll call renders the cached maintainer file as formatted YAML", async function () {
  const contentColumn = this.page.locator('[class*="contentColumn"]');
  const viewer = contentColumn.locator('[class*="dotProjectYamlViewer"]');

  await expect(viewer.getByRole("heading", { name: "Formatted maintainer file", exact: true })).toBeVisible({
    timeout: 15000,
  });
  // Projects name their teams freely (cncf/automation#602); the seeded file
  // mixes the legacy name with others, and none should trip the old
  // "project-maintainers team was not found" validation banner.
  for (const teamName of [
    "project-maintainers",
    "maintainers",
    "release-team",
    "emeritus",
    "emeritus-maintainers",
    "community",
  ]) {
    // An unmanaged team's name element also holds its "unmanaged" badge.
    await expect(
      viewer
        .locator('[class*="dotProjectTeamName"]')
        .filter({ hasText: new RegExp(`^${teamName}(unmanaged)?$`, "i") })
        .first()
    ).toBeVisible({ timeout: 15000 });
  }
  await expect(viewer.getByText(/team was not found/)).toHaveCount(0);
  await expect(viewer.locator('[class*="dotProjectMemberChip"]').getByText("antonio-example")).toBeVisible({
    timeout: 15000,
  });
  const memberList = viewer.locator('[class*="dotProjectMemberList"]');
  await expect(memberList.locator('a[href^="/maintainers/"]').getByText("antonio-example")).toBeVisible({
    timeout: 15000,
  });
  // Atlas has adopted .project, so its file's unknown handles cannot be
  // added from here and its roster is its file: no active maintainer can be
  // missing from it, so there is no DB-vs-file diff or PR preview (Project
  // Ember, not yet adopted, covers those).
  await expect(memberList.getByText("unmapped-dotproject", { exact: true }).first()).toBeVisible({
    timeout: 15000,
  });
  await expect(memberList.getByRole("button", { name: "unmapped-dotproject" })).toHaveCount(0);
  await expect(viewer.getByLabel("MAINTAINERS.yaml source").locator('[class*="yamlTokenComment"]')).toContainText(
    "# Project Atlas dot-project maintainers"
  );
  await expect(
    viewer.getByText("All active maintainer-d maintainers are present in the maintainer teams.")
  ).toBeVisible({ timeout: 15000 });
  await expect(viewer.getByRole("heading", { name: "DB-vs-file diff" })).toHaveCount(0);
  await expect(viewer.locator('[aria-label="Pull request preview"]')).toHaveCount(0);
});

When("I open the DOT-PROJECT ROLL CALL route of a project that has not adopted .project", async function () {
  this.projectName = "Project Ember";
  this.projectId = await resolveProjectId(this, this.projectName);
  await this.page.goto(`${this.baseUrl}/projects/${this.projectId}/dot-project`, {
    waitUntil: "domcontentloaded",
  });
  await expect(this.page.getByRole("heading", { name: this.projectName })).toBeVisible({
    timeout: 15000,
  });
});

Then("the dot-project roll call previews a pull request adding the maintainers missing from the file", async function () {
  const viewer = this.page.locator('[class*="contentColumn"]').locator('[class*="dotProjectYamlViewer"]');
  await expect(viewer.getByRole("heading", { name: "Formatted maintainer file", exact: true })).toBeVisible({
    timeout: 15000,
  });
  // Ember's roster is its legacy team (Renee Sample, Alex Example); its file
  // lists only renee-sample and an unknown handle.
  const missingDbMaintainer = viewer.getByRole("link", { name: /Alex Example @alex-example/ });
  await expect(missingDbMaintainer).toBeVisible({ timeout: 15000 });
  await expect(missingDbMaintainer).toHaveAttribute("href", /\/maintainers\/\d+$/);
  await expect(missingDbMaintainer).toHaveAttribute("title", "Alex Example");
  await expect(viewer.getByRole("button", { name: "Hide PR Preview" })).toBeVisible({ timeout: 15000 });
  const preview = viewer.locator('[aria-label="Pull request preview"]');
  await expect(preview.getByRole("button", { name: "Submit Pull Request" })).toBeVisible({ timeout: 15000 });
  await expect(preview.getByText("Existing MAINTAINERS.yaml")).toBeVisible({ timeout: 15000 });
  await expect(preview.getByText("Proposed MAINTAINERS.yaml")).toBeVisible({ timeout: 15000 });
  await expect(preview.locator('[class*="dotProjectLineNumberAdded"]').getByText("8", { exact: true })).toBeVisible({
    timeout: 15000,
  });
  await expect(preview.locator('[class*="dotProjectDiffLineAdded"]').getByText("alex-example")).toBeVisible({
    timeout: 15000,
  });
});

Then("the dot-project roll call marks the unmanaged teams", async function () {
  const contentColumn = this.page.locator('[class*="contentColumn"]');
  const viewer = contentColumn.locator('[class*="dotProjectYamlViewer"]');

  // A team is managed unless it says `managed: false` (cncf/automation#602).
  // Seeded Atlas marks emeritus, emeritus-maintainers and community unmanaged.
  for (const teamName of ["emeritus", "emeritus-maintainers", "community"]) {
    const header = viewer.locator('[class*="dotProjectTeamName"]').filter({ hasText: new RegExp(`^${teamName}`) });
    await expect(header.first().locator('[class*="dotProjectTeamUnmanaged"]')).toBeVisible({ timeout: 15000 });
  }
  for (const teamName of ["project-maintainers", "maintainers", "release-team"]) {
    const header = viewer
      .locator('[class*="dotProjectTeamName"]')
      .filter({ hasText: new RegExp(`^${teamName}$`) });
    await expect(header.first()).toBeVisible({ timeout: 15000 });
    await expect(header.first().locator('[class*="dotProjectTeamUnmanaged"]')).toHaveCount(0);
  }
  await expect(viewer.getByText(/managed members/)).toBeVisible({ timeout: 15000 });
});
