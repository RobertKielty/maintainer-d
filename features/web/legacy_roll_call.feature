Feature: The legacy roll call is only for projects not yet on .project
  As a staff member
  I want the legacy roll call to appear only for the projects the foundation lists as holdouts
  So that every other project shows just its .project roll call

  Background:
    Given the maintainer-d database contains staff, maintainers, and projects
    And I am signed in as a staff member

  Scenario: A holdout project keeps the legacy roll call
    When I open the page of project "Project Atlas"
    Then the project route navigation lists LEGACY ROLL CALL

  Scenario: A project that is not a holdout has no legacy roll call
    When I open the page of project "Project Ember"
    Then I am taken to the DOT-PROJECT ROLL CALL section
    And the project route navigation does not list LEGACY ROLL CALL

  Scenario: The old legacy address of such a project goes to its .project section
    When I open the legacy address of project "Project Ember"
    Then I am taken to the DOT-PROJECT ROLL CALL section
