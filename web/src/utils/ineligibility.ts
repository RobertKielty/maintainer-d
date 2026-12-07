export const RECHECK_AFTER_MS = 10 * 60 * 1000;
// The FOSSA poller re-sends an invitation that has not been accepted after 48 hours.
export const RESEND_AFTER_MS = 48 * 60 * 60 * 1000;

export type IneligibilityInput = {
  onManagedTeam: boolean;
  missingEmail: boolean;
  github?: string | null;
  lastSyncAt?: string | null;
};

export type IneligibilityReason = {
  text: string;
  // true when the reason is the no-email reason of a maintainer on a managed team,
  // the one that carries the last LFX sync time and may offer a re-check.
  noEmailOnManagedTeam: boolean;
};

const validTime = (value?: string | null) => Boolean(value) && !Number.isNaN(new Date(value as string).getTime());

const githubMissing = (github?: string | null) => {
  const bare = (github ?? "").trim();
  return bare === "" || bare.toUpperCase() === "GITHUB_MISSING";
};

// ineligibilityReason words why a maintainer cannot be invited. Precedence:
// not on a managed team; then no email (on a managed team); then no GitHub
// handle. The no-email wording says no email was found and when the project's
// last LFX sync ran; it never claims LFX was searched and held nothing.
export function ineligibilityReason(input: IneligibilityInput, formatTime: (iso: string) => string): IneligibilityReason {
  if (!input.onManagedTeam) {
    return { text: "Not on a managed team", noEmailOnManagedTeam: false };
  }
  const parts: string[] = [];
  let noEmail = false;
  if (input.missingEmail) {
    noEmail = true;
    parts.push(
      validTime(input.lastSyncAt)
        ? `No email found for this maintainer. Last LFX sync ${formatTime(input.lastSyncAt as string)}.`
        : "No email found for this maintainer. No sync has been run from LFX for this project."
    );
  }
  if (githubMissing(input.github)) {
    parts.push("Missing GitHub handle");
  }
  return { text: parts.join(" "), noEmailOnManagedTeam: noEmail };
}

// canOfferRecheck: only staff, with no sync already running, and only when the
// project's last LFX sync was more than 10 minutes ago or has never run.
export function canOfferRecheck(args: {
  isStaff: boolean;
  syncRunning: boolean;
  lastSyncAt?: string | null;
  now: Date;
}): boolean {
  if (!args.isStaff || args.syncRunning) {
    return false;
  }
  if (!validTime(args.lastSyncAt)) {
    return true;
  }
  return args.now.getTime() - new Date(args.lastSyncAt as string).getTime() > RECHECK_AFTER_MS;
}

// resendTime is when FOSSA's invitation, sent at sentAt, will be re-sent if not accepted.
export function resendTime(sentAt?: string | null): string | null {
  if (!validTime(sentAt)) {
    return null;
  }
  return new Date(new Date(sentAt as string).getTime() + RESEND_AFTER_MS).toISOString();
}
