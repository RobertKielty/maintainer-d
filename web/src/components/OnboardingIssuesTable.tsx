"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import styles from "./OnboardingIssuesTable.module.css";

const maturityOptions = ["Sandbox", "Incubating", "Graduated", "Archived"] as const;
type Maturity = (typeof maturityOptions)[number];

type OnboardingIssue = {
  number: number;
  title: string;
  url: string;
  projectName?: string;
  dotProjectChecklist?: "ticked" | "unticked" | "missing";
  githubOrg?: string;
  orgSource?: string;
  dotProjectRepoUrl?: string;
  maintainersFileUrl?: string;
  lookupNote?: string;
};

type OnboardingIssuesTableProps = {
  apiBaseUrl: string;
  onCreated?: (projectId: number) => void;
};

const checklistText: Record<string, string> = {
  ticked: "Checklist item ticked.",
  unticked: "Checklist item not ticked.",
  missing: "No .project item on the checklist.",
};

const onboardingPrefix = /^\s*\[PROJECT ONBOARDING\]\s*/i;

// The table heading carries the "[PROJECT ONBOARDING] issue for" prefix, so each
// row shows only the project name.
const issueSubject = (issue: OnboardingIssue) =>
  (issue.projectName || issue.title.replace(onboardingPrefix, "")).trim();

