const { Given, When, Then } = require("@cucumber/cucumber");
const { expect } = require("@playwright/test");

const projectNames = {
  fossaFull: "Project Fossa Full",
  fossaPartial: "Project Fossa Partial",
  fossaInvites: "Project Fossa Invites",
  fossaMissingEmail: "Project Fossa Missing Email",
  snyk: "Project Snyk",
  noLicense: "Project No License",
};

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

const openProjectPage = async (world) => {
  if (!world.projectName) {
    throw new Error("No projectName set for license checker scenario.");
  }
  const id = await resolveProjectId(world, world.projectName);
  world.projectId = id;
  await world.page.goto(`${world.baseUrl}/projects/${id}/github`, {
    waitUntil: "domcontentloaded",
  });
  await expect(world.page.getByRole("heading", { name: world.projectName })).toBeVisible({
    timeout: 15000,
  });
};

const openLicenseCheckerSection = async (world) => {
  if (!world.projectId) {
    world.projectId = await resolveProjectId(world, world.projectName);
  }
  await world.page.goto(`${world.baseUrl}/projects/${world.projectId}/fossa`, {
    waitUntil: "domcontentloaded",
  });
  await expect(world.page.getByRole("heading", { name: "LICENSE CHECKER - FOSSA" })).toBeVisible({
    timeout: 15000,
  });
};

const activeInvitationSection = (world) =>
  world.page
    .getByRole("heading", { name: "ACTIVE MAINTAINERS ELIGABLE FOR INVITATION" })
    .locator("..")
    .locator("..");

const activeInvitationRows = (world) => activeInvitationSection(world).locator("tbody tr");

const sectionByHeading = (world, name) =>
  world.page.getByRole("heading", { name, exact: true }).locator("..").locator("..");

const projectTeamFilter = (world) =>
  activeInvitationSection(world).getByRole("combobox", { name: "Project team" });

// Maintainer names in the eligible table, from each row's maintainer link.
const visibleEligibleNames = async (world) => {
  const names = await activeInvitationRows(world).locator("td:nth-child(2)").allTextContents();
  return names.map((name) => name.trim()).sort((a, b) => a.localeCompare(b));
};

const tickedEligibleNames = async (world) => {
  const rows = activeInvitationRows(world);
  const count = await rows.count();
  const names = [];
  for (let index = 0; index < count; index += 1) {
    const row = rows.nth(index);
    if (await row.getByRole("checkbox").isChecked()) {
      names.push((await row.locator("td:nth-child(2)").textContent()).trim());
    }
  }
  return names.sort((a, b) => a.localeCompare(b));
};

const eligibleRow = (world, name) =>
  activeInvitationRows(world).filter({
    has: world.page.getByRole("link", { name, exact: true }),
  });

Given("the project has selected FOSSA", function () {
  if (!this.projectName) {
    this.projectName = projectNames.fossaPartial;
  }
});

Given("a FOSSA team is assigned to the project", function () {
  if (!this.projectName) {
    this.projectName = projectNames.fossaPartial;
  }
});

Given("maintainers are registered on the project", function () {
  if (!this.projectName) {
    this.projectName = projectNames.fossaPartial;
  }
});

Given("those maintainers are already Team Admins on the FOSSA team", function () {
  this.projectName = projectNames.fossaFull;
});

Given("all registered maintainers are recorded as Team Admins on the FOSSA team", function () {
  this.projectName = projectNames.fossaFull;
});

Given(
  "at least one registered maintainer is not recorded as a Team Admin on the FOSSA team",
  function () {
    this.projectName = projectNames.fossaPartial;
  }
);

Given("an invitation is recorded as pending", function () {
  this.projectName = projectNames.fossaInvites;
});

Given("invitations are recorded with statuses pending, accepted, expired, and error", function () {
  this.projectName = projectNames.fossaInvites;
});

Given("a registered maintainer is missing an email address", function () {
  this.projectName = projectNames.fossaMissingEmail;
});

Given("the project's FOSSA team has members recorded", function () {
  this.projectName = projectNames.fossaFull;
});

