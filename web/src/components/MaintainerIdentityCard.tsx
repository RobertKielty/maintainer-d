"use client";

import Image from "next/image";
import Link from "next/link";
import { useState } from "react";

import { initialsFor, normalizeHandle } from "../utils/githubHandles";
import styles from "./MaintainerIdentityCard.module.css";

type MaintainerIdentityCardProps = {
  name: string;
  handle?: string | null;
  maintainerId?: number | null;
  // notInMaintainerD marks a person who is not a maintainer in maintainer-d
  // (for example a FOSSA team member with no record): no links, and a note.
  // When omitted it is true exactly when there is no maintainerId.
  notInMaintainerD?: boolean;
};

const AVATAR_COLORS = ["#0f766e", "#0369a1", "#7c3aed", "#b45309", "#be123c", "#15803d", "#6d28d9", "#c2410c"];

function avatarColor(seed: string) {
  let hash = 0;
  for (let i = 0; i < seed.length; i++) hash = seed.charCodeAt(i) + ((hash << 5) - hash);
  return AVATAR_COLORS[Math.abs(hash) % AVATAR_COLORS.length];
}

// MaintainerIdentityCard shows a person by their identity: photo (initials
// when there is none), real name linking to their maintainer-d record, and the
// @GitHub ID linking to their GitHub page in a new tab.
export default function MaintainerIdentityCard({
  name,
  handle,
  maintainerId,
  notInMaintainerD,
}: MaintainerIdentityCardProps) {
  const noRecord = notInMaintainerD ?? !maintainerId;
  const bare = normalizeHandle(handle);
  const [erroredHandle, setErroredHandle] = useState<string | null>(null);
  const showPhoto = bare !== "" && erroredHandle !== bare;
  const displayName = name.trim() || (bare ? `@${bare}` : "Unknown");
  const recordLink = Boolean(maintainerId) && !noRecord;

  return (
    <div className={styles.card} data-testid="maintainer-identity-card">
      {showPhoto ? (
        <Image
          className={styles.photo}
          src={`https://github.com/${bare}.png?size=64`}
          alt=""
          width={32}
          height={32}
          onError={() => setErroredHandle(bare)}
        />
      ) : (
        <span className={styles.initials} style={{ background: avatarColor(displayName) }} aria-hidden="true">
          {initialsFor(name, bare)}
        </span>
      )}
      <span className={styles.text}>
        {recordLink ? (
          <Link className={styles.nameLink} href={`/maintainers/${maintainerId}`}>
            {displayName}
          </Link>
        ) : (
          <span className={styles.name}>{displayName}</span>
        )}
        {bare ? (
          noRecord ? (
            <span className={styles.handlePlain}>@{bare}</span>
          ) : (
            <a
              className={styles.handle}
              href={`https://github.com/${bare}`}
              target="_blank"
              rel="noopener noreferrer"
            >
              @{bare}
            </a>
          )
        ) : (
          <span className={styles.noHandle}>No GitHub handle</span>
        )}
        {noRecord ? <span className={styles.note}>not in maintainer-d</span> : null}
      </span>
    </div>
  );
}
