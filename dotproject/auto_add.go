package dotproject

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"maintainerd/model"
	"maintainerd/provenance"

	"go.uber.org/zap"
)

type AutoAddStore interface {
	GetMaintainerMapByGitHubAccount() (map[string]model.Maintainer, error)
	GetMaintainersByProject(projectID uint) ([]model.Maintainer, error)
	UpsertMaintainerWithIdentity(projectID uint, name, email, githubHandle, company, lfxUserID string) (*model.Maintainer, bool, bool, error)
	UpsertMaintainerIdentityObservation(observation *model.MaintainerIdentityObservation) (*model.MaintainerIdentityObservation, error)
	AdoptMaintainerIdentityObservations(maintainerID, projectID uint, sourceRef string) (int64, error)
	GetLatestMaintainerIdentityObservation(source string, maintainerID uint) (*model.MaintainerIdentityObservation, error)
	GetLatestMaintainerIdentityObservationByRef(source string, projectID uint, sourceRef string) (*model.MaintainerIdentityObservation, error)
	LogAuditEvent(logger *zap.SugaredLogger, event model.AuditLog) error
}

type LFXIdentityResolver interface {
	ResolveMaintainerIdentity(ctx context.Context, githubHandle, email string) (LFXIdentityResult, error)
}

// GitHubProfileResolver looks up the display name on a GitHub user's profile.
// A handle found in .project/maintainers.yaml has already been through PR
// review, so it is trusted as the maintainer's identity; the profile name is
// used to give that maintainer a real name instead of "Unknown maintainer"
// when no other source (foundation CSV, LFX) has one.
type GitHubProfileResolver interface {
	GetMaintainerName(ctx context.Context, githubHandle string) (string, error)
}

type LFXIdentityResult struct {
	UserID     string
	LFID       string
	Name       string
	Email      string
	Company    string
	GitHubUser string
	Confidence string
	Reason     string
	RawPayload string
}

type AutoMaintainerAdder struct {
	Store      AutoAddStore
	Foundation *FoundationMaintainerIndex
	LFX        LFXIdentityResolver
	// GitHubProfiles is optional; when nil, a newly created maintainer's name
	// falls back to whatever the foundation CSV provided (often empty).
	GitHubProfiles GitHubProfileResolver
	// Provenance resolves a source line to the commit/PR/review that
	// introduced it. Optional: when nil, observations still write with
	// their location fields but no PR/review evidence, and confidence
	// derivation treats the review state as unresolvable.
	Provenance         *provenance.Resolver
	Actor              string
	CheckFoundationCSV bool
	AutoAddMaintainers bool
	Now                func() time.Time
	Logger             *zap.SugaredLogger
}

type AutoAddSummary struct {
	Candidates                int
	DryRunCandidates          int
	CreatedMaintainers        int
	LinkedMaintainers         int
	WouldCreateMaintainers    int
	WouldLinkMaintainers      int
	SkippedFoundationMissing  int
	SkippedCSVLoadFailed      int
	SkippedProjectMismatch    int
	SkippedInvalidMaintainers int
	LFXAttempted              int
	LFXMatched                int
	LFXUnmatched              int
	LFXErrored                int
	Errored                   int
	AuditFailures             int
	WouldCreate               []AutoAddCandidateSummary
	WouldLink                 []AutoAddCandidateSummary
}

type AutoAddCandidateSummary struct {
	ProjectID uint   `json:"project_id"`
	Project   string `json:"project"`
	GitHub    string `json:"github"`
	LFXID     string `json:"lfx_id"`
	Name      string `json:"name"`
	Company   string `json:"company"`
	Email     string `json:"email"`
}

func (s *AutoAddSummary) add(other AutoAddSummary) {
	s.Candidates += other.Candidates
	s.DryRunCandidates += other.DryRunCandidates
	s.CreatedMaintainers += other.CreatedMaintainers
	s.LinkedMaintainers += other.LinkedMaintainers
	s.WouldCreateMaintainers += other.WouldCreateMaintainers
	s.WouldLinkMaintainers += other.WouldLinkMaintainers
	s.SkippedFoundationMissing += other.SkippedFoundationMissing
	s.SkippedCSVLoadFailed += other.SkippedCSVLoadFailed
	s.SkippedProjectMismatch += other.SkippedProjectMismatch
	s.SkippedInvalidMaintainers += other.SkippedInvalidMaintainers
	s.LFXAttempted += other.LFXAttempted
	s.LFXMatched += other.LFXMatched
	s.LFXUnmatched += other.LFXUnmatched
	s.LFXErrored += other.LFXErrored
	s.Errored += other.Errored
	s.AuditFailures += other.AuditFailures
	s.WouldCreate = append(s.WouldCreate, other.WouldCreate...)
	s.WouldLink = append(s.WouldLink, other.WouldLink...)
}

