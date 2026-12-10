"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import AppShell from "@/components/AppShell";
import styles from "./page.module.css";

type UncountedRepo = {
  title: string;
  url?: string;
  reason: string;
};

type StatsRow = {
  projectId: number;
  project: string;
  issueUrl: string;
  service: string;
  teamName: string;
  teamUrl: string;
  usersAccepted: number;
  usersSent: number;
  usersPercent: number | null;
  teamMembers: number | null;
  scanned: number | null;
  notAdded: number | null;
  percentScanned: number | null;
  nothingToAdd: boolean;
  comparisonReason?: string;
  uncounted?: UncountedRepo[];
  readAt: string | null;
  ageSeconds: number | null;
  stale: boolean;
  refreshing: boolean;
  readFailed: boolean;
  readFailure?: string;
};

type StatsResponse = {
  rows: StatsRow[];
  issuesAvailable: boolean;
  issuesReason?: string;
  refreshing: boolean;
  lastReadAt: string | null;
};

type SortKey =
  | "project"
  | "service"
  | "team"
  | "users"
  | "scanned"
  | "notAdded"
  | "percentScanned";

// The hints say what each figure means: this page tracks onboarding (adding users
// and repositories to a service), not the scanning itself or its results.
const columns: Array<{ key: SortKey; label: string; hint: string }> = [
  { key: "project", label: "PROJECT", hint: "The project, as named in its onboarding issue." },
  { key: "service", label: "SERVICE", hint: "The scanning service the project is being onboarded onto." },
  { key: "team", label: "TEAM", hint: "The project's team (or organisation) on the service." },
  {
    key: "users",
    label: "REGISTERED USERS",
    hint: "Members of the team on the service, however they joined. Below: the invited maintainers who accepted and joined, out of all invitations maintainer-d sent.",
  },
  {
    key: "scanned",
    label: "REPOS IMPORTED",
    hint: "The project's repositories imported into the service so that they are scanned. Imported projects that are not counted (not in the org, archived, not on GitHub, or imported twice) are listed below the figure. This is onboarding progress, not scan results.",
  },
  {
    key: "notAdded",
    label: "REPOS NOT IMPORTED",
    hint: "The project's repositories that have not yet been imported into the service.",
  },
  {
    key: "percentScanned",
    label: "% IMPORTED",
    hint: "The share of the project's repositories imported into the service so that they are scanned. This is onboarding progress, not scan results.",
  },
];

const POLL_MS = 2500;

const sortValue = (row: StatsRow, key: SortKey): string | number | null => {
  switch (key) {
    case "project":
      return row.project.toLowerCase();
    case "service":
      return row.service.toLowerCase();
    case "team":
      return row.teamName.toLowerCase();
    case "users":
      return row.teamMembers;
    case "scanned":
      return row.scanned;
    case "notAdded":
      return row.notAdded;
    case "percentScanned":
      return row.percentScanned;
  }
};

// Rows with no value sort after the others in both directions; ties are in
// project-name order whatever the sort.
const compareRows = (a: StatsRow, b: StatsRow, key: SortKey, direction: 1 | -1) => {
  const left = sortValue(a, key);
  const right = sortValue(b, key);
  if (left === null && right !== null) return 1;
  if (right === null && left !== null) return -1;
  if (left !== null && right !== null && left !== right) {
    return (left < right ? -1 : 1) * direction;
  }
  return a.project.toLowerCase().localeCompare(b.project.toLowerCase());
};

const formatAge = (seconds: number | null | undefined): string => {
  if (seconds === null || seconds === undefined) return "";
  if (seconds < 60) return "just now";
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes} min ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 48) return `${hours} h ago`;
  return `${Math.floor(hours / 24)} d ago`;
};

function Spinner({ label }: { label: string }) {
  return <span className={styles.spinner} role="status" aria-label={label} data-testid="row-spinner" />;
}

function ReadingStatus({ row }: { row: StatsRow }) {
  if (row.refreshing) {
    return (
      <span className={styles.readingStatus}>
        <Spinner label={`Reading ${row.service} for ${row.project}`} />
        <span className={styles.muted}>reading…</span>
      </span>
    );
  }
  if (row.readFailed) {
    return (
      <span className={`${styles.readingStatus} ${styles.warn}`} data-testid="read-failed" title={row.readFailure}>
        latest read failed
        {row.ageSeconds !== null ? ` · showing ${formatAge(row.ageSeconds)}` : ""}
      </span>
    );
  }
  if (row.stale) {
    return (
      <span className={`${styles.readingStatus} ${styles.warn}`} data-testid="out-of-date">
        out of date · {formatAge(row.ageSeconds)}
      </span>
    );
  }
  return null;
}

