const { Given, When, Then } = require("@cucumber/cucumber");
const { expect } = require("@playwright/test");

const signInAsStaff = async (world) => {
  const login = process.env.TEST_STAFF_LOGIN || "staff-tester";
  await world.page.goto(
    `${world.bffBaseUrl}/auth/test-login?login=${encodeURIComponent(login)}`,
    { waitUntil: "domcontentloaded" }
  );
  await world.page.goto(world.baseUrl, { waitUntil: "domcontentloaded" });
  world.currentRole = "staff";
};

const kubeElastiRow = (world) => world.page.getByTestId("issue-row-123");

Given("I am signed in as a staff member", async function () {
  await signInAsStaff(this);
});

When("I open the Create Project page", async function () {
  await this.page.goto(`${this.baseUrl}/create/project`, { waitUntil: "domcontentloaded" });
  await expect(
    this.page.getByText("A project can be added once its .project repo has a maintainers.yaml.")
  ).toBeVisible({ timeout: 15000 });
  await expect(this.page.getByRole("heading", { name: "Create New Project" })).toHaveCount(0);
  await expect(kubeElastiRow(this)).toBeVisible({ timeout: 15000 });
});

Then("I see the onboarding issues table with these headings", async function (dataTable) {
  for (const [heading] of dataTable.raw()) {
    await expect(
      this.page.getByRole("columnheader", { name: heading, exact: true })
    ).toBeVisible();
  }
});

Then("the issue rows show only the project name without the onboarding prefix", async function () {
  const cell = kubeElastiRow(this).locator("td").nth(1);
  await expect(cell).toHaveText("KubeElasti");
});

Then(
  "the KubeElasti onboarding issue shows its .project repo and maintainers.yaml links with check marks",
  async function () {
    const row = kubeElastiRow(this);
    const repo = row.locator("a[href='https://github.com/example-org/.project']");
    await expect(repo).toHaveText("example-org/.project");
    const file = row.locator("a[href='https://github.com/example-org/.project/blob/main/maintainers.yaml']");
    await expect(file).toHaveText("maintainers.yaml");
    await expect(row.getByRole("img", { name: "Found" })).toHaveCount(2);
    await expect(row.getByRole("img", { name: "Not found" })).toHaveCount(0);
  }
);

When("I filter the onboarding issues by {string}", async function (text) {
  await this.page.getByLabel("Filter onboarding issues").fill(text);
});

Then("no onboarding issues match the filter", async function () {
  await expect(
    this.page.getByText("No onboarding issues match the filter.")
  ).toBeVisible();
});

Then("the maturity for the KubeElasti onboarding issue defaults to Sandbox", async function () {
  await expect(kubeElastiRow(this).getByRole("combobox")).toHaveValue("Sandbox");
});

When("I choose Incubating as the maturity for the KubeElasti onboarding issue", async function () {
  await kubeElastiRow(this).getByRole("combobox").selectOption("Incubating");
});

// The create request is answered here, so the run does not leave a new project
// in the shared test database for later features to trip over.
When("I click Add Project for the KubeElasti onboarding issue", async function () {
  this.createRequest = null;
  await this.page.route("**/api/projects", async (route) => {
    const request = route.request();
    if (request.method() !== "POST") {
      await route.continue();
      return;
    }
    this.createRequest = request.postDataJSON();
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ id: 999999, name: "KubeElasti", maturity: this.createRequest.maturity }),
    });
  });
  const button = kubeElastiRow(this).getByRole("button", { name: "Add Project" });
  await expect(button).toBeEnabled();
  await button.click();
  await expect.poll(() => this.createRequest, { timeout: 15000 }).not.toBeNull();
});

Then(
  "the request adds KubeElasti from its issue and maintainers.yaml as an Incubating project",
  async function () {
    expect(this.createRequest).toMatchObject({
      onboardingIssue: "https://github.com/cncf/sandbox/issues/123",
      projectName: "KubeElasti",
      githubOrg: "example-org",
      dotProjectMaintainerRef: "https://github.com/example-org/.project/blob/main/maintainers.yaml",
      maturity: "Incubating",
    });
    expect(this.createRequest.legacyMaintainerRef).toBeUndefined();
  }
);

