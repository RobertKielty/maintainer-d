---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
amendments:
    - at: "2026-12-07T18:31:31Z"
      sections: [Requirements, Acceptance Criteria]
      hash: sha256:f32da970e0d7beec1fc3f9c0e79d72db89a69045a4ba29701b654d1f78b82d42
    - at: "2026-12-07T18:35:47Z"
      sections: [Requirements, Acceptance Criteria]
      hash: sha256:44778340d0ee9ace287bff4708b75c2aa7fa680d5d2f6fbb638af14f08adc1ef
    - at: "2026-12-07T18:38:16Z"
      sections: [Acceptance Criteria]
      hash: sha256:f0a887dc92b646773474cbb6ab13bf15968ca3c3424592dacc4c7096813a79a6
---

# Feature: 20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns

## Overview

Make the FOSSA section of a project page consistent and easier to act on. Every table that lists maintainers starts with the same Maintainer Identity Card (photo, name linking to their maintainer-d record, @GitHub ID linking to their GitHub page), the headings say what each column means, and the "not eligible" table explains exactly why someone can't be invited. When a maintainer on a managed team has no email, staff can see when the project's LFX sync last ran and re-run it from the same place. This helps staff onboarding maintainers to FOSSA read each table at a glance and tell the right people what they need to fix.

## Requirements

- [x] **Maintainer Identity Card**
  Wherever a maintainer is shown in the FOSSA section, the same Maintainer Identity Card is used: photo (initials when there is none), real name, and @GitHub ID. The name links to that maintainer's record in maintainer-d. The @GitHub ID links to their GitHub page, opening in a new tab. There is no separate GitHub icon.
- [x] **Card first in every maintainer table**
  Every table in the FOSSA section that lists maintainers shows the card as its first column (after the selection checkbox on the table of maintainers eligible for invitation). The repositories-imported table lists no maintainers and is not affected.
- [x] **FOSSA team table columns**
  The CNCF FOSSA TEAM table has the columns MAINTAINER, CNCF PROJECT TEAM, FOSSA EMAIL and FOSSA ROLE, in that order. The maintainer-d match column is gone. CNCF PROJECT TEAM lists the project teams the person is on, with the text "(managed: false)" after any team that is explicitly not managed and nothing after a managed team. A team member who is not a maintainer in maintainer-d still appears, with a card that has no links and a short note saying they are not in maintainer-d.
- [x] **Invitations table renamed and re-columned**
  The table formerly titled PENDING INVITATIONS is titled FOSSA INVITATIONS SENT AND PENDING. Its columns are MAINTAINER, CNCF PROJECT TEAM, SENT INVITE TO (the email the invitation went to), SENT ON, STATUS, the time FOSSA will re-send an invitation that has not been accepted, LAST CHECKED and ERROR. The Remove button stays in the ERROR column.
- [ ] **Status still shows accepted-but-not-yet-on-team**
  An invitation that has been accepted but whose person has not yet been added to the FOSSA team stays in the table, and its status says so, including when adding them is pending or has failed.
- [x] **Correct re-send time**
  The time shown for when an unaccepted invitation will be re-sent matches the real rule (48 hours after it was sent), not the 72 hours shown today.
- [x] **Eligible-invitation table columns**
  The table of active maintainers eligible for invitation has the columns (after the selection checkbox) MAINTAINER, CNCF PROJECT TEAM, CNCF REGISTERED EMAIL, INVITATION PENDING, SENT ON, LAST CHECKED and ERROR. Its title and its selecting and sending behaviour are unchanged.
- [x] **Not-eligible table columns**
  The NOT ELIGIBLE FOR INVITES table has the columns MAINTAINER, PROJECT TEAM and REASON FOR INELIGIBILITY. PROJECT TEAM lists every team the person is a member of, with "(managed: false)" after any team that is explicitly not managed and nothing after a managed team.
- [x] **Reasons for ineligibility**
  A maintainer who is not on a managed team is shown with the reason "not on a managed team". A maintainer who is on a managed team but whose record has no email is shown with a reason saying no email was found for them, with the time of the last LFX sync for the project. A maintainer on a managed team with an email but no GitHub handle keeps the existing reason "Missing GitHub handle".
- [x] **Re-check from the no-email reason**
  When a maintainer on a managed team has no email and the project's last LFX sync was more than 10 minutes ago, or has never been run, only staff can start a new LFX sync for the project from that row's reason. The button is not offered if a sync ran within the last 10 minutes or one is already running. After a sync finishes, the table shows the updated state.
- [x] **Copy buttons keep working**
  The two copy-handles buttons added earlier keep working and copy the same handles as before. They now sit in the MAINTAINER column heading.

## Constraints

- The change must be front-end only. No back-end, API, database or deployment change is part of this work. If a back-end change looks worthwhile, it must be pitched to the user, with its extra effort and benefit, and approved before any of it is done.
- Every changed screen element must work in both light and dark themes (repository rule for web UI changes).
- The reason shown for a missing email must not claim more than the system knows: it may say no email was found for the person and when the project's last LFX sync ran, not that LFX was searched and had nothing.
- The last-sync time shown must be the project's own most recent sync (project creation or the LFX SYNC button), and must not include the hourly all-project job.
- The re-check button must be for staff only, and only one sync per project may run at a time, as for the existing LFX SYNC button.
- Eligibility, invitation sending and the invitation poller must not change.
- The existing copy-handles buttons must keep working.