func (a *AutoMaintainerAdder) ProcessProject(ctx context.Context, project model.Project, result *DiscoveryResult) (AutoAddSummary, error) {
	summary := AutoAddSummary{}
	if a == nil || a.Store == nil {
		return summary, fmt.Errorf("auto maintainer adder store is required")
	}
	if result == nil || !result.MaintainersFile.Exists {
		return summary, nil
	}
	if a.CheckFoundationCSV && a.Foundation == nil {
		summary.SkippedCSVLoadFailed++
		return summary, fmt.Errorf("foundation csv gate is enabled but foundation csv was not loaded")
	}

	// Members of every team, managed or not, are processed once each. A
	// handle is attributed to the first managed team (in file order) that
	// lists it, else to the first team that does. Members of managed teams
	// (a missing `managed` field means managed) go through the foundation-CSV
	// gate and LFX resolution; people only on `managed: false` teams skip
	// both, since .project provisions nothing to them and they only need a
	// maintainer row to appear under their team.
	teams, status, parseErr := result.Teams, ParseStatusParsed, ""
	if teams == nil {
		teams, status, parseErr = ParseMaintainerTeams(result.MaintainersFile.Body)
	}
	if status != ParseStatusParsed {
		summary.SkippedInvalidMaintainers++
		if a.Logger != nil {
			a.Logger.Infow(
				"skipping auto-add for invalid maintainers.yaml file",
				"project_id", project.ID,
				"project_name", project.Name,
				"maintainers_url", fileDiscoveryURL(result.MaintainersFile),
				"parse_status", status,
				"parse_error", parseErr,
			)
		}
		return summary, nil
	}
	entries := managedEntries(teams)
	lineByHandle := make(map[string]int, len(entries))
	teamByHandle := make(map[string]string, len(entries))
	managedHandle := make(map[string]bool, len(entries))
	handles := make([]string, 0, len(entries))
	for _, entry := range entries {
		lineByHandle[entry.Handle] = entry.Line
		teamByHandle[entry.Handle] = entry.TeamName
		managedHandle[entry.Handle] = true
		handles = append(handles, entry.Handle)
	}
	for _, entry := range unmanagedOnlyEntries(teams, managedHandle) {
		lineByHandle[entry.Handle] = entry.Line
		teamByHandle[entry.Handle] = entry.TeamName
		handles = append(handles, entry.Handle)
	}

	byHandle, err := a.Store.GetMaintainerMapByGitHubAccount()
	if err != nil {
		return summary, err
	}
	projectMaintainers, err := a.Store.GetMaintainersByProject(project.ID)
	if err != nil {
		return summary, err
	}
	linked := make(map[uint]struct{}, len(projectMaintainers))
	for _, maintainer := range projectMaintainers {
		linked[maintainer.ID] = struct{}{}
	}

	now := time.Now().UTC()
	if a.Now != nil {
		now = a.Now().UTC()
	}

	for _, handle := range handles {
		normalized := NormalizeGitHubHandle(handle)
		if normalized == "" || isPlaceholderGitHubHandle(normalized) {
			continue
		}
		summary.Candidates++
		if !a.AutoAddMaintainers {
			summary.DryRunCandidates++
		}

		existing, hasExisting := byHandle[normalized]
		var maintainerID *uint
		if hasExisting {
			id := existing.ID
			maintainerID = &id
		}

		if err := a.writeDotProjectObservation(ctx, project, maintainerID, normalized, result.MaintainersFile, result.DefaultBranch, lineByHandle[normalized], teamByHandle[normalized], now); err != nil {
			// An expired run context is the run's failure, not this row's:
			// counting it as an audit failure and continuing would let a
			// timed-out run finish as a non-partial success. Ordinary
			// provenance failures stay tolerated per-row.
			if ctx.Err() != nil {
				return summary, ctx.Err()
			}
			summary.AuditFailures++
		}

		record := FoundationMaintainerRecord{
			Project: strings.TrimSpace(project.Name),
			GitHub:  handle,
		}
		if !managedHandle[normalized] {
			if err := a.processUnmanagedMember(ctx, project, result, record, normalized, existing, hasExisting, linked, now, teamByHandle[normalized], &summary); err != nil {
				return summary, err
			}
			continue
		}
		if a.CheckFoundationCSV {
			var ok bool
			record, ok = a.Foundation.Lookup(project.Name, normalized)
			if !ok {
				record = FoundationMaintainerRecord{
					Project: strings.TrimSpace(project.Name),
					GitHub:  normalized,
				}
				reason := normalized + " not found in cncf/foundation project-maintainers.csv for project " + project.Name
				if a.Foundation.HasGitHub(normalized) {
					summary.SkippedProjectMismatch++
					reason = normalized + " exists in cncf/foundation project-maintainers.csv under a different project"
				} else {
					summary.SkippedFoundationMissing++
				}
				if err := a.writeFoundationObservation(ctx, project.ID, maintainerID, normalized, record, now, "unmatched", reason, false, nil); err != nil {
					if ctx.Err() != nil {
						return summary, ctx.Err()
					}
					summary.AuditFailures++
				}
				continue
			}
		}

		// Only record a foundation observation when the CSV was actually
		// consulted; with the gate off, `record` is synthesized from the
		// handle and a "matched" row would assert evidence never queried.
		if a.CheckFoundationCSV {
			if err := a.writeFoundationObservation(ctx, project.ID, maintainerID, normalized, record, now, "matched", "present in cncf/foundation project-maintainers.csv", true, nil); err != nil {
				if ctx.Err() != nil {
					return summary, ctx.Err()
				}
				summary.AuditFailures++
			}
		}

		if hasExisting {
			if _, ok := linked[existing.ID]; ok {
				continue
			}
			entry := a.candidateSummary(project, record, normalized, &existing, nil)
			if !a.AutoAddMaintainers {
				summary.WouldLinkMaintainers++
				summary.WouldLink = append(summary.WouldLink, entry)
				continue
			}
			maintainer, _, _, err := a.Store.UpsertMaintainerWithIdentity(project.ID, existing.Name, existing.Email, existing.GitHubAccount, companyName(existing.Company.Name, record.Company), existing.LFXUserID)
			if err != nil {
				return summary, err
			}
			// The upsert no longer attaches anyone to the project: the
			// team reconciliation that follows auto-add does. An existing
			// maintainer who was not yet on the project is "linked" by it.
			summary.LinkedMaintainers++
			if err := a.logAutoAdd(project, maintainer, record, result, nil, now, "linked", teamByHandle[normalized]); err != nil {
				summary.AuditFailures++
			}
			continue
		}

		identity := LFXIdentityResult{}
		if a.LFX != nil {
			summary.LFXAttempted++
			resolved, err := a.LFX.ResolveMaintainerIdentity(ctx, normalized, "")
			if err != nil {
				summary.LFXErrored++
				return summary, err
			} else {
				identity = resolved
				if isUsableLFXConfidence(identity.Confidence) {
					summary.LFXMatched++
				} else {
					summary.LFXUnmatched++
				}
			}
		}

		entry := a.candidateSummary(project, record, normalized, nil, &identity)
		if !a.AutoAddMaintainers {
			summary.WouldCreateMaintainers++
			summary.WouldCreate = append(summary.WouldCreate, entry)
			continue
		}

		email := "EMAIL_MISSING"
		lfxUserID := ""
		if isUsableLFXConfidence(identity.Confidence) {
			if value := strings.TrimSpace(identity.Email); value != "" {
				email = value
			}
			lfxUserID = strings.TrimSpace(identity.UserID)
		}
		name := a.resolveMaintainerName(ctx, normalized, record.Name)
		maintainer, created, _, err := a.Store.UpsertMaintainerWithIdentity(project.ID, name, email, displayGitHub(record, normalized), record.Company, lfxUserID)
		if err != nil {
			return summary, err
		}
		if created {
			summary.CreatedMaintainers++
		} else {
			summary.LinkedMaintainers++
		}
		if maintainer != nil {
			// The dot-project and foundation observations for this handle
			// were written earlier in the iteration, before the maintainer
			// existed, so their maintainer_id is NULL. Attach them now.
			if _, err := a.Store.AdoptMaintainerIdentityObservations(maintainer.ID, project.ID, "github:"+normalized); err != nil {
				summary.AuditFailures++
			}
		}
		if err := a.logAutoAdd(project, maintainer, record, result, &identity, now, actionFor(created), teamByHandle[normalized]); err != nil {
			summary.AuditFailures++
		}
	}
	return summary, nil
}

