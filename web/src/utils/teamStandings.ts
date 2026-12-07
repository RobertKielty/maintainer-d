export type ProjectTeamLike = { name: string; managed: boolean };

export type TeamStanding = { name: string; managed: boolean };

// teamStandings pairs each of a person's team names with whether the project's
// team list marks that team managed. A name the project list does not hold is
// treated as not managed (defensive: every team is expected to resolve).
export function teamStandings(personTeams: string[] | null | undefined, projectTeams: ProjectTeamLike[]): TeamStanding[] {
  const managedByName = new Map<string, boolean>();
  projectTeams.forEach((team) => {
    managedByName.set(team.name, (managedByName.get(team.name) ?? false) || team.managed === true);
  });
  return (personTeams ?? []).map((name) => ({ name, managed: managedByName.get(name) === true }));
}

// managedTeamNames keeps only the teams that entitle a person to onboarding.
export function managedTeamNames(standings: TeamStanding[]): string[] {
  return standings.filter((standing) => standing.managed).map((standing) => standing.name);
}

// standingLabel writes a team name, followed by "(managed: false)" when the
// team is not managed. Managed is the default, so a managed team is unmarked.
export function standingLabel(standing: TeamStanding): string {
  return standing.managed ? standing.name : `${standing.name} (managed: false)`;
}

// teamListLabel joins every team, each marked as standingLabel describes.
export function teamListLabel(standings: TeamStanding[]): string {
  return standings.map(standingLabel).join(", ");
}
