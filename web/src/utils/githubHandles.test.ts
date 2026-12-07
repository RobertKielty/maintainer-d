import assert from "node:assert/strict";
import { test } from "node:test";

import { handlesToClipboardText, initialsFor, normalizeHandle } from "./githubHandles";

test("normalizeHandle strips the @ and treats placeholders as missing", () => {
  assert.equal(normalizeHandle("@alice"), "alice");
  assert.equal(normalizeHandle("  bob "), "bob");
  assert.equal(normalizeHandle("GITHUB_MISSING"), "");
  assert.equal(normalizeHandle(""), "");
  assert.equal(normalizeHandle(undefined), "");
});

test("initialsFor uses first and last name, one word, or the handle", () => {
  assert.equal(initialsFor("Alice Anne Example"), "AE");
  assert.equal(initialsFor("Prince"), "PR");
  assert.equal(initialsFor("", "@carol"), "CA");
  assert.equal(initialsFor("", ""), "?");
});

test("handlesToClipboardText joins @handles with single spaces and nothing else", () => {
  const text = handlesToClipboardText([
    { handle: "alice" },
    { handle: "@bob" },
    { handle: "" },
    { handle: "GITHUB_MISSING" },
    { handle: undefined },
    { handle: " carol " },
  ]);
  assert.equal(text, "@alice @bob @carol");
});

test("handlesToClipboardText is empty when nobody has a handle", () => {
  assert.equal(handlesToClipboardText([]), "");
  assert.equal(handlesToClipboardText([{ handle: "" }]), "");
});
