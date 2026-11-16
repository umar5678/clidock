// A stand-in backend for a plain browser. It is for layout work and
// screenshots only, and it is not in the path of the real app.
import type { Bridge } from "./bridge.ts";
import type { ChatEvent, Conversation, Opened, ProviderStatus, Turn } from "./types.ts";

const now = () => new Date().toISOString();
const base = { installUrl: "https://example.com/install", authUrl: "https://example.com/auth" };
const providers: ProviderStatus[] = [
  { ...base, id: "claude", name: "Claude Code", binary: "claude", loginCommand: "claude auth login", installed: true, version: "2.1.325 (Claude Code)", loggedIn: "yes" },
  { ...base, id: "codex", name: "Codex CLI", binary: "codex", loginCommand: "codex login", installed: false, loggedIn: "unknown", experimental: true, detail: "The codex command is not on this machine." },
];

const demo: Opened = {
  running: false,
  conversation: { id: "demo", title: "Why does the outbox relay retry twice?", provider: "claude", mode: "read", workspace: "/home/you/projects/shop-api", createdAt: now(), updatedAt: now() },
  turns: [
    { id: "u1", role: "user", at: now(), blocks: [{ kind: "text", text: "Why does the outbox relay retry twice? Check `src/relay.ts`, then fix it." }] },
    {
      id: "a1", role: "assistant", at: now(), status: "complete", provider: "claude",
      usage: { inputTokens: 24120, outputTokens: 512, costUsd: 0.0131, durationMs: 8400 },
      blocks: [
        { kind: "tool", tool: { id: "t1", name: "Read", input: "src/relay.ts", output: "export async function relay(batch) { ...", done: true } },
        { kind: "text", text: "The relay retries twice because two timers start it.\n\n1. `startRelay()` runs at boot in `src/server.ts:41`.\n2. The health check calls it again in `src/health.ts:17`.\n\n```ts\n// src/health.ts\nif (!relay.running) startRelay(); // running is never set\n```\n\nSet `relay.running = true` inside `startRelay()` and the second timer goes away." },
        { kind: "denied", tool: { id: "t2", name: "Edit", input: "src/relay.ts", output: "This chat is read only, so the edit was not made.", done: true, failed: true } },
      ],
    },
  ],
};

export function mockBridge(): Bridge {
  const store = new Map<string, Opened>([["demo", demo]]);
  const listeners = new Set<(e: ChatEvent) => void>();
  const emit = (e: ChatEvent) => listeners.forEach((l) => l(e));
  const list = (): Conversation[] => [...store.values()].map((o) => o.conversation).reverse();

  return {
    onChatEvent(cb) {
      listeners.add(cb);
      return () => listeners.delete(cb);
    },
    backend: {
      Providers: async () => providers,
      Conversations: async () => list(),
      Open: async (id) => structuredClone(store.get(id)!),
      Create: async (s) => {
        const c: Conversation = { id: `c${store.size}`, title: "New chat", provider: s.provider ?? "claude", mode: "read", workspace: "/home/you/clidock/workspace", createdAt: now(), updatedAt: now() };
        store.set(c.id, { conversation: c, turns: [], running: false });
        return c;
      },
      Update: async (id, s) => Object.assign(store.get(id)!.conversation, s),
      Delete: async (id) => void store.delete(id),
      Send: async (id, text) => {
        const o = store.get(id)!;
        const turn: Turn = { id: `u${o.turns.length}`, role: "user", at: now(), blocks: [{ kind: "text", text }] };
        o.turns.push(turn);
        if (o.turns.length === 1) o.conversation.title = text.slice(0, 60);
        const words = "This is the mock backend. Build the app to talk to your own CLI.".split(" ");
        words.forEach((word, i) => setTimeout(() => emit({ conversationId: id, event: { kind: "text_delta", text: word + " " } }), 120 * (i + 1)));
        setTimeout(() => {
          o.turns.push({ id: `a${o.turns.length}`, role: "assistant", at: now(), status: "complete", blocks: [{ kind: "text", text: words.join(" ") }] });
          emit({ conversationId: id, event: { kind: "end" } });
        }, 120 * (words.length + 2));
        return turn;
      },
      Stop: async () => {},
      PickWorkspace: async () => "",
      OpenDocs: async (url) => void window.open(url, "_blank"),
      DataFolder: async () => "~/.config/clidock",
    },
  };
}
