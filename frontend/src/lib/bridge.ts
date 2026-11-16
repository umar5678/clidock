// The one file that touches Wails. Everything else imports `backend`.
// Wails puts window.go and window.runtime on the page. In a plain browser
// neither is there. `vite dev` and a URL with ?mock then get a mock.
import type { ChatEvent, Conversation, Opened, ProviderStatus, Settings, Turn } from "./types.ts";

export interface Backend {
  Providers(): Promise<ProviderStatus[]>;
  Conversations(): Promise<Conversation[]>;
  Open(id: string): Promise<Opened>;
  Create(settings: Partial<Settings>): Promise<Conversation>;
  Update(id: string, settings: Settings): Promise<Conversation>;
  Delete(id: string): Promise<void>;
  Send(id: string, text: string): Promise<Turn>;
  Stop(id: string): Promise<void>;
  PickWorkspace(current: string): Promise<string>;
  OpenDocs(url: string): Promise<void>;
  DataFolder(): Promise<string>;
}

interface WailsWindow {
  go?: { desktop?: { App?: Backend } };
  runtime?: {
    EventsOn(name: string, cb: (payload: ChatEvent) => void): () => void;
    BrowserOpenURL(url: string): void;
    ClipboardSetText(text: string): Promise<boolean>;
  };
}

const w = window as unknown as WailsWindow;

export interface Bridge {
  backend: Backend;
  onChatEvent(cb: (e: ChatEvent) => void): () => void;
}

export async function connect(): Promise<Bridge> {
  const app = w.go?.desktop?.App;
  if (app && w.runtime) {
    const runtime = w.runtime;
    return { backend: app, onChatEvent: (cb) => runtime.EventsOn("chat", cb) };
  }
  // The mock is for layout work only. A built app with no backend must say
  // so, and must never show mock chats as if they were real.
  if (import.meta.env.DEV || new URLSearchParams(location.search).has("mock")) {
    return (await import("./bridge.mock.ts")).mockBridge();
  }
  throw new Error("The app's backend is not connected. Start the app from its binary, not from a browser.");
}

/** Wails rejects with a plain string. Make any failure a readable line. */
export const errorText = (e: unknown): string => (e instanceof Error ? e.message : String(e));

/** Open a web link in the user's browser. The app window never leaves the app. */
export function openExternal(url: string): void {
  if (!/^https?:\/\//i.test(url)) return;
  if (w.runtime) w.runtime.BrowserOpenURL(url);
  else window.open(url, "_blank", "noopener");
}

export async function copyText(text: string): Promise<void> {
  if (w.runtime) await w.runtime.ClipboardSetText(text);
  else await navigator.clipboard.writeText(text);
}
