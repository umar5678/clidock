import { CircleAlert, CircleStop } from "lucide-react";
import { Markdown } from "../../components/Markdown.tsx";
import type { Block, Turn } from "../../lib/types.ts";
import { ToolCard } from "./ToolCard.tsx";

export function Blocks({ blocks }: { blocks: Block[] }) {
  return (
    <>
      {blocks.map((b, i) =>
        b.kind === "text" ? <Markdown key={i} text={b.text ?? ""} /> : <ToolCard key={b.tool?.id ?? i} block={b} />,
      )}
    </>
  );
}

export function TurnView({ turn }: { turn: Turn }) {
  const blocks = turn.blocks ?? [];
  if (turn.role === "user") {
    return (
      <div className="flex justify-end">
        <div className="max-w-[85%] rounded-2xl rounded-br-md bg-stone-200/70 px-4 py-2.5 whitespace-pre-wrap dark:bg-stone-800">
          {blocks.map((b) => b.text).join("")}
        </div>
      </div>
    );
  }
  return (
    <div>
      <Blocks blocks={blocks} />
      {turn.status === "cancelled" && (
        <p className="mt-2 flex items-center gap-1.5 text-[13px] text-stone-500">
          <CircleStop className="size-3.5" /> You stopped this reply.
        </p>
      )}
      {turn.status === "failed" && <Failure text={turn.error ?? "The reply failed."} />}
      {turn.status === "complete" && turn.usage && (
        <p className="mt-1.5 text-[12px] text-stone-400 dark:text-stone-500">
          {turn.usage.outputTokens.toLocaleString()} tokens out
          {turn.usage.durationMs ? ` · ${(turn.usage.durationMs / 1000).toFixed(1)}s` : ""}
        </p>
      )}
    </div>
  );
}

export function Failure({ text }: { text: string }) {
  return (
    <div className="mt-2 flex gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-[13px] text-red-800 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
      <CircleAlert className="mt-0.5 size-4 shrink-0" />
      <p className="min-w-0 break-words whitespace-pre-wrap">{text}</p>
    </div>
  );
}
