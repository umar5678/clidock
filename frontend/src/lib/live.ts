import type { AgentEvent, Block } from "./types.ts";

/** What the UI knows about a reply while it streams. */
export interface Live {
  blocks: Block[];
  /** A line for the status row, for example "Thinking". */
  status: string;
  error?: { text: string; code?: string };
}

export const emptyLive = (): Live => ({ blocks: [], status: "Starting" });

/**
 * Fold one event into the live reply. It is the same fold the Go service
 * does when it saves the turn (accumulator in internal/chat), so the reply
 * on screen matches the turn that loads after "end".
 */
export function applyEvent(live: Live, e: AgentEvent): Live {
  switch (e.kind) {
    case "text_delta": {
      const blocks = live.blocks.slice();
      const last = blocks[blocks.length - 1];
      if (last?.kind === "text") blocks[blocks.length - 1] = { kind: "text", text: (last.text ?? "") + (e.text ?? "") };
      else blocks.push({ kind: "text", text: e.text ?? "" });
      return { ...live, blocks, status: "" };
    }
    case "tool_start":
    case "tool_end":
    case "denied": {
      if (!e.tool) return live;
      const kind = e.kind === "denied" ? "denied" : "tool";
      const tool = e.kind === "denied" ? { ...e.tool, output: e.text } : e.tool;
      const blocks = live.blocks.slice();
      const at = blocks.findIndex((b) => b.tool?.id === tool.id);
      if (at >= 0) blocks[at] = { kind, tool: { ...tool, input: tool.input || blocks[at]?.tool?.input } };
      else blocks.push({ kind, tool });
      return { ...live, blocks, status: e.kind === "tool_start" ? `Running ${tool.name}` : "Working" };
    }
    case "thinking":
      return { ...live, status: "Thinking" };
    case "notice":
      return { ...live, status: e.text ?? live.status };
    case "error":
      return { ...live, status: "", error: { text: e.text ?? "The reply failed.", code: e.code } };
    case "done":
      return { ...live, status: "" };
    default:
      return live;
  }
}
