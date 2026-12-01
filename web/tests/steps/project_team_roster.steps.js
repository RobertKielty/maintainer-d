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

const openProjectRoute = async (world, name, suffix) => {
  world.projectName = name;
  world.projectId = await resolveProjectId(world, name);
  await world.page.goto(`${world.baseUrl}/projects/${world.projectId}${suffix}`, {
    waitUntil: "domcontentloaded",
  });
  await expect(world.page.getByRole("heading", { name })).toBeVisible({ timeout: 15000 });
};

const presentInDatabaseSection = (world) =>
  world.page.getByRole("heading", { name: "PRESENT IN CNCF DATABASE" }).locator("..").locator("..");

const teamGroup = (world, teamName) => presentInDatabaseSection(world).locator(`[data-team="${teamName}"]`);

const adoptedNote = (world) =>
  world.page
    .locator('[class*="contentColumn"]')
    .getByText(/Maintainers of this project are managed in its/);

const dotProjectMemberList = (world) =>
  world.page.locator('[class*="dotProjectYamlViewer"]').locator('[class*="dotProjectMemberList"]');

When("I open the roster of project {string}", async function (name) {
  await openProjectRoute(this, name, "/github");
  await expect(this.page.getByRole("heading", { name: "PRESENT IN CNCF DATABASE" })).toBeVisible({
    timeout: 15000,
  });
});

When("I open the dot-project roll call of project {string}", async function (name) {
  await openProjectRoute(this, name, "/dot-project");
  await expect(
    this.page.locator('[class*="dotProjectYamlViewer"]').getByRole("heading", { name: "Formatted maintainer file" })
  ).toBeVisible({ timeout: 15000 });
});

const expectMemberOfTeam = async (world, maintainerName, teamName, badge) => {
  const group = teamGroup(world, teamName);
  await expect(group.locator('[class*="teamGroupName"]')).toHaveText(teamName, { timeout: 15000 });
  await expect(group.locator('[class*="teamBadge"]')).toHaveText(badge, { timeout: 15000 });
  await expect(group.getByRole("link", { name: maintainerName, exact: true })).toBeVisible({
    timeout: 15000,
  });
};

Then(
  "the roster lists {string} under the managed team {string}",
  async function (maintainerName, teamName) {
    await expectMemberOfTeam(this, maintainerName, teamName, "MANAGED");
    await expect(teamGroup(this, teamName).locator('[class*="teamGroupMeta"]')).toContainText("active");
  }
);

Then(
  "the roster lists {string} under the unmanaged team {string}",
  async function (maintainerName, teamName) {
    await expectMemberOfTeam(this, maintainerName, teamName, "UNMANAGED");
    await expect(teamGroup(this, teamName).locator('[class*="teamGroupMeta"]')).toContainText("emeritus");
  }
);

Then("the roster shows no maintainer status controls", async function () {
  const section = presentInDatabaseSection(this);
  await expect(section.locator("[data-team]").first()).toBeVisible({ timeout: 15000 });
  for (const label of ["Activate", "Emeritus", "Retire", "Archive"]) {
    await expect(this.page.getByRole("button", { name: label, exact: true })).toHaveCount(0);
  }
  await expect(section.locator("input[type='checkbox']")).toHaveCount(0);
});

Then("the project says its maintainers are managed in its .project repo", async function () {
  await expect(adoptedNote(this).first()).toBeVisible({ timeout: 15000 });
});

Then("the project does not say its maintainers are managed in its .project repo", async function () {
  await expect(adoptedNote(this)).toHaveCount(0);
});

Then("the .project handle {string} cannot be added as a maintainer", async function (handle) {
  const memberList = dotProjectMemberList(this);
  await expect(memberList.getByText(handle, { exact: true }).first()).toBeVisible({ timeout: 15000 });
  await expect(memberList.getByRole("button", { name: handle, exact: true })).toHaveCount(0);
});

Then("the .project handle {string} can be added as a maintainer", async function (handle) {
  const button = dotProjectMemberList(this).getByRole("button", { name: handle, exact: true }).first();
  await expect(button).toBeVisible({ timeout: 15000 });
  await button.click();
  const modal = this.page.getByRole("dialog");
  await expect(modal.getByRole("heading", { name: "Add Maintainer to CNCF INTERNAL DB" })).toBeVisible({
    timeout: 15000,
  });
  await expect(modal.getByLabel("GitHub Handle")).toHaveValue(handle, { timeout: 15000 });
  await modal.getByRole("button", { name: "Close" }).click();
});