Then("the footnote shows the GitHub search used to find the onboarding issues", async function () {
  const link = this.page.getByRole("link", {
    name: 'repo:cncf/sandbox is:issue state:open label:"project onboarding"',
  });
  await expect(link).toBeVisible();
  await expect(link).toHaveAttribute("href", /^https:\/\/github\.com\/search\?type=issues&q=/);
});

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

When("I open the Project Atlas page", async function () {
  this.projectId = await resolveProjectId(this, "Project Atlas");
  await this.page.goto(`${this.baseUrl}/projects/${this.projectId}`, {
    waitUntil: "domcontentloaded",
  });
  await expect(this.page.getByRole("heading", { name: "Project Atlas" })).toBeVisible({
    timeout: 15000,
  });
});

Then(
  "the project header shows the Project Atlas onboarding issue as open with a link to its last comment",
  async function () {
    const bar = this.page.getByTestId("onboarding-issue");
    await expect(
      bar.getByRole("link", { name: "#101 [PROJECT ONBOARDING] Project Atlas" })
    ).toHaveAttribute("href", "https://github.com/cncf/sandbox/issues/101");
    await expect(bar.getByRole("img", { name: "Open" })).toBeVisible();
    await expect(bar.getByText("Open", { exact: true })).toBeVisible();
    await expect(bar.getByRole("link", { name: /^Last comment/ })).toHaveAttribute(
      "href",
      /#issuecomment-3$/
    );
  }
);

Then("the onboarding issue is still shown in the FOSSA section", async function () {
  await this.page.goto(`${this.baseUrl}/projects/${this.projectId}/fossa`, {
    waitUntil: "domcontentloaded",
  });
  await expect(this.page.getByTestId("onboarding-issue")).toBeVisible({ timeout: 15000 });
});

Then("the project page has no horizontal scroll", async function () {
  const overflow = await this.page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth
  );
  expect(overflow).toBeLessThanOrEqual(0);
});

Then(
  "Add Project is disabled for the Tidewatch onboarding issue because its .project repo has no maintainers.yaml",
  async function () {
    const row = this.page.getByTestId("issue-row-125");
    await expect(row.getByRole("button", { name: "Add Project" })).toBeDisabled();
    await expect(row.getByText("No maintainers.yaml yet")).toBeVisible();
  }
);

Then(
  "Add Project is disabled for the Quillstream onboarding issue, which links to its listed org with a cross",
  async function () {
    const row = this.page.getByTestId("issue-row-126");
    await expect(row.getByRole("button", { name: "Add Project" })).toBeDisabled();
    await expect(row.getByRole("link", { name: "quillstream-io" })).toHaveAttribute(
      "href",
      "https://github.com/quillstream-io"
    );
    await expect(row.getByRole("img", { name: "Not found" })).toHaveCount(2);
    await expect(row.getByText("No .project repo yet")).toBeVisible();
  }
);

Then(
  "Add Project is disabled for the Marlinspike onboarding issue because it is not in the CNCF project list yet",
  async function () {
    const row = this.page.getByTestId("issue-row-127");
    await expect(row.getByRole("button", { name: "Add Project" })).toBeDisabled();
    await expect(row.getByText("Not in the CNCF project list yet")).toBeVisible();
    await expect(row.getByRole("link", { name: /github\.com|example/ })).toHaveCount(0);
  }
);

Then(
  "the Driftwood onboarding issue says it could not check GitHub and Add Project is disabled",
  async function () {
    const row = this.page.getByTestId("issue-row-128");
    await expect(row.getByText("Could not check GitHub")).toBeVisible();
    await expect(row.getByRole("button", { name: "Add Project" })).toBeDisabled();
  }
);

Then("the KubeElasti onboarding issue is still ready to add", async function () {
  await expect(kubeElastiRow(this).getByRole("button", { name: "Add Project" })).toBeEnabled();
});

Then("the KubeElasti onboarding issue is labelled as coming from the CNCF project list", async function () {
  await expect(kubeElastiRow(this).getByText("CNCF project list", { exact: true })).toBeVisible();
});

Then("the table has no field or button for entering an org", async function () {
  await expect(this.page.locator("tbody input, tbody textarea")).toHaveCount(0);
  await expect(this.page.getByRole("dialog")).toHaveCount(0);
  await expect(this.page.getByRole("button", { name: /org/i })).toHaveCount(0);
});

Then("the Create Project page has no horizontal scroll", async function () {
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
