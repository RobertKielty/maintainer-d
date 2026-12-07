"use client";

import { useEffect, useId, useRef, useState } from "react";

import styles from "./CopyHandlesButton.module.css";

type CopyHandlesButtonProps = {
  // text is exactly what gets copied; an empty string means nothing to copy.
  text: string;
  label: string;
  emptyHint: string;
  testId?: string;
};

// CopyHandlesButton copies `text` to the clipboard and briefly confirms it.
// With nothing to copy it is marked aria-disabled (so it stays focusable) and
// shows `emptyHint` on hover and keyboard focus.
export default function CopyHandlesButton({ text, label, emptyHint, testId }: CopyHandlesButtonProps) {
  const [copied, setCopied] = useState(false);
  const [failed, setFailed] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const hintId = useId();
  const empty = text === "";

  useEffect(() => () => {
    if (timer.current) clearTimeout(timer.current);
  }, []);

  const flash = (setter: (value: boolean) => void) => {
    setter(true);
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      setCopied(false);
      setFailed(false);
    }, 2000);
  };

  const onClick = async () => {
    if (empty) return;
    try {
      await navigator.clipboard.writeText(text);
      flash(setCopied);
    } catch {
      flash(setFailed);
    }
  };

  return (
    <span className={styles.wrapper}>
      <button
        type="button"
        className={styles.button}
        onClick={onClick}
        aria-disabled={empty}
        aria-describedby={empty ? hintId : undefined}
        title={empty ? undefined : label}
        data-testid={testId}
      >
        {copied ? "Copied" : failed ? "Copy failed" : "Copy"}
        <span className={styles.srOnly}>{` ${label}`}</span>
      </button>
      {empty ? (
        <span id={hintId} role="tooltip" className={styles.hint}>
          {emptyHint}
        </span>
      ) : null}
      <span className={styles.srOnly} role="status" aria-live="polite">
        {copied ? "Copied to clipboard" : failed ? "Copy failed" : ""}
      </span>
    </span>
  );
}