const shortUrl = (raw: string) => raw.replace(/^https:\/\/github\.com\//, "");

function StatusIcon({ found }: { found: boolean }) {
  return (
    <svg
      className={found ? styles.iconFound : styles.iconMissing}
      viewBox="0 0 16 16"
      width="16"
      height="16"
      role="img"
      aria-label={found ? "Found" : "Not found"}
    >
      {found ? (
        <path
          d="M3 8.5l3.2 3.2L13 4.8"
          fill="none"
          stroke="currentColor"
          strokeWidth="2.2"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      ) : (
        <path
          d="M4 4l8 8M12 4l-8 8"
          fill="none"
          stroke="currentColor"
          strokeWidth="2.2"
          strokeLinecap="round"
        />
      )}
    </svg>
  );
}

function SearchFootnote({ query }: { query: string }) {
  if (!query) {
    return null;
  }
  const href = `https://github.com/search?type=issues&q=${encodeURIComponent(query)}`;
  return (
    <p className={styles.footnote}>
      Issues come from this GitHub search:{" "}
      <a href={href} target="_blank" rel="noreferrer">
        <code>{query}</code>
      </a>
      . Issues that already have a project in maintainer-d are left out.
    </p>
  );
}

function ProjectListFootnote() {
  return (
    <p className={styles.footnote}>
      Each project&apos;s <code>.project</code> repo is looked up under the org CNCF staff record for it in{" "}
      <a
        href="https://github.com/cncf/maintainer-manager/blob/main/maintainers/projects.csv"
        target="_blank"
        rel="noreferrer"
      >
        <code>maintainers/projects.csv</code>
      </a>
      . A project that is not listed there yet waits until it is.
    </p>
  );
}

export default function OnboardingIssuesTable({
  apiBaseUrl,
  onCreated,
}: OnboardingIssuesTableProps) {
  const [issues, setIssues] = useState<OnboardingIssue[]>([]);
  const [searchQuery, setSearchQuery] = useState("");
  const [status, setStatus] = useState<"loading" | "ready">("loading");
  const [loadError, setLoadError] = useState<string | null>(null);
  const [filter, setFilter] = useState("");
  const [maturities, setMaturities] = useState<Record<number, Maturity>>({});
  const [addingNumber, setAddingNumber] = useState<number | null>(null);
  const [addError, setAddError] = useState<{ number: number; message: string } | null>(null);

  const loadIssues = useCallback(
    async (signal?: AbortSignal, attempt = 0) => {
      setStatus("loading");
      setLoadError(null);
      try {
        const response = await fetch(`${apiBaseUrl}/onboarding/issues`, {
          credentials: "include",
          signal,
        });
        if (response.status === 401 && attempt < 2) {
          await new Promise((resolve) => setTimeout(resolve, 300));
          await loadIssues(signal, attempt + 1);
          return;
        }
        if (!response.ok) {
          const text = await response.text();
          throw new Error(text || `unexpected status ${response.status}`);
        }
        const data = (await response.json()) as {
          issues?: OnboardingIssue[];
          searchQuery?: string;
        };
        setSearchQuery(data.searchQuery || "");
        const next = [...(data.issues || [])].sort((a, b) => b.number - a.number);
        setIssues(next);
        setStatus("ready");
      } catch (err) {
        if ((err as Error).name === "AbortError") {
          return;
        }
        setStatus("ready");
        setLoadError((err as Error).message || "Unable to load onboarding issues.");
      }
    },
    [apiBaseUrl]
  );

  useEffect(() => {
    const controller = new AbortController();
    void loadIssues(controller.signal);
    return () => controller.abort();
  }, [loadIssues]);

  const visibleIssues = useMemo(() => {
    const query = filter.trim().toLowerCase().replace(/^#/, "");
    if (!query) {
      return issues;
    }
    return issues.filter(
      (issue) =>
        String(issue.number).includes(query) ||
        issue.title.toLowerCase().includes(query) ||
        issueSubject(issue).toLowerCase().includes(query)
    );
  }, [issues, filter]);

  const handleAdd = async (issue: OnboardingIssue) => {
    if (!issue.maintainersFileUrl) {
      return;
    }
    setAddError(null);
    setAddingNumber(issue.number);
    try {
      const response = await fetch(`${apiBaseUrl}/projects`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify({
          onboardingIssue: issue.url,
          projectName: issue.projectName || undefined,
          githubOrg: issue.githubOrg || undefined,
          dotProjectMaintainerRef: issue.maintainersFileUrl,
          maturity: maturities[issue.number] || "Sandbox",
        }),
      });
      if (!response.ok) {
        const text = await response.text();
        throw new Error(text || "Failed to add project.");
      }
      const data = (await response.json()) as { id?: number };
      if (onCreated && typeof data.id === "number") {
        onCreated(data.id);
      } else {
        await loadIssues();
      }
    } catch (err) {
      setAddError({
        number: issue.number,
        message: (err as Error).message || "Failed to add project.",
      });
    } finally {
      setAddingNumber(null);
    }
  };

  if (status === "ready" && !loadError && issues.length === 0) {
    return (
      <div className={styles.panel}>
        <p className={styles.helper}>
          Every open cncf/sandbox issue labelled{" "}
          <a
            href="https://github.com/cncf/sandbox/issues?q=state%3Aopen%20label%3A%22project%20onboarding%22"
            target="_blank"
            rel="noreferrer"
          >
            project onboarding
          </a>{" "}
          already has a project in maintainer-d.
        </p>
        <SearchFootnote query={searchQuery} />
      </div>
    );
  }

  return (
    <div className={styles.panel}>
      <div className={styles.toolbar}>
        <input
          className={styles.filter}
          type="search"
          value={filter}
          onChange={(event) => setFilter(event.target.value)}
          placeholder="Filter by issue number or title"
          aria-label="Filter onboarding issues"
        />
        <span className={styles.count}>
          {status === "loading"
            ? "Loading onboarding issues…"
            : `${visibleIssues.length} of ${issues.length} issues`}
        </span>
        <button
          className={styles.refreshButton}
          type="button"
          onClick={() => void loadIssues()}
          disabled={status === "loading"}
        >
          Refresh
        </button>
      </div>
      {loadError ? <div className={styles.error}>{loadError}</div> : null}
      <div className={styles.tableWrap}>
        <table className={styles.table}>
          <thead>
            <tr>
              <th>Issue #</th>
              <th>[PROJECT ONBOARDING] issue for</th>
              <th>.project</th>
              <th>maintainers.yaml</th>
              <th>Maturity</th>
              <th aria-label="Actions" />
            </tr>
          </thead>
          <tbody>
            {visibleIssues.map((issue) => {
              const hasRepo = Boolean(issue.dotProjectRepoUrl);
              const hasFile = Boolean(issue.maintainersFileUrl);
              const adding = addingNumber === issue.number;
              return (
                <tr key={issue.number} data-testid={`issue-row-${issue.number}`}>
                  <td>
                    <a href={issue.url} target="_blank" rel="noreferrer">
                      #{issue.number}
                    </a>
                  </td>
                  <td className={styles.titleCell}>{issueSubject(issue)}</td>
                  <td className={styles.statusCell}>
                    <span
                      className={styles.statusLine}
                      title={
                        hasRepo
                          ? checklistText[issue.dotProjectChecklist || "missing"]
                          : `${issue.lookupNote || "No .project repo found."} ${
                              checklistText[issue.dotProjectChecklist || "missing"]
                            }`
                      }
                    >
                      <StatusIcon found={hasRepo} />
                      {hasRepo ? (
                        <>
                          <a href={issue.dotProjectRepoUrl} target="_blank" rel="noreferrer">
                            {shortUrl(issue.dotProjectRepoUrl as string)}
                          </a>
                          {issue.orgSource ? (
                            <span className={styles.source}>{issue.orgSource}</span>
                          ) : null}
                        </>
                      ) : issue.githubOrg ? (
                        <>
                          <a
                            href={`https://github.com/${issue.githubOrg}`}
                            target="_blank"
                            rel="noreferrer"
                          >
                            {issue.githubOrg}
                          </a>
                          {issue.lookupNote ? (
                            <span className={styles.muted}>{issue.lookupNote}</span>
                          ) : null}
                        </>
                      ) : (
                        <span className={styles.muted}>
                          {issue.lookupNote || "Not in the CNCF project list yet"}
                        </span>
                      )}
                    </span>
                  </td>
                  <td className={styles.statusCell}>
                    <span
                      className={styles.statusLine}
                      title={hasFile ? undefined : hasRepo ? undefined : "Needs the .project repo first."}
                    >
                      <StatusIcon found={hasFile} />
                      {hasFile ? (
                        <a href={issue.maintainersFileUrl} target="_blank" rel="noreferrer">
                          maintainers.yaml
                        </a>
                      ) : (
                        <span className={styles.muted}>
                          {hasRepo ? issue.lookupNote || "No maintainers.yaml yet" : "Not found"}
                        </span>
                      )}
                    </span>
                  </td>
                  <td>
                    <select
                      className={styles.maturity}
                      value={maturities[issue.number] || "Sandbox"}
                      onChange={(event) =>
                        setMaturities((current) => ({
                          ...current,
                          [issue.number]: event.target.value as Maturity,
                        }))
                      }
                      aria-label={`Maturity for issue ${issue.number}`}
                    >
                      {maturityOptions.map((option) => (
                        <option key={option} value={option}>
                          {option}
                        </option>
                      ))}
                    </select>
                  </td>
                  <td className={styles.actionCell}>
                    <button
                      className={styles.addButton}
                      type="button"
                      onClick={() => void handleAdd(issue)}
                      disabled={!hasFile || adding || addingNumber !== null}
                      title={
                        hasFile
                          ? "Add this project to maintainer-d"
                          : "Available once the .project repo has a maintainers.yaml"
                      }
                    >
                      {adding ? "Adding…" : "Add Project"}
                    </button>
                    {addError && addError.number === issue.number ? (
                      <div className={styles.rowError}>{addError.message}</div>
                    ) : null}
                  </td>
                </tr>
              );
            })}
            {status === "ready" && visibleIssues.length === 0 && issues.length > 0 ? (
              <tr>
                <td colSpan={6} className={styles.emptyRow}>
                  No onboarding issues match the filter.
                </td>
              </tr>
            ) : null}
          </tbody>
        </table>
      </div>
      <SearchFootnote query={searchQuery} />
      <ProjectListFootnote />
    </div>
  );
}
