package dotproject

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const maintainerEntriesFixture = `maintainers:
  - teams:
      - name: project-maintainers
        members:
          - alice-example
          - bob-example
      - name: other-team
        members:
          - carol-example
`

func TestParseProjectMaintainerEntriesReturnsLineNumbers(t *testing.T) {
	entries, status, parseErr := ParseProjectMaintainerEntries(maintainerEntriesFixture)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	require.Len(t, entries, 3)

	byHandle := make(map[string]int, len(entries))
	for _, entry := range entries {
		byHandle[entry.Handle] = entry.Line
	}
	assert.Equal(t, 5, byHandle["alice-example"])
	assert.Equal(t, 6, byHandle["bob-example"])
	assert.Equal(t, 9, byHandle["carol-example"])
}

func TestParseProjectMaintainerHandlesMatchesEntriesWrapper(t *testing.T) {
	entries, entryStatus, entryErr := ParseProjectMaintainerEntries(maintainerEntriesFixture)
	require.Equal(t, ParseStatusParsed, entryStatus, entryErr)

	handles, status, parseErr := ParseProjectMaintainerHandles(maintainerEntriesFixture)
	require.Equal(t, ParseStatusParsed, status, parseErr)

	expected := make([]string, 0, len(entries))
	for _, entry := range entries {
		expected = append(expected, entry.Handle)
	}
	sort.Strings(expected)
	sort.Strings(handles)
	assert.Equal(t, expected, handles)
}

func TestParseProjectMaintainerEntriesNoTeams(t *testing.T) {
	_, status, parseErr := ParseProjectMaintainerEntries(`maintainers:
  - teams: []
`)
	assert.Equal(t, ParseStatusInvalidShape, status)
	assert.Equal(t, "no managed team found", parseErr)
}

func TestParseProjectMaintainerEntriesTeamPresentButEmpty(t *testing.T) {
	_, status, parseErr := ParseProjectMaintainerEntries(`maintainers:
  - teams:
      - name: project-maintainers
        members: []
`)
	assert.Equal(t, ParseStatusInvalidShape, status)
	assert.Equal(t, "managed teams have no members", parseErr)
}

func TestParseProjectMaintainerEntriesAnyTeamName(t *testing.T) {
	// Upstream (cncf/automation#602) dropped the requirement that a
	// maintainer team be named exactly "project-maintainers" - any team
	// name, including one that used to be treated as a near-miss, is now
	// accepted.
	entries, status, parseErr := ParseProjectMaintainerEntries(`maintainers:
  - teams:
      - name: Project Maintainers
        members:
          - carol-example
`)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	require.Len(t, entries, 1)
	assert.Equal(t, "carol-example", entries[0].Handle)
}

func TestParseProjectMaintainerEntriesRejectsNonScalarMember(t *testing.T) {
	// A mapping member has no scalar value; silently skipping it would
	// report a parsed roster missing that maintainer, so the whole file is
	// rejected as malformed even when other members are valid strings.
	_, status, parseErr := ParseProjectMaintainerEntries(`maintainers:
  - teams:
      - name: project-maintainers
        members:
          - alice-example
          - {github: bob-example}
`)
	assert.Equal(t, ParseStatusInvalidShape, status)
	assert.Equal(t, "maintainer team member at line 6 is not a plain string", parseErr)
}

func TestParseProjectMaintainerEntriesRejectsNonStringScalarMember(t *testing.T) {
	// A YAML null, bool, or number is still a ScalarNode, so the Kind check
	// alone lets `- null` or `- 123` through as a bogus GitHub handle. The
	// tag must be checked too.
	_, status, parseErr := ParseProjectMaintainerEntries(`maintainers:
  - teams:
      - name: project-maintainers
        members:
          - alice-example
          - null
`)
	assert.Equal(t, ParseStatusInvalidShape, status)
	assert.Equal(t, "maintainer team member at line 6 is not a plain string", parseErr)
}

