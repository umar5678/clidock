import { Ban, Check, ChevronRight, LoaderCircle, X } from "lucide-react";
import type { Block } from "../../lib/types.ts";

/** One tool the agent ran, or one it was not allowed to run. */
export function ToolCard({ block }: { block: Block }) {
  const tool = block.tool;
  if (!tool) return null;
  const denied = block.kind === "denied";
  const tone = denied
    ? "border-amber-300/70 bg-amber-50 dark:border-amber-500/30 dark:bg-amber-500/10"
    : "border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900";

  return (
    <details className={`group my-2 rounded-lg border text-[13px] ${tone}`}>
      <summary className="flex cursor-pointer list-none items-center gap-2 px-3 py-2 [&::-webkit-details-marker]:hidden">
        <span className="flex size-4 shrink-0 items-center justify-center">
          {denied ? (
            <Ban className="size-3.5 text-amber-600 dark:text-amber-400" />
          ) : !tool.done ? (
            <LoaderCircle className="size-3.5 animate-spin text-accent-500" />
          ) : tool.failed ? (
            <X className="size-3.5 text-red-500" />
          ) : (
            <Check className="size-3.5 text-emerald-600 dark:text-emerald-400" />
          )}
        </span>
        <span className="shrink-0 font-medium">{tool.name}</span>
        {denied && <span className="shrink-0 rounded bg-amber-200/70 px-1.5 py-px text-[11px] font-medium text-amber-900 dark:bg-amber-500/20 dark:text-amber-200">not allowed</span>}
        <span className="min-w-0 flex-1 truncate font-mono text-[12px] text-stone-500 dark:text-stone-400">{tool.input}</span>
        <ChevronRight className="size-3.5 shrink-0 text-stone-400 transition-transform group-open:rotate-90" />
      </summary>
      <div className="space-y-2 border-t border-inherit px-3 py-2">
        {tool.input && <pre className="font-mono text-[12px] break-all whitespace-pre-wrap text-stone-600 dark:text-stone-300">{tool.input}</pre>}
        {denied ? (
          <p className="text-amber-900 dark:text-amber-200">
            The CLI asked for approval and this chat cannot give it, so the action did not run. To let the agent create and edit files in the workspace, switch this chat to <b>Can edit</b>.
          </p>
        ) : (
          tool.output && <pre className="max-h-40 overflow-auto font-mono text-[12px] whitespace-pre-wrap text-stone-500 dark:text-stone-400">{tool.output}</pre>
        )}
      </div>
    </details>
  );
}
