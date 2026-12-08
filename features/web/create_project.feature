Feature: Add new projects from onboarding issues
  As a CNCF staff member
  I want to see the open onboarding issues with their .project repo and maintainers file
  So that I can add a project to maintainer-d as soon as its .project repo is ready

  Background:
    Given I am signed in as a staff member

  Scenario: Onboarding issues are listed with their .project details
    When I open the Create Project page
    Then I see the onboarding issues table with these headings
      | Issue #          |
      | [PROJECT ONBOARDING] issue for |
      | .project         |
      | maintainers.yaml |
      | Maturity         |
    And the issue rows show only the project name without the onboarding prefix
    And the KubeElasti onboarding issue shows its .project repo and maintainers.yaml links with check marks

  Scenario: The page shows the GitHub search behind the list
    When I open the Create Project page
    Then the footnote shows the GitHub search used to find the onboarding issues

  Scenario: Filter the onboarding issues
    When I open the Create Project page
    And I filter the onboarding issues by "no-such-project"
    Then no onboarding issues match the filter

  Scenario: Projects that are not ready cannot be added yet
    When I open the Create Project page
    Then Add Project is disabled for the Tidewatch onboarding issue because its .project repo has no maintainers.yaml
    And Add Project is disabled for the Quillstream onboarding issue, which links to its listed org with a cross

  Scenario: A project that is not in the CNCF project list waits
    When I open the Create Project page
    Then Add Project is disabled for the Marlinspike onboarding issue because it is not in the CNCF project list yet

  Scenario: A failed lookup stays on its row
    When I open the Create Project page
    Then the Driftwood onboarding issue says it could not check GitHub and Add Project is disabled
    And the KubeElasti onboarding issue is still ready to add

  Scenario: Each ready row says its org came from the CNCF project list
    When I open the Create Project page
    Then the KubeElasti onboarding issue is labelled as coming from the CNCF project list
    And the Create Project page has no horizontal scroll

  Scenario: The page has no way to enter an org
    When I open the Create Project page
    Then the table has no field or button for entering an org

  Scenario: Add a project from an onboarding issue
    When I open the Create Project page
    Then the maturity for the KubeElasti onboarding issue defaults to Sandbox
    When I choose Incubating as the maturity for the KubeElasti onboarding issue
    And I click Add Project for the KubeElasti onboarding issue
    Then the request adds KubeElasti from its issue and maintainers.yaml as an Incubating project

  Scenario: The project header shows the onboarding issue in every section
    When I open the Project Atlas page
    Then the project header shows the Project Atlas onboarding issue as open with a link to its last comment
    And the onboarding issue is still shown in the FOSSA section
    And the project page has no horizontal scroll
