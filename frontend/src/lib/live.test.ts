import assert from "node:assert/strict";
import { test } from "node:test";
import { applyEvent, emptyLive } from "./live.ts";
import type { AgentEvent } from "./types.ts";

const fold = (events: AgentEvent[]) => events.reduce(applyEvent, emptyLive());

test("text deltas join into one block, and a tool splits the text", () => {
  const live = fold([
    { kind: "text_delta", text: "Let me " },
    { kind: "text_delta", text: "look." },
    { kind: "tool_start", tool: { id: "t1", name: "Read", input: "a.txt", done: false } },
    { kind: "tool_end", tool: { id: "t1", name: "Read", output: "hello", done: true } },
    { kind: "text_delta", text: "Done." },
  ]);
  assert.deepEqual(live.blocks.map((b) => b.kind), ["text", "tool", "text"]);
  assert.equal(live.blocks[0]?.text, "Let me look.");
  assert.deepEqual(live.blocks[1]?.tool, { id: "t1", name: "Read", input: "a.txt", output: "hello", done: true });
});

test("a denied call replaces its tool card and keeps the reason", () => {
  const live = fold([
    { kind: "tool_start", tool: { id: "t1", name: "Bash", input: "rm x", done: false } },
    { kind: "denied", text: "needs approval", tool: { id: "t1", name: "Bash", done: true, failed: true } },
  ]);
  assert.equal(live.blocks.length, 1);
  assert.equal(live.blocks[0]?.kind, "denied");
  assert.equal(live.blocks[0]?.tool?.input, "rm x");
  assert.equal(live.blocks[0]?.tool?.output, "needs approval");
});

test("the status row follows the events", () => {
  assert.equal(fold([{ kind: "thinking" }]).status, "Thinking");
  assert.equal(fold([{ kind: "notice", text: "Bringing the context up to date" }]).status, "Bringing the context up to date");
  assert.equal(fold([{ kind: "error", text: "boom", code: "provider_error" }]).error?.text, "boom");
});