func TestParseProjectMaintainerEntriesResolvesAliasedMembers(t *testing.T) {
	// A typed yaml.Unmarshal resolves aliases transparently, but node-based
	// decoding surfaces `members: *maintainers` as an AliasNode, not a
	// SequenceNode - a Kind check that doesn't see through the alias would
	// wrongly report this roster as having no members.
	entries, status, parseErr := ParseProjectMaintainerEntries(`shared: &maintainer-list
  - alice-example
  - bob-example
maintainers:
  - teams:
      - name: project-maintainers
        members: *maintainer-list
`)
	require.Equal(t, ParseStatusParsed, status, parseErr)

	handles := make([]string, 0, len(entries))
	for _, entry := range entries {
		handles = append(handles, entry.Handle)
	}
	sort.Strings(handles)
	assert.Equal(t, []string{"alice-example", "bob-example"}, handles)
}

// A file in the shape cncf/automation#602 scaffolds: a managed `maintainers`
// team (no managed field) plus reviewers/emeritus teams marked unmanaged.
const post602Fixture = `maintainers:
  - teams:
      - name: maintainers
        members:
          - alice
          - bob
      - name: reviewers
        managed: false
        members:
          - carol
      - name: emeritus
        managed: false
        members:
          - dave
          - bob
`

func teamByName(t *testing.T, teams []ParsedTeam, name string) ParsedTeam {
	t.Helper()
	for _, team := range teams {
		if team.Name == name {
			return team
		}
	}
	t.Fatalf("team %q not found", name)
	return ParsedTeam{}
}

func handlesOf(team ParsedTeam) []string {
	handles := make([]string, 0, len(team.Members))
	for _, member := range team.Members {
		handles = append(handles, member.Handle)
	}
	return handles
}

func TestParseMaintainerTeamsReturnsEveryTeamWithManagedFlag(t *testing.T) {
	t.Parallel()

	teams, status, parseErr := ParseMaintainerTeams(post602Fixture)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	require.Len(t, teams, 3)

	maintainers := teamByName(t, teams, "maintainers")
	assert.Nil(t, maintainers.Managed)
	assert.True(t, maintainers.IsManaged())
	assert.Equal(t, []string{"alice", "bob"}, handlesOf(maintainers))

	reviewers := teamByName(t, teams, "reviewers")
	require.NotNil(t, reviewers.Managed)
	assert.False(t, reviewers.IsManaged())
	assert.Equal(t, []string{"carol"}, handlesOf(reviewers))

	emeritus := teamByName(t, teams, "emeritus")
	assert.False(t, emeritus.IsManaged())
	// bob is on a managed and an unmanaged team: he appears in both.
	assert.Equal(t, []string{"dave", "bob"}, handlesOf(emeritus))
}

func TestParseMaintainerTeamsKeepsLineNumbersAndTeamNames(t *testing.T) {
	t.Parallel()

	teams, status, parseErr := ParseMaintainerTeams(post602Fixture)
	require.Equal(t, ParseStatusParsed, status, parseErr)

	reviewers := teamByName(t, teams, "reviewers")
	require.Len(t, reviewers.Members, 1)
	assert.Equal(t, 10, reviewers.Members[0].Line)
	assert.Equal(t, "reviewers", reviewers.Members[0].TeamName)
}

func TestParseMaintainerTeamsExplicitManagedTrueIsManaged(t *testing.T) {
	t.Parallel()

	teams, status, parseErr := ParseMaintainerTeams(`maintainers:
  - teams:
      - name: core
        managed: true
        members:
          - alice
`)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	require.Len(t, teams, 1)
	require.NotNil(t, teams[0].Managed)
	assert.True(t, teams[0].IsManaged())
}

func TestParseMaintainerTeamsWithoutManagedFieldTreatsEveryTeamAsManaged(t *testing.T) {
	t.Parallel()

	// Files written before #602 never say `managed`; every team, including
	// ones that look like former maintainers, counts as managed. This is the
	// accepted consequence the drift report exists to surface.
	teams, status, parseErr := ParseMaintainerTeams(`maintainers:
  - teams:
      - name: project-maintainers
        members:
          - alice
      - name: emeritus
        members:
          - dave
`)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	require.Len(t, teams, 2)
	for _, team := range teams {
		assert.True(t, team.IsManaged(), team.Name)
	}
	assert.Equal(t, []string{"alice", "dave"}, ManagedHandles(teams))
}