// unmanagedOnlyEntries returns one entry per member of an unmanaged team who
// is on no managed team (managedHandles), attributed to the first unmanaged
// team in file order that lists them, sorted by handle.
func unmanagedOnlyEntries(teams []ParsedTeam, managedHandles map[string]bool) []MaintainerEntry {
	seen := make(map[string]MaintainerEntry)
	for _, team := range teams {
		if team.IsManaged() {
			continue
		}
		for _, member := range team.Members {
			if managedHandles[member.Handle] {
				continue
			}
			if _, exists := seen[member.Handle]; exists {
				continue
			}
			seen[member.Handle] = member
		}
	}
	result := make([]MaintainerEntry, 0, len(seen))
	for _, entry := range seen {
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Handle < result[j].Handle })
	return result
}

// processUnmanagedMember handles a member who is only on `managed: false`
// teams: the foundation-CSV gate and LFX resolution are skipped entirely,
// and a missing maintainer is created from the GitHub profile name (falling
// back to the handle) so team reconciliation can place them under their team.
func (a *AutoMaintainerAdder) processUnmanagedMember(ctx context.Context, project model.Project, result *DiscoveryResult, record FoundationMaintainerRecord, normalized string, existing model.Maintainer, hasExisting bool, linked map[uint]struct{}, now time.Time, teamName string, summary *AutoAddSummary) error {
	if hasExisting {
		if _, ok := linked[existing.ID]; ok {
			return nil
		}
		if !a.AutoAddMaintainers {
			summary.WouldLinkMaintainers++
			summary.WouldLink = append(summary.WouldLink, a.candidateSummary(project, record, normalized, &existing, nil))
			return nil
		}
		summary.LinkedMaintainers++
		if err := a.logAutoAdd(project, &existing, record, result, nil, now, "linked", teamName); err != nil {
			summary.AuditFailures++
		}
		return nil
	}

	if !a.AutoAddMaintainers {
		summary.WouldCreateMaintainers++
		summary.WouldCreate = append(summary.WouldCreate, a.candidateSummary(project, record, normalized, nil, nil))
		return nil
	}

	name := a.resolveMaintainerName(ctx, normalized, "")
	if name == "" {
		name = normalized
	}
	maintainer, created, _, err := a.Store.UpsertMaintainerWithIdentity(project.ID, name, "EMAIL_MISSING", displayGitHub(record, normalized), "", "")
	if err != nil {
		return err
	}
	if created {
		summary.CreatedMaintainers++
	} else {
		summary.LinkedMaintainers++
	}
	if maintainer != nil {
		if _, err := a.Store.AdoptMaintainerIdentityObservations(maintainer.ID, project.ID, "github:"+normalized); err != nil {
			summary.AuditFailures++
		}
	}
	if err := a.logAutoAdd(project, maintainer, record, result, nil, now, actionFor(created), teamName); err != nil {
		summary.AuditFailures++
	}
	return nil
}

