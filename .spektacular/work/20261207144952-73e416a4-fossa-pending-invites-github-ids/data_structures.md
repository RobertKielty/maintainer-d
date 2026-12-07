No new stored data and no schema change. The contracts introduced or changed are:

- **Ineligible-maintainer summary (BFF → web, changed).** Each entry already carries ID, name, GitHub handle, email, reason and teams. It gains two booleans, `missingEmail` and `onManagedTeam`, set by the classifier that already decides the reasons. The copy list for the "NOT ELIGIBLE FOR INVITES" table is the entries where both are true and a handle is present.
  ```
  IneligibleSummary { ...existing; missingEmail: bool; onManagedTeam: bool }
  ```
- **GitHub identity card props (new, front end).** Role: show one person by GitHub identity.
  ```
  GitHubIdentityCard { maintainerId?: number; name: string; handle?: string; }
  ```
  Photo is derived from the handle; with no handle or a failed photo, initials from the name are shown. The `@handle` links to their maintainer-d record when `maintainerId` is present; a separate small GitHub icon links to their GitHub page, derived from the handle.
- **Copy-handles helper (new, front end).**
  ```
  handlesToClipboardText(people: { handle?: string }[]): string   // "@a @b", no-handle entries omitted
  ```
- **Copy button props (new, front end).**
  ```
  CopyHandlesButton { text: string; label: string; emptyHint: string }  // disabled when text is empty
  ```
- **Pending-invitation row (unchanged).** The page resolves each invitation to its maintainer from data it already loads; no API change.
