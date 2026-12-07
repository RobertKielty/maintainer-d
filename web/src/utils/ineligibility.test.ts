import assert from "node:assert/strict";
import { test } from "node:test";

import { canOfferRecheck, ineligibilityReason, resendTime } from "./ineligibility";

const fmt = (iso: string) => `at ${iso}`;

test("a maintainer not on a managed team gets the not-managed reason, whatever else is missing", () => {
  const r = ineligibilityReason({ onManagedTeam: false, missingEmail: true, github: "" }, fmt);
  assert.equal(r.text, "Not on a managed team");
  assert.equal(r.noEmailOnManagedTeam, false);
});

test("a managed-team maintainer with no email gets the no-email reason with the last sync time", () => {
  const r = ineligibilityReason({ onManagedTeam: true, missingEmail: true, github: "alice", lastSyncAt: "2026-12-07T10:00:00Z" }, fmt);
  assert.equal(r.text, "No email found for this maintainer. Last LFX sync at 2026-12-07T10:00:00Z.");
  assert.equal(r.noEmailOnManagedTeam, true);
});

test("with no sync ever run the reason says so", () => {
  const r = ineligibilityReason({ onManagedTeam: true, missingEmail: true, github: "alice", lastSyncAt: null }, fmt);
  assert.equal(r.text, "No email found for this maintainer. No sync has been run from LFX for this project.");
});

test("the no-email wording does not claim LFX was searched", () => {
  const r = ineligibilityReason({ onManagedTeam: true, missingEmail: true, github: "alice", lastSyncAt: null }, fmt);
  assert.ok(!/searched|has no email|nothing/i.test(r.text));
});

test("a managed-team maintainer with an email but no GitHub handle keeps the existing reason", () => {
  const r = ineligibilityReason({ onManagedTeam: true, missingEmail: false, github: "GITHUB_MISSING" }, fmt);
  assert.equal(r.text, "Missing GitHub handle");
  assert.equal(r.noEmailOnManagedTeam, false);
});

test("no email and no handle gives both reasons", () => {
  const r = ineligibilityReason({ onManagedTeam: true, missingEmail: true, github: "", lastSyncAt: null }, fmt);
  assert.ok(r.text.includes("No email found") && r.text.includes("Missing GitHub handle"));
});

const now = new Date("2026-12-07T12:00:00Z");

test("canOfferRecheck is only for staff", () => {
  assert.equal(canOfferRecheck({ isStaff: false, syncRunning: false, lastSyncAt: null, now }), false);
  assert.equal(canOfferRecheck({ isStaff: true, syncRunning: false, lastSyncAt: null, now }), true);
});

test("canOfferRecheck is false while a sync is running", () => {
  assert.equal(canOfferRecheck({ isStaff: true, syncRunning: true, lastSyncAt: null, now }), false);
});

test("canOfferRecheck needs a last sync more than 10 minutes old, exactly 10 does not count", () => {
  assert.equal(canOfferRecheck({ isStaff: true, syncRunning: false, lastSyncAt: "2026-12-07T11:55:00Z", now }), false);
  assert.equal(canOfferRecheck({ isStaff: true, syncRunning: false, lastSyncAt: "2026-12-07T11:50:00Z", now }), false);
  assert.equal(canOfferRecheck({ isStaff: true, syncRunning: false, lastSyncAt: "2026-12-07T11:49:59Z", now }), true);
});

test("resendTime is 48 hours after the send time", () => {
  assert.equal(resendTime("2026-12-05T09:30:00Z"), "2026-12-07T09:30:00.000Z");
  assert.equal(resendTime(null), null);
  assert.equal(resendTime("not a date"), null);
});