func (a *AutoMaintainerAdder) writeFoundationObservation(ctx context.Context, projectID uint, maintainerID *uint, github string, record FoundationMaintainerRecord, now time.Time, status, reason string, lookupPerformed bool, extra map[string]any) error {
	payload := map[string]any{
		"row":        record.Raw,
		"project":    record.Project,
		"name":       record.Name,
		"company":    record.Company,
		"github":     record.GitHub,
		"line":       record.LineNumber,
		"source_url": "",
		"commit_sha": "",
		"line_url":   "",
	}
	if a.Foundation != nil {
		payload["source_url"] = a.Foundation.SourceURL
		payload["commit_sha"] = a.Foundation.CommitSHA
		payload["line_url"] = a.Foundation.LineURL(record)
	}
	for key, value := range extra {
		payload[key] = value
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	var prov provenance.LineProvenance
	reviewState := provenance.ReviewStateUnknown
	if lookupPerformed && record.LineNumber > 0 {
		var resolveErr error
		prov, reviewState, resolveErr = a.resolveFoundationProvenance(ctx, record)
		if resolveErr != nil {
			// The upsert overwrites every provenance column, so writing the
			// empty result of a failed lookup would blank evidence a healthy
			// run already recorded. Skip the write and return the error so the
			// caller counts an audit failure - production loggers are no-op,
			// so a nil return would hide the skip entirely. The row refreshes
			// on the next successful run.
			if a.Logger != nil {
				a.Logger.Warnw("keeping previously recorded foundation-csv observation after provenance failure", "error", resolveErr, "github", github, "project_id", projectID)
			}
			return resolveErr
		}
	}
	confidence := provenance.Confidence(provenance.SourceFoundationCSV, reviewState, lookupPerformed)

	pid := projectID
	observation := &model.MaintainerIdentityObservation{
		MaintainerID:      maintainerID,
		ProjectID:         &pid,
		Source:            FoundationCSVSource,
		SourceRef:         "github:" + NormalizeGitHubHandle(github),
		Name:              strings.TrimSpace(record.Name),
		GitHubUser:        displayGitHub(record, github),
		CompanyName:       strings.TrimSpace(record.Company),
		MatchStatus:       status,
		MatchReason:       reason,
		Confidence:        confidence,
		RawPayload:        string(raw),
		ObservedAt:        now,
		SourceFilePath:    a.foundationCSVPath(),
		SourceLine:        record.LineNumber,
		SourceCommitSHA:   prov.CommitSHA,
		SourceLineURL:     a.foundationLineURL(record),
		SourcePRNumber:    prov.PRNumber,
		SourcePRURL:       prov.PRURL,
		SourceReviewState: reviewState,
	}
	// prov.CommitSHA is the commit blamed for this line - the commit the PR
	// and review evidence actually belong to. Only when no blame resolution
	// happened does the CSV snapshot commit stand in as a weaker locator.
	if observation.SourceCommitSHA == "" && a.Foundation != nil {
		observation.SourceCommitSHA = a.Foundation.CommitSHA
	}
	_, err = a.Store.UpsertMaintainerIdentityObservation(observation)
	return err
}

// resolveFoundationProvenance resolves the commit/PR/review evidence behind
// a foundation-csv line. An unresolvable source (unparseable source URL, no
// resolver configured) reports ReviewStateUnknown with a nil error rather
// than treating the line as unreviewed - an unresolvable source must never
// read as negative evidence. An API error is returned so the caller can skip
// persisting the empty result.
// foundationCSVPath reports the path of the CSV file actually consulted,
// parsed from the index's source URL, so the stored SourceFilePath agrees
// with SourceLineURL and the blame lookup when a non-default CSV path is
// configured. The well-known default only stands in when no URL is parseable.
func (a *AutoMaintainerAdder) foundationCSVPath() string {
	if a.Foundation != nil {
		if _, _, _, path, ok := provenance.ParseGitHubBlobURL(a.Foundation.SourceURL); ok && strings.TrimSpace(path) != "" {
			return path
		}
	}
	return "project-maintainers.csv"
}

func (a *AutoMaintainerAdder) resolveFoundationProvenance(ctx context.Context, record FoundationMaintainerRecord) (provenance.LineProvenance, string, error) {
	if a.Provenance == nil || a.Foundation == nil {
		return provenance.LineProvenance{}, provenance.ReviewStateUnknown, nil
	}
	owner, repo, ref, path, ok := provenance.ParseGitHubBlobURL(a.Foundation.SourceURL)
	if !ok {
		return provenance.LineProvenance{}, provenance.ReviewStateUnknown, nil
	}
	// SourceURL is built from CommitSHA once a snapshot is pinned, so the ref
	// parsed out of it is already a SHA, not a branch - PR disambiguation
	// needs the configured branch name (a PR's base can never equal a bare
	// SHA), so use the branch the loader recorded rather than deriving one
	// from the blob URL.
	branch := a.Foundation.Branch
	if sha := strings.TrimSpace(a.Foundation.CommitSHA); sha != "" {
		ref = sha
	}
	prov, err := a.Provenance.Resolve(ctx, owner, repo, ref, branch, path, record.LineNumber)
	if err != nil {
		if a.Logger != nil {
			a.Logger.Warnw("failed to resolve foundation-csv provenance", "error", err, "owner", owner, "repo", repo, "path", path, "line", record.LineNumber)
		}
		// A lookup that errored (transient API failure, expired run context)
		// is distinct from one that legitimately found nothing: the caller
		// must not persist its empty result over previously stored evidence.
		return provenance.LineProvenance{}, provenance.ReviewStateUnknown, err
	}
	reviewState := prov.ReviewState
	if reviewState == "" {
		reviewState = provenance.ReviewStateUnknown
	}
	return prov, reviewState, nil
}

// dotProjectMatchReason reports why github was matched, naming the team it
// was found in when the parsed entry carries a team name.
func dotProjectMatchReason(teamName string) string {
	teamName = strings.TrimSpace(teamName)
	if teamName == "" {
		return "member of a maintainer team in .project/maintainers.yaml"
	}
	return fmt.Sprintf("member of the %q team in .project/maintainers.yaml", teamName)
}

// dotProjectAuditSource names the maintainers.yaml team a handle was found
// in, rather than assuming the retired "project-maintainers" team name.
func dotProjectAuditSource(teamName string) string {
	teamName = strings.TrimSpace(teamName)
	if teamName == "" {
		return ".project/maintainers.yaml"
	}
	return ".project/maintainers.yaml " + teamName
}

// writeDotProjectObservation records that github was found in a maintainer
// team of the dot-project maintainers.yaml file - membership there is the
// current gatekeeping mechanism for official CNCF project maintainer status.
func (a *AutoMaintainerAdder) writeDotProjectObservation(ctx context.Context, project model.Project, maintainerID *uint, github string, file FileDiscovery, branch string, line int, teamName string, now time.Time) error {
	prov, reviewState, resolveErr := a.resolveDotProjectProvenance(ctx, project, file, branch, line)
	if resolveErr != nil {
		// The upsert overwrites every provenance column, so writing the empty
		// result of a failed lookup would blank evidence a healthy run already
		// recorded. Skip the write and return the error so the caller counts
		// an audit failure - production loggers are no-op, so a nil return
		// would hide the skip entirely. The row refreshes on the next
		// successful run.
		if a.Logger != nil {
			a.Logger.Warnw("keeping previously recorded dot-project observation after provenance failure", "error", resolveErr, "github", github, "project_id", project.ID)
		}
		return resolveErr
	}
	confidence := provenance.Confidence(provenance.SourceDotProject, reviewState, true)

	pid := project.ID
	observation := &model.MaintainerIdentityObservation{
		MaintainerID:      maintainerID,
		ProjectID:         &pid,
		Source:            provenance.SourceDotProject,
		SourceRef:         "github:" + NormalizeGitHubHandle(github),
		GitHubUser:        github,
		MatchStatus:       "matched",
		MatchReason:       dotProjectMatchReason(teamName),
		Confidence:        confidence,
		ObservedAt:        now,
		SourceFilePath:    strings.TrimSpace(file.Path),
		SourceLine:        line,
		SourceCommitSHA:   dotProjectSourceCommitSHA(prov, file),
		SourceLineURL:     dotProjectLineURL(file, line),
		SourcePRNumber:    prov.PRNumber,
		SourcePRURL:       prov.PRURL,
		SourceReviewState: reviewState,
	}
	_, err := a.Store.UpsertMaintainerIdentityObservation(observation)
	return err
}

// dotProjectSourceCommitSHA prefers the blamed commit (the one the PR/review
// evidence belongs to) over the branch snapshot the file was fetched at.
func dotProjectSourceCommitSHA(prov provenance.LineProvenance, file FileDiscovery) string {
	if sha := strings.TrimSpace(prov.CommitSHA); sha != "" {
		return sha
	}
	return strings.TrimSpace(file.CommitSHA)
}

// dotProjectLineURL pins the permalink to the snapshot commit the line number
// was computed against; a branch-based URL can drift to a different line as
// the branch advances.
func dotProjectLineURL(file FileDiscovery, line int) string {
	blobURL := strings.TrimSpace(file.BlobURL)
	if blobURL == "" || line <= 0 {
		return ""
	}
	if sha := strings.TrimSpace(file.CommitSHA); sha != "" {
		if owner, repo, _, path, ok := provenance.ParseGitHubBlobURL(blobURL); ok {
			return fmt.Sprintf("https://github.com/%s/%s/blob/%s/%s#L%d", owner, repo, sha, path, line)
		}
	}
	return fmt.Sprintf("%s#L%d", blobURL, line)
}

// resolveDotProjectProvenance resolves the commit/PR/review evidence behind
// a project-maintainers.yaml team-membership line. An unresolvable blob URL
// reports ReviewStateUnknown with a nil error, never a negative signal. An
// API error is returned so the caller can skip persisting the empty result.
func (a *AutoMaintainerAdder) resolveDotProjectProvenance(ctx context.Context, project model.Project, file FileDiscovery, branch string, line int) (provenance.LineProvenance, string, error) {
	if a.Provenance == nil || line <= 0 {
		return provenance.LineProvenance{}, provenance.ReviewStateUnknown, nil
	}
	owner, repo, ref, path, ok := provenance.ParseGitHubBlobURL(file.BlobURL)
	if !ok {
		return provenance.LineProvenance{}, provenance.ReviewStateUnknown, nil
	}
	// file.BlobURL is fetched at the pinned commit SHA, so the ref parsed out
	// of it is already a SHA, not a branch - PR disambiguation needs the
	// repo's actual default branch (a PR's base can never equal a bare SHA),
	// passed in separately by the caller.
	if sha := strings.TrimSpace(file.CommitSHA); sha != "" {
		ref = sha
	}
	prov, err := a.Provenance.Resolve(ctx, owner, repo, ref, branch, path, line)
	if err != nil {
		if a.Logger != nil {
			a.Logger.Warnw("failed to resolve dot-project provenance", "error", err, "project_id", project.ID, "owner", owner, "repo", repo, "path", path, "line", line)
		}
		// A lookup that errored (transient API failure, expired run context)
		// is distinct from one that legitimately found nothing: the caller
		// must not persist its empty result over previously stored evidence.
		return provenance.LineProvenance{}, provenance.ReviewStateUnknown, err
	}
	reviewState := prov.ReviewState
	if reviewState == "" {
		reviewState = provenance.ReviewStateUnknown
	}
	return prov, reviewState, nil
}

func (a *AutoMaintainerAdder) logAutoAdd(project model.Project, maintainer *model.Maintainer, record FoundationMaintainerRecord, result *DiscoveryResult, identity *LFXIdentityResult, now time.Time, mode string, teamName string) error {
	projectID := project.ID
	var maintainerID *uint
	var maintainerPath string
	maintainerName := strings.TrimSpace(record.Name)
	maintainerEmail := "EMAIL_MISSING"
	maintainerGitHub := displayGitHub(record, "")
	lfxID := ""
	if identity != nil {
		lfxID = firstCandidateValue(identity.LFID, identity.UserID)
		if value := strings.TrimSpace(identity.Name); value != "" {
			maintainerName = value
		}
		if value := strings.TrimSpace(identity.Email); value != "" {
			maintainerEmail = value
		}
	}
	if maintainer != nil {
		id := maintainer.ID
		maintainerID = &id
		maintainerPath = fmt.Sprintf("/maintainers/%d", maintainer.ID)
		if value := strings.TrimSpace(maintainer.Name); value != "" {
			maintainerName = value
		}
		if value := strings.TrimSpace(maintainer.Email); value != "" {
			maintainerEmail = value
		}
		if value := strings.TrimSpace(maintainer.GitHubAccount); value != "" {
			maintainerGitHub = value
		}
		if value := strings.TrimSpace(maintainer.LFXUserID); value != "" {
			lfxID = value
		}
	}
	if maintainerGitHub == "" {
		maintainerGitHub = displayGitHub(record, "")
	}
	modeLabel := autoAddModeLabel(mode)
	referenceRows := []map[string]any{
		{
			"label": "GitHub profile",
			"type":  "github_profile",
			"url":   githubProfileURL(maintainerGitHub),
		},
		{
			"label": "dot-project maintainers.yaml",
			"type":  "dot_project_maintainers_yaml",
			"url":   fileDiscoveryURL(resultMaintainersFile(result)),
		},
		{
			"label": "foundation project-maintainers.csv",
			"type":  "foundation_csv_line",
			"url":   a.foundationLineURL(record),
			"line":  record.LineNumber,
		},
	}
	if maintainerPath != "" {
		referenceRows = append(referenceRows, map[string]any{
			"label": "maintainer-d profile",
			"type":  "maintainer_profile",
			"url":   maintainerPath,
		})
	}
	metadata := map[string]any{
		"actor":                        a.auditActor(),
		"mode":                         mode,
		"mode_label":                   modeLabel,
		"project_id":                   project.ID,
		"project_name":                 project.Name,
		"github":                       maintainerGitHub,
		"name":                         maintainerName,
		"email":                        maintainerEmail,
		"lfx_id":                       lfxID,
		"source":                       dotProjectAuditSource(teamName),
		"team":                         strings.TrimSpace(teamName),
		"source_url":                   fileDiscoveryURL(resultMaintainersFile(result)),
		"foundation_csv_gate_enabled":  a.CheckFoundationCSV,
		"auto_add_maintainers_enabled": a.AutoAddMaintainers,
		"foundation_csv_project":       record.Project,
		"foundation_csv_name":          record.Name,
		"foundation_csv_company":       record.Company,
		"foundation_csv_line":          record.LineNumber,
		"foundation_csv_line_url":      a.foundationLineURL(record),
		"references":                   referenceRows,
	}
	if maintainerID != nil {
		metadata["maintainer_id"] = *maintainerID
	}
	if a.Foundation != nil {
		metadata["foundation_csv_url"] = a.Foundation.SourceURL
		metadata["foundation_csv_commit_sha"] = a.Foundation.CommitSHA
	}
	if identity != nil && strings.TrimSpace(identity.Confidence) != "" {
		metadata["lfx_lookup_confidence"] = identity.Confidence
		metadata["lfx_lookup_reason"] = identity.Reason
	}
	body, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	event := model.AuditLog{
		ProjectID:    &projectID,
		MaintainerID: maintainerID,
		Action:       "ADD_DOT_PROJECT_MAINTAINER",
		Message:      a.autoAddMessage(maintainerGitHub, maintainerPath, lfxID, record, result, mode),
		Metadata:     string(body),
	}
	_ = now
	logger := a.Logger
	if logger == nil {
		logger = zap.NewNop().Sugar()
	}
	return a.Store.LogAuditEvent(logger, event)
}

func (a *AutoMaintainerAdder) autoAddMessage(githubHandle, maintainerPath, lfxID string, record FoundationMaintainerRecord, result *DiscoveryResult, mode string) string {
	verb := "was"
	if strings.HasPrefix(mode, "would_") {
		verb = "would have been"
	}
	kind := "new maintainer"
	if mode == "linked" || mode == "would_link" {
		kind = "existing maintainer linked"
	}
	emailSource := "Email address was not available from LFX"
	if strings.TrimSpace(lfxID) != "" {
		emailSource = fmt.Sprintf("Email address was found in LFX profile ID %s", lfxID)
	}
	maintainerRef := "maintainer-d profile will be created on write"
	if maintainerPath != "" {
		maintainerRef = maintainerPath
	}
	return fmt.Sprintf(
		"%s %s added to maintainer-d as a %s found in %s corroborated by %s. %s. %s",
		strings.TrimSpace(githubHandle),
		verb,
		kind,
		fileDiscoveryURL(resultMaintainersFile(result)),
		a.foundationLineURL(record),
		emailSource,
		maintainerRef,
	)
}

func (a *AutoMaintainerAdder) auditActor() string {
	if actor := strings.TrimSpace(a.Actor); actor != "" {
		return "dot-project-sync started by " + actor
	}
	return "dot-project-sync"
}

func (a *AutoMaintainerAdder) foundationLineURL(record FoundationMaintainerRecord) string {
	if a == nil || a.Foundation == nil {
		return ""
	}
	return a.Foundation.LineURL(record)
}

func resultMaintainersFile(result *DiscoveryResult) FileDiscovery {
	if result == nil {
		return FileDiscovery{}
	}
	return result.MaintainersFile
}

func fileDiscoveryURL(file FileDiscovery) string {
	if value := strings.TrimSpace(file.BlobURL); value != "" {
		return value
	}
	return strings.TrimSpace(file.RawURL)
}

func githubProfileURL(handle string) string {
	handle = strings.Trim(strings.TrimSpace(handle), "@")
	if handle == "" {
		return ""
	}
	return "https://github.com/" + handle
}

func autoAddModeLabel(mode string) string {
	switch mode {
	case "created":
		return "created new maintainer"
	case "linked":
		return "linked existing maintainer"
	case "would_create":
		return "would create new maintainer"
	case "would_link":
		return "would link existing maintainer"
	default:
		return mode
	}
}

func (a *AutoMaintainerAdder) candidateSummary(project model.Project, record FoundationMaintainerRecord, github string, existing *model.Maintainer, identity *LFXIdentityResult) AutoAddCandidateSummary {
	summary := AutoAddCandidateSummary{
		ProjectID: project.ID,
		Project:   project.Name,
		GitHub:    displayGitHub(record, github),
		Company:   strings.TrimSpace(record.Company),
	}
	if existing != nil {
		summary.LFXID = strings.TrimSpace(existing.LFXUserID)
		summary.Name = strings.TrimSpace(existing.Name)
		summary.Email = strings.TrimSpace(existing.Email)
		if company := strings.TrimSpace(existing.Company.Name); company != "" {
			summary.Company = company
		}
		if observation, err := a.Store.GetLatestMaintainerIdentityObservation("lfx", existing.ID); err == nil && observation != nil {
			applyObservationToCandidate(&summary, observation)
		}
		return summary
	}
	if identity != nil {
		summary.LFXID = firstCandidateValue(identity.LFID, identity.UserID)
		if value := strings.TrimSpace(identity.Name); value != "" {
			summary.Name = value
		} else {
			summary.Name = strings.TrimSpace(record.Name)
		}
		if value := strings.TrimSpace(identity.Company); value != "" {
			summary.Company = value
		}
		if value := strings.TrimSpace(identity.Email); value != "" {
			summary.Email = value
		}
	}
	sourceRef := "github:" + NormalizeGitHubHandle(github)
	if observation, err := a.Store.GetLatestMaintainerIdentityObservationByRef("lfx", project.ID, sourceRef); err == nil && observation != nil {
		applyObservationToCandidate(&summary, observation)
	}
	if summary.Name == "" {
		summary.Name = strings.TrimSpace(record.Name)
	}
	if summary.Company == "" {
		summary.Company = strings.TrimSpace(record.Company)
	}
	if summary.Email == "" {
		summary.Email = "EMAIL_MISSING"
	}
	return summary
}

func applyObservationToCandidate(summary *AutoAddCandidateSummary, observation *model.MaintainerIdentityObservation) {
	if summary == nil || observation == nil {
		return
	}
	if value := firstCandidateValue(observation.LFID, observation.SourceUserID); value != "" {
		summary.LFXID = value
	}
	if value := strings.TrimSpace(observation.Name); value != "" {
		summary.Name = value
	}
	if value := strings.TrimSpace(observation.CompanyName); value != "" {
		summary.Company = value
	}
	if value := strings.TrimSpace(observation.Email); value != "" {
		summary.Email = value
	}
}

func isPlaceholderGitHubHandle(handle string) bool {
	switch NormalizeGitHubHandle(handle) {
	case "github-handle", "github_missing":
		return true
	default:
		return false
	}
}

func isUsableLFXConfidence(confidence string) bool {
	return confidence == "exact" || confidence == "strong"
}

// resolveMaintainerName names a newly discovered maintainer. The GitHub
// profile is tried first: the handle came from a PR-reviewed
// .project/maintainers.yaml entry, so it is trusted, and most maintainers
// have a real name set on GitHub even when the foundation CSV has never
// heard of them. foundationName is used when the profile has no name set,
// or when the lookup itself is unavailable or fails.
func (a *AutoMaintainerAdder) resolveMaintainerName(ctx context.Context, githubHandle, foundationName string) string {
	if a.GitHubProfiles != nil {
		name, err := a.GitHubProfiles.GetMaintainerName(ctx, githubHandle)
		if err != nil {
			if a.Logger != nil {
				a.Logger.Warnw("failed to fetch github profile name", "error", err, "github", githubHandle)
			}
		} else if trimmed := strings.TrimSpace(name); trimmed != "" {
			return trimmed
		}
	}
	return strings.TrimSpace(foundationName)
}

func displayGitHub(record FoundationMaintainerRecord, fallback string) string {
	if github := strings.TrimSpace(record.GitHub); github != "" {
		return github
	}
	return strings.TrimSpace(fallback)
}

func companyName(existing, observed string) string {
	if strings.TrimSpace(existing) != "" {
		return existing
	}
	return strings.TrimSpace(observed)
}

func firstCandidateValue(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func actionFor(created bool) string {
	if created {
		return "created"
	}
	return "linked"
}
