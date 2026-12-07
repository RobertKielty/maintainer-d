import assert from "node:assert/strict";
import { test } from "node:test";

import { managedTeamNames, standingLabel, teamListLabel, teamStandings } from "./teamStandings";

const projectTeams = [
  { name: "maintainers", managed: true },
  { name: "emeritus", managed: false },
];

test("teamStandings pairs each team name with its managed flag", () => {
  assert.deepEqual(teamStandings(["maintainers", "emeritus"], projectTeams), [
    { name: "maintainers", managed: true },
    { name: "emeritus", managed: false },
  ]);
});

test("a team name missing from the project list is treated as not managed", () => {
  assert.deepEqual(teamStandings(["ghost"], projectTeams), [{ name: "ghost", managed: false }]);
  assert.deepEqual(teamStandings(undefined, projectTeams), []);
});

test("a name held twice is managed when any entry is managed", () => {
  const dup = [
    { name: "x", managed: false },
    { name: "x", managed: true },
  ];
  assert.deepEqual(teamStandings(["x"], dup), [{ name: "x", managed: true }]);
});

test("managedTeamNames drops teams that are not managed", () => {
  const standings = teamStandings(["maintainers", "emeritus"], projectTeams);
  assert.deepEqual(managedTeamNames(standings), ["maintainers"]);
  assert.deepEqual(managedTeamNames(teamStandings(["emeritus"], projectTeams)), []);
});

test("standingLabel marks only teams that are not managed", () => {
  assert.equal(standingLabel({ name: "maintainers", managed: true }), "maintainers");
  assert.equal(standingLabel({ name: "emeritus", managed: false }), "emeritus (managed: false)");
});

test("teamListLabel lists every team with the mark after unmanaged ones", () => {
  assert.equal(teamListLabel(teamStandings(["maintainers", "emeritus"], projectTeams)), "maintainers, emeritus (managed: false)");
  assert.equal(teamListLabel([]), "");
});