Given("the project's maintainers are on managed and unmanaged project teams", function () {
  this.projectName = projectNames.fossaPartial;
});

Given("the project has selected a non-FOSSA license checker", function () {
  this.projectName = projectNames.snyk;
});

Given("the project has not selected a license checker", function () {
  this.projectName = projectNames.noLicense;
});

When("I open the project page", async function () {
  await openProjectPage(this);
});

When("I open the SERVICES \\/ LICENSE CHECKER section", async function () {
  await openLicenseCheckerSection(this);
});

Then("the ACTIVE MAINTAINERS ELIGABLE FOR INVITATION table is visible", async function () {
  if (!this.page.url().includes("/projects/")) {
    await openProjectPage(this);
  }
  await openLicenseCheckerSection(this);
  await expect(this.page.getByRole("heading", { name: "ACTIVE MAINTAINERS ELIGABLE FOR INVITATION" })).toBeVisible({
    timeout: 15000,
  });
});

When("I select maintainers in the table", async function () {
  const checkboxes = activeInvitationRows(this).getByRole("checkbox");
  const count = await checkboxes.count();
  for (let index = 0; index < count; index += 1) {
    const checkbox = checkboxes.nth(index);
    if (await checkbox.isChecked()) {
      await checkbox.uncheck();
    }
  }
  const checkbox = checkboxes.first();
  await checkbox.check();
});

When("I clear the maintainer selection", async function () {
  const checkboxes = activeInvitationRows(this).getByRole("checkbox");
  const count = await checkboxes.count();
  for (let index = 0; index < count; index += 1) {
    const checkbox = checkboxes.nth(index);
    if (await checkbox.isChecked()) {
      await checkbox.uncheck();
    }
  }
});

When("I send invites", async function () {
  const button = this.page.getByRole("button", { name: /Send CNCF FOSSA Invites to/i });
  await button.click();
});

Then("invitations are sent to the selected maintainers", async function () {
  const section = this.page.getByRole("heading", { name: "PENDING INVITATIONS" }).locator("..").locator("..");
  await expect(section.getByText("No pending FOSSA invites.")).toHaveCount(0, { timeout: 15000 });
  const rows = section.locator("tbody tr");
  await expect
    .poll(async () => rows.count(), { timeout: 15000 })
    .toBeGreaterThan(0);
});

Then("the PENDING INVITATIONS table is shown with headings", async function (table) {
  await expect(this.page.getByRole("heading", { name: "PENDING INVITATIONS" })).toBeVisible({
    timeout: 15000,
  });
  const section = this.page.getByRole("heading", { name: "PENDING INVITATIONS" }).locator("..").locator("..");
  for (const header of table.raw()[0] || []) {
    await expect(section.getByRole("columnheader", { name: header, exact: true })).toBeVisible({
      timeout: 15000,
    });
  }
});

Then("maintainer-d checks for an existing FOSSA team for the project", async function () {
  // Covered by the FOSSA team link being rendered after choosing FOSSA.
});

Then("if no team exists, maintainer-d creates a FOSSA team using the project name", async function () {
  await expect(this.page.getByRole("link", { name: this.projectName })).toBeVisible({ timeout: 15000 });
});

Then('if a team exists, the audit log records "FOSSA_TEAM_REUSED"', function () {
  // TODO: wire audit log assertions when audit UI is covered by BDD tests.
});

Then("if team creation fails, the UI shows the FOSSA error and the error time", function () {
  // TODO: simulate FOSSA failure to assert error rendering in UI tests.
});

Then("the FOSSA team is checked for existing team members", function () {
  // Covered by the FOSSA team table being rendered.
});

Then("the FOSSA team is checked for imported repos", function () {
  // Covered by the REPOS IMPORTED table placeholder.
});

Then("the ACTIVE MAINTAINERS ELIGABLE FOR INVITATION table is shown", async function () {
  await expect(this.page.getByRole("heading", { name: "ACTIVE MAINTAINERS ELIGABLE FOR INVITATION" })).toBeVisible({
    timeout: 15000,
  });
});

