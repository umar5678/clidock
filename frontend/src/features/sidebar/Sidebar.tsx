import { LoaderCircle, Plus, TerminalSquare, Trash2 } from "lucide-react";
import { useState } from "react";
import { isReady } from "../../lib/types.ts";
import type { Chat } from "../../state/useChat.ts";

export function Sidebar({ chat, onSetup }: { chat: Chat; onSetup(): void }) {
  const active = chat.opened?.conversation.id;
  // The first click on the bin arms it. The second click deletes.
  const [armed, setArmed] = useState<string | null>(null);

  return (
    <aside className="flex w-64 shrink-0 flex-col border-r border-stone-200 bg-stone-100/70 dark:border-stone-800 dark:bg-stone-900/60">
      <div className="space-y-3 p-3">
        <p className="flex items-center gap-2 px-1 pt-0.5 font-mono text-[14px] font-semibold tracking-tight">
          <TerminalSquare className="size-4 text-accent-500" strokeWidth={2} /> clidock
        </p>
        <button onClick={chat.newChat} className="flex h-9 w-full items-center gap-2 rounded-lg border border-stone-300 bg-white px-3 text-[14px] font-medium hover:border-stone-400 dark:border-stone-700 dark:bg-stone-900 dark:hover:border-stone-600">
          <Plus className="size-4" /> New chat
        </button>
      </div>

      <nav className="flex-1 space-y-0.5 overflow-y-auto px-2" onMouseLeave={() => setArmed(null)}>
        {chat.conversations.map((c) => (
          <div key={c.id} className={`group flex items-center rounded-lg ${c.id === active ? "bg-stone-200/80 dark:bg-stone-800" : "hover:bg-stone-200/50 dark:hover:bg-stone-800/50"}`}>
            <button onClick={() => chat.select(c.id)} className="flex min-w-0 flex-1 items-center gap-2 px-3 py-2 text-left text-[14px]">
              {chat.runningIds[c.id] && <LoaderCircle className="size-3.5 shrink-0 animate-spin text-accent-500" />}
              <span className="truncate">{c.title}</span>
            </button>
            <button
              onClick={() => (armed === c.id ? chat.remove(c.id) : setArmed(c.id))}
              title={armed === c.id ? "Click again to delete this chat and its files" : "Delete"}
              className={`mr-1 flex h-7 shrink-0 items-center gap-1 rounded-md px-1.5 text-[12px] ${armed === c.id ? "bg-red-600 text-white" : "text-stone-400 opacity-0 group-hover:opacity-100 hover:text-red-600 focus-visible:opacity-100"}`}
            >
              <Trash2 className="size-3.5" />
              {armed === c.id && "Delete?"}
            </button>
          </div>
        ))}
        {chat.conversations.length === 0 && <p className="px-3 py-2 text-[13px] text-stone-400">No chats yet.</p>}
      </nav>

      <button onClick={onSetup} className="m-2 space-y-1.5 rounded-lg p-2 text-left hover:bg-stone-200/60 dark:hover:bg-stone-800/60" title="CLI setup">
        <span className="block text-[11px] font-medium tracking-wide text-stone-400 uppercase">Your CLIs</span>
        {chat.providers.map((p) => (
          <span key={p.id} className="flex items-center gap-2 text-[13px]">
            <span className={`size-2 rounded-full ${isReady(p) ? (p.loggedIn === "yes" ? "bg-emerald-500" : "bg-amber-400") : "bg-stone-300 dark:bg-stone-600"}`} />
            <span className="flex-1 truncate">{p.name}</span>
            <span className="text-[12px] text-stone-400">{!p.installed ? "not installed" : p.loggedIn === "no" ? "signed out" : p.loggedIn === "yes" ? "ready" : "found"}</span>
          </span>
        ))}
        {chat.checking && <span className="block text-[12px] text-stone-400">Checking…</span>}
      </button>
    </aside>
  );
}