## Acceptance Criteria

- [x] **Card appears and links correctly**
  In every maintainer table of the FOSSA section, the first column shows the photo or initials, the name and the @GitHub ID. Clicking the name opens that maintainer's maintainer-d page; clicking the @GitHub ID opens that person's GitHub page in a new tab. No separate GitHub icon is shown.
- [x] **Card first, everywhere it applies**
  On the project's FOSSA section, the CNCF FOSSA TEAM, eligible-invitation, invitations and NOT ELIGIBLE FOR INVITES tables each start with the MAINTAINER column (after the checkbox on the eligible table). The repositories-imported table is unchanged.
- [x] **FOSSA team headings**
  The CNCF FOSSA TEAM table's column headings read exactly MAINTAINER, CNCF PROJECT TEAM, FOSSA EMAIL, FOSSA ROLE, and no maintainer-d match column appears. For a team member who is not in maintainer-d, the row shows a card with no links and a note that they are not in maintainer-d.
- [x] **Managed team shown**
  For a maintainer in the invitations table and the eligible table, the CNCF PROJECT TEAM cell lists only the managed teams through which they are entitled to be onboarded. In the FOSSA team table it lists the person's teams, with "(managed: false)" after any team that is explicitly not managed and nothing after a managed team.
- [x] **Invitations table headings and Remove**
  The table is titled FOSSA INVITATIONS SENT AND PENDING, its headings include MAINTAINER, CNCF PROJECT TEAM, SENT INVITE TO, SENT ON, LAST CHECKED and ERROR, and the Remove button still removes an invitation.
- [ ] **Accepted-but-not-on-team still listed**
  An invitation that has been accepted but whose person is not yet on the FOSSA team appears in the table with a status saying so, including when adding them is pending or has failed; once the person is on the team the invitation no longer appears.
- [x] **Re-send time is 48 hours**
  For an invitation sent at time T, the re-send time shown is T plus 48 hours.
- [x] **Eligible table headings**
  The eligible table's headings read, after the checkbox, MAINTAINER, CNCF PROJECT TEAM, CNCF REGISTERED EMAIL, INVITATION PENDING, SENT ON, LAST CHECKED and ERROR, and selecting maintainers and sending invitations works as before.
- [x] **Not-eligible team list**
  In the NOT ELIGIBLE FOR INVITES table, a maintainer on a managed team "maintainers" and an un-managed team "emeritus" shows "maintainers, emeritus (managed: false)". Headings read MAINTAINER, PROJECT TEAM, REASON FOR INELIGIBILITY.
- [x] **Not-eligible reasons**
  A maintainer only on an un-managed team shows "not on a managed team". A managed-team maintainer with no email shows a reason saying no email was found, with the last-sync time when one exists, or that no sync has been run when none exists. A managed-team maintainer with an email but no GitHub handle still shows "Missing GitHub handle".
- [x] **Re-check button offered at the right times**
  When the last sync is more than 10 minutes old, or none has run, a staff user sees a button on the no-email reason; with a sync inside the last 10 minutes, or while one is running, no button is offered; a non-staff user never sees it. Clicking the button starts a sync, and when it finishes the page shows the new last-sync time.
- [x] **Both themes**
  In light and in dark theme, text, links, the note, the button and the headings have the same contrast as the rest of the page in that theme, and nothing is clipped.
- [ ] **Existing behaviour intact**
  The same maintainers are eligible and ineligible as before, invitations still go out as before, and both copy buttons still copy the same handles as before.

## Technical Approach

- Prefer a front-end-only change, as the constraints require. Everything needed (each team's managed flag, each person's teams, the project's last LFX sync time, and the action that starts a sync) is expected to be available to the project page already; the plan should confirm this.
- Rename the existing GitHub identity card rather than creating a second one, and use it in every maintainer table.
- Reuse the existing LFX SYNC action for the re-check button instead of adding a new sync path.
- The hourly all-project job is left out of the last-sync time because it does not copy emails onto maintainer records and records no per-project time.

## Success Metrics

- All four maintainer tables share the same first-column Maintainer Identity Card, so staff can reach any listed maintainer's record or GitHub page in one click from the first column.
- For a managed-team maintainer with no email, staff can see when the project's LFX sync last ran and re-run it from the row, without leaving the page.

## Non-Goals

- Recording a last-sync time for each maintainer, or counting the hourly all-project job, so that the time shown is more precise than the project's own last sync.
- Fixing the "ELIGABLE" spelling in the eligible table's title.
- Posting to the onboarding issue automatically.

## Amendments

- **2026-12-07: Requirements, Acceptance Criteria** (interactive plan review)
  User asked (2026-12-07) for the explicit text managed:false instead of a dash when a person has no managed team
- **2026-12-07: Requirements, Acceptance Criteria** (interactive plan review)
  User decided (2026-12-07) that team lists show every team with (managed: false) after teams explicitly not managed, replacing managed-only team columns, the managed/un-managed tags and the managed:false text
- **2026-12-07: Acceptance Criteria** (interactive plan review)
  User decided (2026-12-07) that the invitations and eligible tables list only the managed teams that entitle a person to be onboarded; the FOSSA team and not-eligible tables list all teams with (managed: false) on teams explicitly not managed
