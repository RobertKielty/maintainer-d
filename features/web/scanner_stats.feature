Feature: Scanner services onboarding stats
  As a CNCF staff member
  I want one table of the projects being onboarded onto a scanning service
  So that I can see which have users left to join and repositories left to add

  Background:
    Given the maintainer-d database contains staff, maintainers, and projects

  Scenario: The table has the agreed columns and lists the projects being onboarded
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then the stats table has these headings
      | PROJECT                     |
      | SERVICE                     |
      | TEAM                        |
      | REGISTERED USERS            |
      | REPOS IMPORTED              |
      | REPOS NOT IMPORTED          |
      | % IMPORTED                  |
    And the stats table lists the projects "Project Fossa Full", "Project Fossa Partial", "Project Fossa Invites" and "Project Fossa Missing Email"
    And "Project Atlas" is not in the stats table

  Scenario: The page is clear that it tracks onboarding, not scanning
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then the page says it tracks onboarding and not scan results
    And the repository columns explain that they count repositories imported into the service

  Scenario: A project is a link to its onboarding issue, with its team and service
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then the project "Project Fossa Partial" links to "https://github.com/cncf/sandbox/issues/202"
    And its service is "FOSSA" and its team links to FOSSA

  Scenario: Registered users read as accepted of sent
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then the registered users for "Project Fossa Full" read as accepted of sent, with a percentage only when some were sent
    And the registered users for "Project Fossa Invites" count at least 4 sent, including invitations that did not succeed

  Scenario: Registered users show the team's members beside the invitations
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then the registered users for "Project Fossa Partial" show 2 members on the team
    And the registered users for "Project Fossa Full" show 3 members on the team
    And the registered users for "Project Fossa Invites" show 4 members on the team, kept from the last good read

  Scenario: Imported projects that are not counted are listed with the reason
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then for "Project Fossa Partial" the scanned repos note 1 imported project not counted
    And the note lists "internal-tool" as not on GitHub

  Scenario: Repositories are counted and shown as a percentage
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then for "Project Fossa Partial" the scanned repos are 2, the repos not added are 1 and the percentage is 67%
    And for "Project Fossa Full" the repos not added and the percentage are unavailable

  Scenario: The table opens with the lowest percentage first
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then the rows are in this order
      | Project Fossa Invites       |
      | Project Fossa Partial       |
      | Project Fossa Full          |
      | Project Fossa Missing Email |

  Scenario: Every column can be sorted and rows without a value stay last
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    And I sort by "PROJECT"
    Then the rows are in this order
      | Project Fossa Full          |
      | Project Fossa Invites       |
      | Project Fossa Missing Email |
      | Project Fossa Partial       |
    When I sort by "PROJECT" again
    Then the rows are in this order
      | Project Fossa Partial       |
      | Project Fossa Missing Email |
      | Project Fossa Invites       |
      | Project Fossa Full          |
    When I sort by "% IMPORTED"
    And I sort by "% IMPORTED" again
    Then the rows are in this order
      | Project Fossa Partial       |
      | Project Fossa Invites       |
      | Project Fossa Full          |
      | Project Fossa Missing Email |

  Scenario: The table can be filtered
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    And I filter the stats by project name "PARTIAL"
    Then the stats table lists only "Project Fossa Partial"
    When I filter the stats by project name "no such project"
    Then the stats table says no projects match
    When I clear the project filter and choose the service "FOSSA"
    Then the stats table lists 4 projects

  Scenario: The last good reading is kept, with its age, when FOSSA fails
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then for "Project Fossa Invites" the scanned repos are 1, the repos not added are 2 and the percentage is 33%
    And that row says the latest read failed and shows a reading from 3 hours ago
    And the page says when the data was last read

  Scenario: A spinner shows while a row is being read
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page while a read is in progress for "Project Fossa Partial"
    Then that row shows a spinner
    And when the read finishes the spinner goes and the figures stay

  Scenario: A project never read shows unavailable, not zero
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page with "Project Fossa Partial" never read
    Then for "Project Fossa Partial" the scanned repos, repos not added and percentage are unavailable, not zero
    And its registered users and team are still shown

  Scenario: Staff can ask for a fresh read
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    And I choose Refresh
    Then a fresh read of the projects is requested

  Scenario: An unreadable issue list is reported
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page with the issue list unavailable
    Then the page says the list of open issues is unavailable and shows no rows

  Scenario: Staff reach the page from the navigation
    Given I am signed in as a staff member
    When I open the home page
    And I choose the ONBOARDING PROGRESS link
    Then the scanner services onboarding stats page is open

  Scenario: A maintainer does not see the link and is refused the page
    Given I am signed in as maintainer "self"
    When I open the home page
    Then there is no ONBOARDING PROGRESS link
    When I open the scanner services onboarding stats page as a non-staff user
    Then the page says it is for staff only

  Scenario: The page fits a laptop screen in both themes
    Given I am signed in as a staff member
    When I open the scanner services onboarding stats page
    Then the stats page has no horizontal scroll
    And the stats table is visible in the light theme
    And the stats table is visible in the dark theme