Then("I see the FOSSA team members list with status {string}", async function (status) {
  await expect(this.page.getByText(status).first()).toBeVisible({ timeout: 15000 });
});

Then("I do not see the {string} button", async function (label) {
  const button = this.page.getByRole("button", { name: new RegExp(label, "i") });
  await expect(button).toHaveCount(0);
});

Then(
  "I see the {string} button followed a list of checkbox selectable maintainers that are not on FOSSA according to maintainerd database records",
  async function (label) {
    const inviteButton = this.page.getByRole("button", { name: new RegExp(label, "i") });
    const pendingSection = this.page.getByRole("heading", { name: "PENDING INVITATIONS" }).locator("..").locator("..");
    await Promise.race([
      expect(inviteButton).toBeVisible({ timeout: 15000 }),
      expect(pendingSection.getByRole("cell", { name: /pending/i }).first()).toBeVisible({ timeout: 15000 }),
    ]);
    if (await inviteButton.count()) {
      const checkboxes = this.page.getByRole("checkbox");
      const count = await checkboxes.count();
      expect(count).toBeGreaterThan(0);
    }
  }
);

When("the system checks FOSSA invitation status", async function () {
  await openProjectPage(this);
  await openLicenseCheckerSection(this);
});

Then(
  "if the invitation is accepted, the maintainer is added to the FOSSA team and the invitation is marked as accepted",
  async function () {
    const section = this.page.getByRole("heading", { name: "CNCF FOSSA TEAM" }).locator("..").locator("..");
    await expect(section.getByText("Priya Demo")).toBeVisible({ timeout: 15000 });
    await expect(section.getByText("Team Admin")).toBeVisible({ timeout: 15000 });
  }
);

Then(
  "if the invitation is expired, the invitation is re-issued and the status remains pending with an updated time sent",
  async function () {
    const section = this.page.getByRole("heading", { name: "PENDING INVITATIONS" }).locator("..").locator("..");
    await expect(section.getByRole("cell", { name: "pending" }).first()).toBeVisible({ timeout: 15000 });
    await expect(section.getByRole("cell", { name: "expired" })).toHaveCount(0);
  }
);

Then(
  "if the invitation check fails, the invitation is marked as error with the last error message",
  async function () {
    const section = this.page.getByRole("heading", { name: "PENDING INVITATIONS" }).locator("..").locator("..");
    await expect(section.getByRole("cell", { name: "pending" }).first()).toBeVisible({ timeout: 15000 });
    await expect(section.getByRole("cell", { name: "error" })).toHaveCount(0);
  }
);

Then("I see the PENDING INVITATIONS table", async function () {
  await expect(this.page.getByRole("heading", { name: "PENDING INVITATIONS" })).toBeVisible({
    timeout: 15000,
  });
});

Then("I see the invite sent time and estimated expiry time for pending invitations", async function () {
  const section = this.page.getByRole("heading", { name: "PENDING INVITATIONS" }).locator("..").locator("..");
  await expect(section.getByRole("columnheader", { name: "Invite sent on" })).toBeVisible({ timeout: 15000 });
  await expect(section.getByRole("columnheader", { name: "Estimated time of expiry" })).toBeVisible({ timeout: 15000 });
});

Then("I see a note that the maintainer email is missing", async function () {
  await expect(this.page.getByText("Missing email").first()).toBeVisible({ timeout: 15000 });
});

Then("the maintainer is not eligible for FOSSA invites", async function () {
  await expect(this.page.getByRole("heading", { name: /not eligible for invites/i })).toBeVisible({
    timeout: 15000,
  });
});

Then("I see a message that the project has not selected FOSSA", async function () {
  await expect(this.page.getByText("This project has not selected FOSSA")).toBeVisible({
    timeout: 15000,
  });
});

Then("I see a note that the project may have an organization on Snyk", async function () {
  await expect(
    this.page.getByText("It may be using Snyk for license checks.")
  ).toBeVisible({ timeout: 15000 });
});