// UncountedNote lists the imported projects the figure leaves out, so the
// figure plus the note matches the team's project total on the service.
function UncountedNote({ row }: { row: StatsRow }) {
  const uncounted = row.uncounted ?? [];
  if (row.scanned === null || uncounted.length === 0) return null;
  return (
    <details className={styles.uncounted} data-testid="uncounted">
      <summary>+{uncounted.length} not counted</summary>
      <ul>
        {uncounted.map((entry) => (
          <li key={`${entry.title}-${entry.reason}`}>
            {entry.url ? (
              <a href={entry.url} target="_blank" rel="noreferrer">
                {entry.title}
              </a>
            ) : (
              entry.title
            )}{" "}
            <span className={styles.muted}>({entry.reason})</span>
          </li>
        ))}
      </ul>
    </details>
  );
}

export default function ScannerStatsPage() {
  const bffBaseUrl = useMemo(() => {
    const raw = process.env.NEXT_PUBLIC_BFF_BASE_URL || "/api";
    return raw.replace(/\/+$/, "");
  }, []);
  const apiBaseUrl = useMemo(() => {
    if (bffBaseUrl === "") return "/api";
    return bffBaseUrl.endsWith("/api") ? bffBaseUrl : `${bffBaseUrl}/api`;
  }, [bffBaseUrl]);

  const [data, setData] = useState<StatsResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [forbidden, setForbidden] = useState(false);
  const [filter, setFilter] = useState("");
  const [service, setService] = useState("all");
  const [sortKey, setSortKey] = useState<SortKey>("percentScanned");
  const [direction, setDirection] = useState<1 | -1>(1);
  const [now, setNow] = useState(() => Date.now());

  const load = useCallback(
    async (refresh: boolean, signal?: AbortSignal, attempt = 0) => {
      try {
        const response = await fetch(
          `${apiBaseUrl}/scanning/onboarding-stats${refresh ? "/refresh" : ""}`,
          { method: refresh ? "POST" : "GET", credentials: "include", signal }
        );
        if (response.status === 401 && attempt < 2) {
          await new Promise((resolve) => setTimeout(resolve, 300));
          return load(refresh, signal, attempt + 1);
        }
        if (response.status === 403) {
          setForbidden(true);
          return;
        }
        if (!response.ok) {
          throw new Error(`unexpected status ${response.status}`);
        }
        setData((await response.json()) as StatsResponse);
        setError(null);
        setNow(Date.now());
      } catch (err) {
        if ((err as Error).name !== "AbortError") {
          setError((err as Error).message || "Unable to load the stats.");
        }
      }
    },
    [apiBaseUrl]
  );

  useEffect(() => {
    const controller = new AbortController();
    void load(false, controller.signal);
    return () => controller.abort();
  }, [load]);

  // While any row is being read, ask again every few seconds so spinners clear
  // and figures change without a reload.
  useEffect(() => {
    if (!data?.refreshing) return;
    const timer = setTimeout(() => void load(false), POLL_MS);
    return () => clearTimeout(timer);
  }, [data, load]);

  const visibleRows = useMemo(() => {
    if (!data) return [];
    const query = filter.trim().toLowerCase();
    return data.rows
      .filter((row) => (service === "all" ? true : row.service === service))
      .filter((row) => (query === "" ? true : row.project.toLowerCase().includes(query)))
      .sort((a, b) => compareRows(a, b, sortKey, direction));
  }, [data, filter, service, sortKey, direction]);

  const services = useMemo(
    () => Array.from(new Set((data?.rows ?? []).map((row) => row.service))).sort(),
    [data]
  );

  const chooseSort = (key: SortKey) => {
    if (key === sortKey) {
      setDirection((current) => (current === 1 ? -1 : 1));
    } else {
      setSortKey(key);
      setDirection(1);
    }
  };

  const lastRead = data?.lastReadAt
    ? formatAge(Math.max(0, Math.floor((now - new Date(data.lastReadAt).getTime()) / 1000)))
    : "";

  return (
    <AppShell>
      <main className={styles.main}>
        <header className={styles.header}>
          <h1>SCANNER SERVICES ONBOARDING STATS</h1>
          <p>
            Onboarding progress: adding each project&apos;s users and repositories to a scanning
            service. Lists the projects with a team on the service and an open onboarding issue.
          </p>
          <p className={styles.tracks} data-testid="what-this-tracks">
            This tracks onboarding only. It does not show scan results or licence findings;
            scanning itself is separate.
          </p>
        </header>

        {forbidden ? (
          <div className={styles.notice} data-testid="stats-forbidden">
            This page is for CNCF staff only.
          </div>
        ) : (
          <section className={styles.panel}>
            <div className={styles.toolbar}>
              <input
                className={styles.filter}
                type="search"
                value={filter}
                onChange={(event) => setFilter(event.target.value)}
                placeholder="Filter by project name"
                aria-label="Filter by project name"
              />
              <select
                className={styles.select}
                value={service}
                onChange={(event) => setService(event.target.value)}
                aria-label="Filter by service"
              >
                <option value="all">All services</option>
                {services.map((name) => (
                  <option key={name} value={name}>
                    {name}
                  </option>
                ))}
              </select>
              <span className={styles.lastRead} data-testid="last-read">
                {data?.refreshing ? <Spinner label="Reading the services" /> : null}
                {lastRead ? `Data last read ${lastRead}` : data?.refreshing ? "Reading…" : "Not read yet"}
              </span>
              <button
                className={styles.refresh}
                type="button"
                onClick={() => void load(true)}
                disabled={!data || !data.issuesAvailable}
              >
                Refresh
              </button>
            </div>

            {error ? <div className={styles.notice}>{error}</div> : null}
            {data && !data.issuesAvailable ? (
              <div className={styles.notice} data-testid="issues-unavailable">
                The list of open onboarding issues is unavailable. {data.issuesReason}
              </div>
            ) : null}
            {!data && !error ? <div className={styles.muted}>Loading…</div> : null}

            {data && data.issuesAvailable ? (
              <div className={styles.tableWrap}>
                <table className={styles.table} data-testid="stats-table">
                  <thead>
                    <tr>
                      {columns.map((column) => (
                        <th
                          key={column.key}
                          aria-sort={
                            sortKey === column.key
                              ? direction === 1
                                ? "ascending"
                                : "descending"
                              : "none"
                          }
                        >
                          <button
                            type="button"
                            className={styles.sortButton}
                            title={column.hint}
                            onClick={() => chooseSort(column.key)}
                          >
                            {column.label}
                            <span aria-hidden="true" className={styles.arrow}>
                              {sortKey === column.key ? (direction === 1 ? " ▲" : " ▼") : ""}
                            </span>
                          </button>
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {visibleRows.map((row) => (
                      <tr key={`${row.projectId}-${row.service}`} data-testid={`stats-row-${row.projectId}`}>
                        <td className={styles.projectCell}>
                          <a href={row.issueUrl} target="_blank" rel="noreferrer">
                            {row.project}
                          </a>
                        </td>
                        <td>{row.service}</td>
                        <td>
                          <a href={row.teamUrl} target="_blank" rel="noreferrer">
                            {row.teamName}
                          </a>
                        </td>
                        <td data-testid="users-cell">
                          {row.teamMembers !== null ? (
                            <span className={styles.figure} data-testid="team-members">
                              {row.teamMembers} {row.teamMembers === 1 ? "member" : "members"}
                            </span>
                          ) : (
                            <span className={styles.muted} data-testid="team-members">
                              members unavailable
                            </span>
                          )}
                          <span className={styles.subline}>
                            invited{" "}
                            <span data-testid="invited">
                              {row.usersAccepted}/{row.usersSent}
                              {row.usersPercent !== null ? ` (${row.usersPercent}%)` : ""}
                            </span>
                          </span>
                        </td>
                        <td data-testid="scanned-cell">
                          {row.scanned !== null ? (
                            <span className={styles.figure}>{row.scanned}</span>
                          ) : (
                            <span className={styles.muted}>unavailable</span>
                          )}
                          <UncountedNote row={row} />
                          <ReadingStatus row={row} />
                        </td>
                        <td data-testid="not-added-cell">
                          {row.notAdded !== null ? (
                            <span className={styles.figure}>{row.notAdded}</span>
                          ) : (
                            <span className={styles.muted} title={row.comparisonReason}>
                              unavailable
                            </span>
                          )}
                        </td>
                        <td data-testid="percent-cell">
                          {row.percentScanned !== null ? (
                            <span className={styles.figure}>{row.percentScanned}%</span>
                          ) : row.nothingToAdd ? (
                            <span className={styles.muted}>no repositories to import</span>
                          ) : (
                            <span className={styles.muted}>unavailable</span>
                          )}
                        </td>
                      </tr>
                    ))}
                    {visibleRows.length === 0 ? (
                      <tr>
                        <td colSpan={columns.length} className={styles.emptyRow}>
                          {data.rows.length === 0
                            ? "No projects are being onboarded onto a scanning service right now."
                            : "No projects match the filter."}
                        </td>
                      </tr>
                    ) : null}
                  </tbody>
                </table>
              </div>
            ) : null}
          </section>
        )}
      </main>
    </AppShell>
  );
}
