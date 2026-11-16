import { LoaderCircle, TerminalSquare } from "lucide-react";
import { useEffect, useRef } from "react";
import { isReady } from "../../lib/types.ts";
import type { Chat } from "../../state/useChat.ts";
import { ChatHeader } from "./ChatHeader.tsx";
import { Composer } from "./Composer.tsx";
import { Blocks, Failure, TurnView } from "./TurnView.tsx";

export function ChatView({ chat, onSetup }: { chat: Chat; onSetup(): void }) {
  const turns = chat.opened?.turns ?? [];
  const live = chat.live;
  const ready = isReady(chat.provider);
  const scroller = useRef<HTMLDivElement>(null);
  const pinned = useRef(true);

  // Follow the reply while the reader is at the bottom. If they scroll up
  // to read, leave them there.
  useEffect(() => {
    const el = scroller.current;
    if (el && pinned.current) el.scrollTop = el.scrollHeight;
  }, [turns.length, live]);
  useEffect(() => {
    pinned.current = true;
  }, [chat.opened?.conversation.id]);

  return (
    <main className="flex min-w-0 flex-1 flex-col">
      <ChatHeader chat={chat} />
      <div
        ref={scroller}
        onScroll={(e) => {
          const el = e.currentTarget;
          pinned.current = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
        }}
        className="flex-1 overflow-y-auto"
      >
        {turns.length === 0 && !live ? (
          <Welcome chat={chat} />
        ) : (
          <div className="mx-auto flex max-w-3xl flex-col gap-6 px-5 py-6">
            {turns.map((t) => (
              <TurnView key={t.id} turn={t} />
            ))}
            {live && (
              <div>
                <Blocks blocks={live.blocks} />
                {live.error && <Failure text={live.error.text} />}
                {live.status && (
                  <p className="mt-1 flex items-center gap-2 text-[13px] text-stone-500">
                    <LoaderCircle className="size-3.5 animate-spin" /> {live.status}
                  </p>
                )}
              </div>
            )}
          </div>
        )}
      </div>

      <div className="mx-auto w-full max-w-3xl shrink-0 px-5 pb-4">
        {!ready && !chat.checking && chat.provider && (
          <button onClick={onSetup} className="mb-2 flex w-full items-center gap-2 rounded-xl border border-amber-300/70 bg-amber-50 px-3 py-2 text-left text-[13px] text-amber-900 hover:bg-amber-100 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200">
            <TerminalSquare className="size-4 shrink-0" />
            <span className="flex-1">
              {chat.provider.installed ? `${chat.provider.name} is not signed in.` : `${chat.provider.name} is not installed.`} This app uses your own CLI and never signs in for you.
            </span>
            <span className="font-medium underline underline-offset-2">Set it up</span>
          </button>
        )}
        <Composer
          running={!!live}
          disabled={!chat.connected || !ready}
          placeholder={ready ? `Message ${chat.provider?.name ?? "your CLI"}` : "Set up a CLI to start"}
          onSend={chat.send}
          onStop={chat.stop}
        />
      </div>
    </main>
  );
}

function Welcome({ chat }: { chat: Chat }) {
  const p = chat.provider;
  return (
    <div className="mx-auto flex h-full max-w-xl flex-col items-center justify-center px-6 text-center">
      <TerminalSquare className="mb-4 size-9 text-accent-500" strokeWidth={1.5} />
      <h2 className="text-xl font-semibold">Chat with the CLI you already have</h2>
      <p className="mt-2 text-stone-500 dark:text-stone-400">
        Each message runs your own {p?.name ?? "agent CLI"} on this machine, with the account you signed in to there. No API key, no second subscription, and nothing leaves through this app.
      </p>
      {p && isReady(p) && <p className="mt-4 rounded-full bg-stone-200/60 px-3 py-1 font-mono text-[12px] text-stone-600 dark:bg-stone-800 dark:text-stone-300">{p.version || p.binary} is ready</p>}
    </div>
  );
}