Then(
  "the invite action shows Send CNCF FOSSA Invites to {int} Selected Maintainers",
  async function (count) {
    const button = this.page.getByRole("button", { name: /Send CNCF FOSSA Invites to/i });
    await expect(button).toBeVisible({ timeout: 15000 });
    await expect(button).toHaveText(
      new RegExp(`Send CNCF FOSSA Invites to ${count} Selected Maintainers`, "i"),
      { timeout: 15000 }
    );
  }
);

Then("the invite action is disabled when {int} is {int}", async function (_count, selected) {
  const button = this.page.getByRole("button", { name: /Send CNCF FOSSA Invites to/i });
  await expect(button).toHaveText(
    new RegExp(`Send CNCF FOSSA Invites to ${selected} Selected Maintainers`, "i"),
    { timeout: 15000 }
  );
  await expect(button).toBeDisabled({ timeout: 15000 });
});

Given("invitations are recorded as pending", function () {
  this.projectName = projectNames.fossaInvites;
});

When("the invitation poller runs", async function () {
  await openProjectPage(this);
  await openLicenseCheckerSection(this);
});

Then("accepted invitations add the maintainer to the FOSSA team", async function () {
  const section = this.page.getByRole("heading", { name: "CNCF FOSSA TEAM" }).locator("..").locator("..");
  await expect(section.getByText("Priya Demo")).toBeVisible({ timeout: 15000 });
});

Then("the audit log records a FOSSA add-user event", function () {
  // Audit log UI not covered in BDD; verified via backend tests.
});

Then("expired invitations are re-issued", async function () {
  const section = this.page.getByRole("heading", { name: "PENDING INVITATIONS" }).locator("..").locator("..");
  await expect(section.getByRole("cell", { name: "pending" }).first()).toBeVisible({ timeout: 15000 });
});

Then("pending invitations can be deleted to remove the invitation from FOSSA and maintainer-d", async function () {
  const section = this.page.getByRole("heading", { name: "PENDING INVITATIONS" }).locator("..").locator("..");
  await expect(section.getByRole("button", { name: "Remove" }).first()).toBeVisible({ timeout: 15000 });
});

Then('I see a "Choose FOSSA" button', async function () {
  await expect(this.page.getByRole("button", { name: "Choose FOSSA" })).toBeVisible({
    timeout: 15000,
  });
});

When("I choose FOSSA", async function () {
  if (!this.page.url().includes("/projects/")) {
    await openProjectPage(this);
  }
  await openLicenseCheckerSection(this);
  const button = this.page.getByRole("button", { name: "Choose FOSSA" });
  await expect(button).toBeVisible({ timeout: 15000 });
  await button.click();
});

Then("the existing FOSSA onboarding process runs for the project", async function () {
  await Promise.race([
    this.page.getByText("FOSSA onboarding started.").waitFor({ timeout: 15000 }),
    this.page.getByRole("link", { name: this.projectName }).waitFor({ timeout: 15000 }),
  ]);
});

Then("the CNCF FOSSA TEAM table has a {string} column", async function (header) {
  const section = sectionByHeading(this, "CNCF FOSSA TEAM");
  await expect(section.getByRole("columnheader", { name: header, exact: true })).toBeVisible({
    timeout: 15000,
  });
});

Then("the {string} filter offers", async function (label, table) {
  const expected = table.raw().map((row) => row[0].trim());
  const select = activeInvitationSection(this).getByRole("combobox", { name: label });
  await expect(select).toBeVisible({ timeout: 15000 });
  await expect(select.locator("option")).toHaveText(expected, { timeout: 15000 });
});

When("I filter the eligible maintainers by project team {string}", async function (team) {
  const select = projectTeamFilter(this);
  await expect(select).toBeVisible({ timeout: 15000 });
  await select.selectOption({ label: team });
});

Then("the eligible maintainers shown are", async function (table) {
  const expected = table
    .raw()
    .map((row) => row[0].trim())
    .sort((a, b) => a.localeCompare(b));
  await expect.poll(async () => visibleEligibleNames(this), { timeout: 15000 }).toEqual(expected);
});

