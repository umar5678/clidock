import { X } from "lucide-react";
import { useEffect, useState } from "react";
import { ChatView } from "./features/chat/ChatView.tsx";
import { SetupGuide } from "./features/setup/SetupGuide.tsx";
import { Sidebar } from "./features/sidebar/Sidebar.tsx";
import { isReady } from "./lib/types.ts";
import { useChat } from "./state/useChat.ts";

export function App() {
  const chat = useChat();
  const [setup, setSetup] = useState(false);

  // On the first check, if no CLI is ready, open the guide by itself.
  const [greeted, setGreeted] = useState(false);
  useEffect(() => {
    if (greeted || chat.checking || chat.providers.length === 0) return;
    setGreeted(true);
    if (!chat.providers.some(isReady) || location.hash === "#setup") setSetup(true);
  }, [greeted, chat.checking, chat.providers]);

  return (
    <div className="flex h-full">
      <Sidebar chat={chat} onSetup={() => setSetup(true)} />
      <ChatView chat={chat} onSetup={() => setSetup(true)} />
      {setup && <SetupGuide chat={chat} onClose={() => setSetup(false)} />}
      {chat.error && (
        <div role="alert" className="fixed right-4 bottom-4 z-20 flex max-w-md items-start gap-2 rounded-xl border border-red-200 bg-white px-3.5 py-2.5 text-[13px] text-red-800 shadow-lg dark:border-red-500/30 dark:bg-stone-900 dark:text-red-200">
          <p className="min-w-0 flex-1 break-words">{chat.error}</p>
          <button onClick={chat.clearError} title="Dismiss" className="rounded p-0.5 hover:bg-red-100 dark:hover:bg-red-500/20">
            <X className="size-3.5" />
          </button>
        </div>
      )}
    </div>
  );
}
