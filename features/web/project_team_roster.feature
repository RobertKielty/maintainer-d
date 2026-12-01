Feature: Project roster grouped by team
  As a staff member
  I want a project's maintainers grouped under the teams they belong to
  So I can see who is active (on a managed team) and who is emeritus (only on unmanaged teams)

  Background:
    Given the maintainer-d database contains staff, maintainers, and projects
    And I am signed in as a staff member

  Scenario: Staff sees an adopted project's maintainers under their .project teams
    When I open the roster of project "Project Atlas"
    Then the roster lists "Antonio Example" under the managed team "project-maintainers"
    And the roster lists "Renee Sample" under the managed team "maintainers"
    And the roster lists "Alex Example" under the unmanaged team "emeritus"

  Scenario: The roster has no maintainer status controls
    When I open the roster of project "Project Atlas"
    Then the roster shows no maintainer status controls

  Scenario: Adding maintainers is only offered on projects that have not adopted .project
    When I open the dot-project roll call of project "Project Atlas"
    Then the project says its maintainers are managed in its .project repo
    And the .project handle "unmapped-dotproject" cannot be added as a maintainer
    When I open the dot-project roll call of project "Project Ember"
    Then the project does not say its maintainers are managed in its .project repo
    And the .project handle "unmapped-ember" can be added as a maintainer
