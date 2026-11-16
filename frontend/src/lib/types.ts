// These types mirror the JSON of internal/core and internal/chat. Go is the
// source. Change the Go type first, then this file.

export type Mode = "read" | "edit";
export type Tri = "yes" | "no" | "unknown";

export interface ProviderStatus {
  id: string;
  name: string;
  binary: string;
  installUrl: string;
  loginCommand: string;
  authUrl: string;
  experimental?: boolean;
  installed: boolean;
  path?: string;
  version?: string;
  loggedIn: Tri;
  detail?: string;
}

export interface Conversation {
  id: string;
  title: string;
  provider: string;
  model?: string;
  mode: Mode;
  workspace: string;
  createdAt: string;
  updatedAt: string;
}

export interface ToolCall {
  id: string;
  name: string;
  input?: string;
  output?: string;
  done: boolean;
  failed?: boolean;
}

export interface Block {
  kind: "text" | "tool" | "denied";
  text?: string;
  tool?: ToolCall;
}

export interface Usage {
  inputTokens: number;
  outputTokens: number;
  costUsd?: number;
  durationMs?: number;
}

export interface Turn {
  id: string;
  role: "user" | "assistant";
  blocks: Block[] | null;
  status?: "complete" | "cancelled" | "failed";
  error?: string;
  provider?: string;
  usage?: Usage;
  at: string;
}

export interface Opened {
  conversation: Conversation;
  turns: Turn[];
  running: boolean;
}

export interface Settings {
  title: string;
  provider: string;
  model: string;
  mode: Mode;
  workspace: string;
}

export type ErrorCode = "not_installed" | "not_logged_in" | "resume_failed" | "provider_error";

export interface AgentEvent {
  kind: "session" | "text_delta" | "thinking" | "tool_start" | "tool_end" | "denied" | "notice" | "done" | "error" | "end";
  text?: string;
  tool?: ToolCall;
  usage?: Usage;
  code?: ErrorCode;
}

export interface ChatEvent {
  conversationId: string;
  event: AgentEvent;
}

/** A provider is ready when a turn can run. "unknown" counts: the turn tells the truth. */
export const isReady = (p: ProviderStatus | undefined): boolean => !!p && p.installed && p.loggedIn !== "no";
