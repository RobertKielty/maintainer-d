package dotproject

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildMaintainerRosterPatchAddsMissingMaintainersAndRemovesPlaceholders(t *testing.T) {
	source := `maintainers:
  - teams:
      - name: project-maintainers
        members:
          # TODO: Add maintainer GitHub handles
          # TODO: Add maintainer handles
          # TODO: reconcile this roster after launch
          - github-handle
          - alice
`

	patch, err := BuildMaintainerRosterPatch(source, []string{"alice", "Bob", "@carol"})
	require.NoError(t, err)

	assert.Equal(t, []string{"bob", "carol"}, patch.AddedHandles)
	assert.Equal(t, []string{"# TODO: Add maintainer GitHub handles", "# TODO: Add maintainer handles", "# TODO: reconcile this roster after launch", "- github-handle"}, patch.RemovedPlaceholders)
	assert.Equal(t, `maintainers:
  - teams:
      - name: project-maintainers
        members:
          - alice
          - bob
          - carol
`, patch.Proposed)
}

func TestBuildMaintainerRosterPatchAddsMembersBlockWhenMissing(t *testing.T) {
	source := `maintainers:
  - teams:
      - name: project-maintainers
`

	patch, err := BuildMaintainerRosterPatch(source, []string{"alice"})
	require.NoError(t, err)

	assert.Equal(t, []string{"alice"}, patch.AddedHandles)
	assert.Equal(t, `maintainers:
  - teams:
      - name: project-maintainers
        members:
          - alice
`, patch.Proposed)
}

func TestBuildMaintainerRosterPatchErrorsWhenProjectMaintainersTeamMissing(t *testing.T) {
	_, err := BuildMaintainerRosterPatch("maintainers: []\n", []string{"alice"})
	require.Error(t, err)
}

func TestGenerateMaintainersRosterYAMLPopulatesActiveHandles(t *testing.T) {
	yamlContent := GenerateMaintainersRosterYAML([]string{"Bob", "@alice", "alice"})

	assert.Equal(t, `maintainers:
  - teams:
      - name: "maintainers"
        members:
          - bob
          - alice
`, yamlContent)
}

func TestGenerateMaintainersRosterYAMLAddsPlaceholderWhenNoActiveHandles(t *testing.T) {
	yamlContent := GenerateMaintainersRosterYAML(nil)

	assert.Equal(t, `maintainers:
  - teams:
      - name: "maintainers"
        members:
          # TODO: Add maintainer GitHub handles
          - github-handle
`, yamlContent)
}

func TestGenerateMaintainersRosterYAMLRoundTripsThroughDiscoveryParser(t *testing.T) {
	yamlContent := GenerateMaintainersRosterYAML([]string{"alice", "bob"})

	handles, status, parseErr := ParseProjectMaintainerHandles(yamlContent)
	require.Equal(t, ParseStatusParsed, status, parseErr)
	assert.ElementsMatch(t, []string{"alice", "bob"}, handles)
}

func TestBuildMaintainerRosterPatchSkipsUnmanagedTeams(t *testing.T) {
	t.Parallel()

	source := `maintainers:
  - teams:
      - name: emeritus
        managed: false
        members:
          - dave
      - name: maintainers
        members:
          - alice
`
	patch, err := BuildMaintainerRosterPatch(source, []string{"alice", "bob"})
	require.NoError(t, err)
	assert.Equal(t, []string{"bob"}, patch.AddedHandles)
	assert.Equal(t, `maintainers:
  - teams:
      - name: emeritus
        managed: false
        members:
          - dave
      - name: maintainers
        members:
          - alice
          - bob
`, patch.Proposed)
}

func TestBuildMaintainerRosterPatchSkipsUnmanagedTeamWhenNameIsNotFirstKey(t *testing.T) {
	t.Parallel()

	source := `maintainers:
  - teams:
      - managed: false
        name: emeritus
        members:
          - dave
      - name: maintainers
        members:
          - alice
`
	patch, err := BuildMaintainerRosterPatch(source, []string{"bob"})
	require.NoError(t, err)
	assert.Contains(t, patch.Proposed, "      - name: maintainers\n        members:\n          - alice\n          - bob\n")
	assert.Contains(t, patch.Proposed, "        name: emeritus\n        members:\n          - dave\n      - name")
}

func TestBuildMaintainerRosterPatchErrorsWhenEveryTeamIsUnmanaged(t *testing.T) {
	t.Parallel()

	_, err := BuildMaintainerRosterPatch(`maintainers:
  - teams:
      - name: emeritus
        managed: false
        members:
          - dave
`, []string{"alice"})
	require.Error(t, err)
}
