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

const menu = (world) => world.page.locator('[class*="projectMenu"]');

When("I open the page of project {string}", async function (name) {
  this.projectId = await resolveProjectId(this, name);
  await this.page.goto(`${this.baseUrl}/projects/${this.projectId}`, {
    waitUntil: "domcontentloaded",
  });
  await expect(this.page.getByRole("heading", { name })).toBeVisible({ timeout: 15000 });
});

When("I open the legacy address of project {string}", async function (name) {
  this.projectId = await resolveProjectId(this, name);
  await this.page.goto(`${this.baseUrl}/projects/${this.projectId}/github`, {
    waitUntil: "domcontentloaded",
  });
  await expect(this.page.getByRole("heading", { name })).toBeVisible({ timeout: 15000 });
});

Then("the project route navigation lists LEGACY ROLL CALL", async function () {
  await expect(menu(this).getByRole("link", { name: "LEGACY ROLL CALL", exact: true })).toBeVisible({
    timeout: 15000,
  });
});

Then("the project route navigation does not list LEGACY ROLL CALL", async function () {
  await expect(menu(this).getByRole("link", { name: "DOT-PROJECT ROLL CALL", exact: true })).toBeVisible();
  await expect(menu(this).getByRole("link", { name: "LEGACY ROLL CALL", exact: true })).toHaveCount(0);
});

Then("I am taken to the DOT-PROJECT ROLL CALL section", async function () {
  await expect(this.page).toHaveURL(new RegExp(`/projects/${this.projectId}/dot-project$`), {
    timeout: 15000,
  });
});
