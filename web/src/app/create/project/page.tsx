"use client";

import { useMemo } from "react";
import { useRouter } from "next/navigation";
import AppShell from "@/components/AppShell";
import OnboardingIssuesTable from "@/components/OnboardingIssuesTable";
import styles from "./page.module.css";

export default function CreateProjectPage() {
  const router = useRouter();
  const bffBaseUrl = useMemo(() => {
    const raw = process.env.NEXT_PUBLIC_BFF_BASE_URL || "/api";
    return raw.replace(/\/+$/, "");
  }, []);
  const apiBaseUrl = useMemo(() => {
    if (bffBaseUrl === "") {
      return "/api";
    }
    if (bffBaseUrl.endsWith("/api")) {
      return bffBaseUrl;
    }
    return `${bffBaseUrl}/api`;
  }, [bffBaseUrl]);

  return (
    <AppShell>
      <main className={styles.main}>
        <header className={styles.header}>
          <div>
            <p>
              Open onboarding issues for projects not yet in maintainer-d. A project
              can be added once its .project repo has a maintainers.yaml.
            </p>
          </div>
        </header>
        <OnboardingIssuesTable
          apiBaseUrl={apiBaseUrl}
          onCreated={(projectId) => router.push(`/projects/${projectId}`)}
        />
      </main>
    </AppShell>
  );
}
