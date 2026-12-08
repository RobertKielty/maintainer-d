"use client";

import { useEffect, useState } from "react";
import styles from "./ProjectOnboardingIssue.module.css";

type OnboardingIssueStatus = {
  url: string;
  number: number;
  title: string;
  state: "open" | "closed" | string;
  comments: number;
  lastCommentUrl?: string;
  lastCommentAt?: string;
};

type ProjectOnboardingIssueProps = {
  apiBaseUrl: string;
  projectId: number;
  // The issue URL recorded on the project; shown as a plain link while the
  // status loads and if GitHub cannot be reached.
  issueUrl: string;
};

const relativeTime = (iso?: string): string => {
  if (!iso) {
    return "";
  }
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) {
    return "";
  }
  const seconds = Math.round((then - Date.now()) / 1000);
  const formatter = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
  const units: Array<[Intl.RelativeTimeFormatUnit, number]> = [
    ["year", 31536000],
    ["month", 2592000],
    ["day", 86400],
    ["hour", 3600],
    ["minute", 60],
  ];
  for (const [unit, size] of units) {
    if (Math.abs(seconds) >= size) {
      return formatter.format(Math.round(seconds / size), unit);
    }
  }
  return "just now";
};

const issueNumberFromUrl = (url: string): string => {
  const match = url.match(/\/issues\/(\d+)/);
  return match ? `#${match[1]}` : "";
};

function StateIcon({ state }: { state: string }) {
  const closed = state === "closed";
  return (
    <svg
      className={closed ? styles.iconClosed : styles.iconOpen}
      viewBox="0 0 16 16"
      width="18"
      height="18"
      role="img"
      aria-label={closed ? "Closed" : "Open"}
    >
      <circle cx="8" cy="8" r="6.5" fill="none" stroke="currentColor" strokeWidth="1.8" />
      {closed ? (
        <path
          d="M5.2 8.3l2 2 3.6-4"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.8"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      ) : (
        <circle cx="8" cy="8" r="2" fill="currentColor" />
      )}
    </svg>
  );
}

export default function ProjectOnboardingIssue({
  apiBaseUrl,
  projectId,
  issueUrl,
}: ProjectOnboardingIssueProps) {
  const [status, setStatus] = useState<OnboardingIssueStatus | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    setStatus(null);
    setFailed(false);
    const load = async () => {
      try {
        const response = await fetch(`${apiBaseUrl}/projects/${projectId}/onboarding-issue`, {
          credentials: "include",
          signal: controller.signal,
        });
        if (response.status === 204) {
          return;
        }
        if (!response.ok) {
          throw new Error(`unexpected status ${response.status}`);
        }
        setStatus((await response.json()) as OnboardingIssueStatus);
      } catch (err) {
        if ((err as Error).name !== "AbortError") {
          setFailed(true);
        }
      }
    };
    void load();
    return () => controller.abort();
  }, [apiBaseUrl, projectId]);

  const href = status?.url || issueUrl;
  const number = status ? `#${status.number}` : issueNumberFromUrl(issueUrl);
  const linkText = status
    ? `${number} ${status.title}`.trim()
    : `${number || "Onboarding issue"}`;
  const isClosed = status?.state === "closed";
  const lastComment = relativeTime(status?.lastCommentAt);

  return (
    <div className={styles.bar} data-testid="onboarding-issue">
      <span className={styles.label}>Onboarding issue</span>
      {status ? <StateIcon state={status.state} /> : null}
      <a className={styles.title} href={href} target="_blank" rel="noreferrer">
        {linkText}
      </a>
      {status ? (
        <span className={`${styles.state} ${isClosed ? styles.stateClosed : styles.stateOpen}`}>
          {isClosed ? "Closed" : "Open"}
        </span>
      ) : failed ? (
        <span className={styles.muted}>Status unavailable</span>
      ) : (
        <span className={styles.muted}>Checking status…</span>
      )}
      {status ? (
        status.lastCommentUrl ? (
          <a
            className={styles.comment}
            href={status.lastCommentUrl}
            target="_blank"
            rel="noreferrer"
            title={status.lastCommentAt ? new Date(status.lastCommentAt).toLocaleString() : undefined}
          >
            Last comment{lastComment ? ` ${lastComment}` : ""}
          </a>
        ) : (
          <span className={styles.muted}>No comments yet</span>
        )
      ) : null}
    </div>
  );
}
