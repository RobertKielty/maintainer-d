"use client";

import { useEffect, useState } from "react";
import styles from "./ScanningProgress.module.css";

type ScanningRepo = {
  title: string;
  url?: string;
};

type MissingRepo = {
  name: string;
  url: string;
};

type ScanningReport = {
  service: string;
  hasTeam: boolean;
  available: boolean;
  reason?: string;
  imported: ScanningRepo[];
  importedCount: number;
  comparison: {
    available: boolean;
    org?: string;
    reason?: string;
    total: number;
    imported: number;
    notImported: MissingRepo[];
  };
};

type ScanningProgressProps = {
  apiBaseUrl: string;
  projectId: number;
  // Maintainers the project's FOSSA team should hold, and how many of them are on it.
  maintainersExpected: number;
  maintainersOnboarded: number;
};

const percent = (part: number, whole: number) => Math.round((part / whole) * 100);

function Progress({
  label,
  part,
  whole,
  empty,
  testId,
}: {
  label: string;
  part: number;
  whole: number;
  empty: string;
  testId: string;
}) {
  if (whole <= 0) {
    return (
      <div className={styles.progress} data-testid={testId}>
        <span className={styles.progressLabel}>{label}</span>
        <span className={styles.muted}>{empty}</span>
      </div>
    );
  }
  const pct = percent(part, whole);
  return (
    <div className={styles.progress} data-testid={testId}>
      <span className={styles.progressLabel}>{label}</span>
      <span className={styles.figure}>
        {part} of {whole} <span className={styles.pct}>({pct}%)</span>
      </span>
      <div
        className={styles.track}
        role="progressbar"
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={pct}
      >
        <div className={styles.fill} style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}

export default function ScanningProgress({
  apiBaseUrl,
  projectId,
  maintainersExpected,
  maintainersOnboarded,
}: ScanningProgressProps) {
  const [report, setReport] = useState<ScanningReport | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    setReport(null);
    setFailed(false);
    const load = async () => {
      try {
        const response = await fetch(`${apiBaseUrl}/projects/${projectId}/scanning/fossa`, {
          credentials: "include",
          signal: controller.signal,
        });
        if (!response.ok) {
          throw new Error(`unexpected status ${response.status}`);
        }
        setReport((await response.json()) as ScanningReport);
      } catch (err) {
        if ((err as Error).name !== "AbortError") {
          setFailed(true);
        }
      }
    };
    void load();
    return () => controller.abort();
  }, [apiBaseUrl, projectId]);

  const comparison = report?.comparison;

  return (
    <section className={styles.panel} data-testid="fossa-scanning-report" aria-label="FOSSA scanner onboarding progress">
      <div className={styles.header}>
        <h4 className={styles.title}>SCANNER ONBOARDING PROGRESS</h4>
        <span className={styles.service}>FOSSA</span>
      </div>

      <Progress
        label="Maintainers onboarded"
        part={maintainersOnboarded}
        whole={maintainersExpected}
        empty="No maintainers expected"
        testId="maintainers-progress"
      />

      {!report && !failed ? (
        <div className={styles.muted} data-testid="scanning-loading">
          Loading the repository report…
        </div>
      ) : null}

      {failed ? (
        <div className={styles.notice} data-testid="scanning-unavailable">
          The repository report is unavailable right now.
        </div>
      ) : null}

      {report && !report.hasTeam ? (
        <div className={styles.muted}>This project has no FOSSA team.</div>
      ) : null}

      {report && report.hasTeam && !report.available ? (
        <div className={styles.notice} data-testid="scanning-unavailable">
          The repository report is unavailable. {report.reason}
        </div>
      ) : null}

      {report && report.hasTeam && report.available ? (
        <>
          {comparison?.available ? (
            <Progress
              label="Repositories imported"
              part={comparison.imported}
              whole={comparison.total}
              empty="No repositories to import"
              testId="repos-progress"
            />
          ) : (
            <div className={styles.progress} data-testid="repos-progress">
              <span className={styles.progressLabel}>Repositories imported</span>
              <span className={styles.figure}>{report.importedCount} imported</span>
              <span className={styles.muted} data-testid="comparison-unavailable">
                Comparison with GitHub unavailable. {comparison?.reason}
              </span>
            </div>
          )}

          <div className={styles.lists}>
            <div className={styles.listBlock} data-testid="imported-repos">
              <h5 className={styles.listTitle}>Imported ({report.importedCount})</h5>
              {report.imported.length === 0 ? (
                <div className={styles.muted}>No repositories have been imported yet.</div>
              ) : (
                <ul className={styles.list}>
                  {report.imported.map((repo) => (
                    <li key={`${repo.title}|${repo.url ?? ""}`}>
                      {repo.url ? (
                        <a href={repo.url} target="_blank" rel="noreferrer">
                          {repo.title}
                        </a>
                      ) : (
                        <span>{repo.title}</span>
                      )}
                    </li>
                  ))}
                </ul>
              )}
            </div>

            {comparison?.available ? (
              <div className={styles.listBlock} data-testid="not-imported-repos">
                <h5 className={styles.listTitle}>Not imported ({comparison.notImported.length})</h5>
                {comparison.notImported.length === 0 ? (
                  <div className={styles.muted}>
                    {comparison.total === 0
                      ? "There are no repositories to import."
                      : "Every repository is imported."}
                  </div>
                ) : (
                  <>
                    <ul className={styles.list}>
                      {comparison.notImported.map((repo) => (
                        <li key={repo.url}>
                          <a href={repo.url} target="_blank" rel="noreferrer">
                            {repo.name}
                          </a>
                        </li>
                      ))}
                    </ul>
                    <p className={styles.note}>
                      Repositories that deliver nothing a user could deploy, such as demos or
                      documentation, need not be imported.
                    </p>
                  </>
                )}
              </div>
            ) : null}
          </div>
        </>
      ) : null}
    </section>
  );
}