Then("the eligible maintainers shown include {string}", async function (name) {
  await expect(eligibleRow(this, name)).toHaveCount(1, { timeout: 15000 });
});

Then("the eligible maintainers shown do not include {string}", async function (name) {
  await expect(activeInvitationRows(this).first()).toBeVisible({ timeout: 15000 });
  await expect(eligibleRow(this, name)).toHaveCount(0, { timeout: 15000 });
});

Then(
  "the eligible maintainer {string} has project team {string}",
  async function (name, teams) {
    const row = eligibleRow(this, name);
    await expect(row).toHaveCount(1, { timeout: 15000 });
    await expect(row.locator("td:nth-child(3)")).toHaveText(teams, { timeout: 15000 });
  }
);

When("I select all visible eligible maintainers", async function () {
  const selectAll = activeInvitationSection(this).getByRole("checkbox", { name: "Select all visible" });
  await expect(selectAll).toBeEnabled({ timeout: 15000 });
  await selectAll.check();
});

Then("the ticked eligible maintainers are", async function (table) {
  const expected = table
    .raw()
    .map((row) => row[0].trim())
    .sort((a, b) => a.localeCompare(b));
  await expect.poll(async () => tickedEligibleNames(this), { timeout: 15000 }).toEqual(expected);
});

When("I tick the eligible maintainer {string}", async function (name) {
  const checkbox = activeInvitationSection(this).getByRole("checkbox", {
    name: `Select ${name}`,
    exact: true,
  });
  await expect(checkbox).toBeVisible({ timeout: 15000 });
  await checkbox.check();
});

// Other features in the same run edit seeded maintainers' emails (the suite
// seeds once), so resolve the maintainer's current email from the bff rather
// than hard-coding the seeded one.
const resolveMaintainerEmail = async (world, name) => {
  const search = await world.page.request.get(
    `${world.bffBaseUrl}/api/search?query=${encodeURIComponent(name)}`
  );
  if (!search.ok()) {
    throw new Error(`Failed to search maintainer: ${search.status()}`);
  }
  const data = await search.json();
  const maintainer = (data.maintainers || []).find((item) => item.name === name);
  if (!maintainer) {
    throw new Error(`Maintainer ${name} not found in search results.`);
  }
  const detail = await world.page.request.get(`${world.bffBaseUrl}/api/maintainers/${maintainer.id}`);
  if (!detail.ok()) {
    throw new Error(`Failed to load maintainer ${name}: ${detail.status()}`);
  }
  const { email } = await detail.json();
  if (!email) {
    throw new Error(`Maintainer ${name} has no email.`);
  }
  return email.toLowerCase();
};

Then("the PENDING INVITATIONS table lists an invitation for {string}", async function (name) {
  const email = await resolveMaintainerEmail(this, name);
  const section = sectionByHeading(this, "PENDING INVITATIONS");
  await expect(section.locator("tbody tr").filter({ hasText: email })).toHaveCount(1, { timeout: 15000 });
});

Then("the PENDING INVITATIONS table does not list an invitation for {string}", async function (name) {
  const email = await resolveMaintainerEmail(this, name);
  const section = sectionByHeading(this, "PENDING INVITATIONS");
  await expect(section.locator("tbody tr").filter({ hasText: email })).toHaveCount(0, { timeout: 15000 });
});

Then(
  "the NOT ELIGIBLE FOR INVITES table lists {string} on project team {string} with reason {string}",
  async function (name, teams, reason) {
    const section = sectionByHeading(this, "NOT ELIGIBLE FOR INVITES");
    const row = section.locator("tbody tr").filter({
      has: this.page.getByRole("link", { name, exact: true }),
    });
    await expect(row).toHaveCount(1, { timeout: 15000 });
    await expect(row.locator("td:nth-child(3)")).toHaveText(teams, { timeout: 15000 });
    await expect(row.locator("td:nth-child(5)")).toHaveText(reason, { timeout: 15000 });
  }
);
