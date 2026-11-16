import { Eye, FolderOpen, Pencil } from "lucide-react";
import { useEffect, useState } from "react";
import type { Chat } from "../../state/useChat.ts";

/** The settings of the open conversation: which CLI, what it can do, and where. */
export function ChatHeader({ chat }: { chat: Chat }) {
  const c = chat.opened?.conversation;
  const [model, setModel] = useState(c?.model ?? "");
  useEffect(() => setModel(c?.model ?? ""), [c?.id, c?.model]);
  if (!c) return <header className="h-12 shrink-0" />;

  const locked = !!chat.live;
  const folder = c.workspace.split(/[\\/]/).filter(Boolean).pop() ?? c.workspace;
  const field = "h-8 rounded-lg border border-stone-200 bg-white px-2.5 text-[13px] hover:border-stone-300 disabled:opacity-50 dark:border-stone-800 dark:bg-stone-900 dark:hover:border-stone-700";

  return (
    <header className="flex shrink-0 flex-wrap items-center gap-2 border-b border-stone-200 px-5 py-2 dark:border-stone-800">
      <h1 className="mr-auto min-w-0 truncate py-1 font-medium">{c.title}</h1>

      <select value={c.provider} disabled={locked} onChange={(e) => chat.update({ provider: e.target.value })} title="The CLI that answers" className={field}>
        {chat.providers.map((p) => (
          <option key={p.id} value={p.id}>
            {p.name}
          </option>
        ))}
      </select>

      <input
        value={model}
        disabled={locked}
        onChange={(e) => setModel(e.target.value)}
        onBlur={() => model.trim() !== (c.model ?? "") && chat.update({ model: model.trim() })}
        onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
        placeholder="default model"
        title="A model name your CLI accepts. Empty uses the CLI's default."
        className={`${field} w-32 placeholder:text-stone-400`}
      />

      <div className="flex h-8 rounded-lg border border-stone-200 bg-white p-0.5 text-[13px] dark:border-stone-800 dark:bg-stone-900" role="group" aria-label="What the agent can do">
        {(
          [
            ["read", "Read only", Eye, "The agent can read the workspace. It cannot change a file or run a command that needs approval."],
            ["edit", "Can edit", Pencil, "The agent can create and edit files in the workspace."],
          ] as const
        ).map(([mode, label, Icon, hint]) => (
          <button
            key={mode}
            title={hint}
            disabled={locked}
            aria-pressed={c.mode === mode}
            onClick={() => c.mode !== mode && chat.update({ mode })}
            className={`flex items-center gap-1.5 rounded-md px-2 disabled:opacity-50 ${c.mode === mode ? "bg-stone-800 text-white dark:bg-stone-200 dark:text-stone-900" : "text-stone-500 hover:text-stone-800 dark:hover:text-stone-200"}`}
          >
            <Icon className="size-3.5" /> {label}
          </button>
        ))}
      </div>

      <button onClick={chat.pickWorkspace} disabled={locked} title={`The agent works in ${c.workspace}`} className={`${field} flex max-w-48 items-center gap-1.5`}>
        <FolderOpen className="size-3.5 shrink-0 text-stone-500" />
        <span className="truncate">{folder}</span>
      </button>
    </header>
  );
}
