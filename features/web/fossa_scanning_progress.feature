Feature: FOSSA scanning progress for a project
  As a CNCF staff member
  I want to see how many of a project's maintainers are onboarded onto FOSSA and how many of its repositories are imported
  So that I can judge whether the project's onboarding to license scanning is complete

  Background:
    Given the maintainer-d database contains staff, maintainers, and projects
    And I am signed in as a staff member

  Scenario: Repositories are counted against the project's GitHub repositories
    When I open the FOSSA section of project "Project Fossa Partial"
    Then the repositories imported figure reads "2 of 3" and 67%
    And the imported repositories include "project-fossa-partial/api" and "project-fossa-partial/web" as links
    And the imported repository "internal-tool" is shown as plain text, not a link
    And the repositories not imported are "docs"
    And the .project and archived repositories are in neither the figure nor the lists

  Scenario: Maintainers onboarded are shown with a percentage
    When I open the FOSSA section of project "Project Fossa Full"
    Then the maintainers onboarded figure reads "2 of 2" and 100%

  Scenario: A project with no GitHub org still shows what is imported
    When I open the FOSSA section of project "Project Fossa Full"
    Then the section says the comparison with GitHub is unavailable because the project has no GitHub org
    And the imported repositories include "project-fossa-full/core" as a link

  Scenario: Nothing imported is stated plainly
    When I open the FOSSA section of project "Project Fossa Missing Email"
    Then the section says no repositories have been imported yet

  Scenario: A FOSSA failure is not shown as zero
    When I open the FOSSA section of project "Project Fossa Invites"
    Then the section says the repository report is unavailable because FOSSA could not be asked
    And the section shows no repository figure, no imported list and no not-imported list

  Scenario: The rest of the FOSSA section does not wait for the report
    When I open the FOSSA section of project "Project Fossa Partial" while the report is slow
    Then the section shows a loading message for the report
    And the FOSSA team table is already shown
    And the report appears when it arrives

  Scenario: The report is visible in both themes without horizontal scroll
    When I open the FOSSA section of project "Project Fossa Partial"
    Then the scanner onboarding progress panel is visible in the light theme
    And the scanner onboarding progress panel is visible in the dark theme
    And the FOSSA section has no horizontal scroll