func TestParseMaintainerTeamsNameNeverDecidesManaged(t *testing.T) {
	t.Parallel()

	teams, status, parseErr := ParseMaintainerTeams(`maintainers:
  - teams:
      - name: project-maintainers
        managed: false
        members:
          - old-lead
      - name: emeritus
        members:
          - current-lead
`)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	assert.False(t, teamByName(t, teams, "project-maintainers").IsManaged())
	assert.True(t, teamByName(t, teams, "emeritus").IsManaged())
	assert.Equal(t, []string{"current-lead"}, ManagedHandles(teams))
}

func TestParseMaintainerTeamsAllUnmanagedReportsNoManagedTeam(t *testing.T) {
	t.Parallel()

	_, status, parseErr := ParseMaintainerTeams(`maintainers:
  - teams:
      - name: reviewers
        managed: false
        members:
          - carol
`)
	assert.Equal(t, ParseStatusInvalidShape, status)
	assert.Equal(t, "no managed team found", parseErr)
}

func TestParseMaintainerTeamsEmptyManagedTeamsReportNoMembers(t *testing.T) {
	t.Parallel()

	// The unmanaged team has members, but no managed team does.
	_, status, parseErr := ParseMaintainerTeams(`maintainers:
  - teams:
      - name: maintainers
        members: []
      - name: emeritus
        managed: false
        members:
          - dave
`)
	assert.Equal(t, ParseStatusInvalidShape, status)
	assert.Equal(t, "managed teams have no members", parseErr)
}

func TestParseMaintainerTeamsRejectsNonBooleanManaged(t *testing.T) {
	t.Parallel()

	_, status, parseErr := ParseMaintainerTeams(`maintainers:
  - teams:
      - name: maintainers
        managed: "no"
        members:
          - alice
`)
	assert.Equal(t, ParseStatusInvalidShape, status)
	assert.Equal(t, `team "maintainers" has a non-boolean managed value`, parseErr)
}

func TestManagedMemberCountCountsDistinctManagedMembers(t *testing.T) {
	t.Parallel()

	teams, status, parseErr := ParseMaintainerTeams(`maintainers:
  - teams:
      - name: pipeline
        members:
          - alice
          - bob
      - name: triggers
        members:
          - bob
          - carol
      - name: emeritus
        managed: false
        members:
          - dave
`)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	assert.Equal(t, uint(3), ManagedMemberCount(teams))
	assert.Equal(t, []string{"alice", "bob", "carol"}, ManagedHandles(teams))
}

func TestParseProjectMaintainerEntriesLeavesOutUnmanagedOnlyMembers(t *testing.T) {
	t.Parallel()

	entries, status, parseErr := ParseProjectMaintainerEntries(post602Fixture)
	require.Equal(t, ParseStatusParsed, status, parseErr)

	handles := make([]string, 0, len(entries))
	for _, entry := range entries {
		handles = append(handles, entry.Handle)
		assert.Equal(t, "maintainers", entry.TeamName, entry.Handle)
	}
	assert.Equal(t, []string{"alice", "bob"}, handles)
}

func TestParseProjectMaintainerEntriesAttributesToManagedTeam(t *testing.T) {
	t.Parallel()

	// bob appears first on an unmanaged team; his entry must name the
	// managed team that actually grants him standing.
	entries, status, parseErr := ParseProjectMaintainerEntries(`maintainers:
  - teams:
      - name: emeritus
        managed: false
        members:
          - bob
      - name: maintainers
        members:
          - bob
`)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	require.Len(t, entries, 1)
	assert.Equal(t, "maintainers", entries[0].TeamName)
	assert.Equal(t, 9, entries[0].Line)
}
