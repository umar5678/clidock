import { Check, Copy, ExternalLink, RefreshCw, X } from "lucide-react";
import { useState } from "react";
import { copyText } from "../../lib/bridge.ts";
import type { ProviderStatus } from "../../lib/types.ts";
import type { Chat } from "../../state/useChat.ts";

/**
 * How to get a CLI ready. The app sends the user to the vendor's own pages
 * and commands. It has no sign-in form and takes no key.
 */
export function SetupGuide({ chat, onClose }: { chat: Chat; onClose(): void }) {
  return (
    <div className="fixed inset-0 z-10 flex items-center justify-center bg-stone-950/40 p-6 backdrop-blur-[2px]" onClick={onClose}>
      <div role="dialog" aria-label="CLI setup" onClick={(e) => e.stopPropagation()} className="flex max-h-full w-full max-w-2xl flex-col rounded-2xl border border-stone-200 bg-white shadow-xl dark:border-stone-800 dark:bg-stone-900">
        <div className="flex items-start gap-3 border-b border-stone-200 px-5 py-4 dark:border-stone-800">
          <div className="flex-1">
            <h2 className="text-[17px] font-semibold">Your CLIs</h2>
            <p className="mt-0.5 text-[13px] text-stone-500 dark:text-stone-400">
              This app starts the agent CLI that is installed on this machine. You sign in inside that CLI, in your own terminal. The app never sees a password, a token or an API key.
            </p>
          </div>
          <button onClick={onClose} title="Close" className="rounded-lg p-1.5 text-stone-400 hover:bg-stone-100 hover:text-stone-700 dark:hover:bg-stone-800 dark:hover:text-stone-200">
            <X className="size-4" />
          </button>
        </div>

        <div className="space-y-4 overflow-y-auto p-5">
          {chat.providers.map((p) => (
            <ProviderCard key={p.id} p={p} openDocs={chat.openDocs} />
          ))}
        </div>

        <div className="flex items-center gap-3 border-t border-stone-200 px-5 py-3 dark:border-stone-800">
          <p className="flex-1 text-[12px] text-stone-400">Finished a step in the terminal? Check again.</p>
          <button onClick={chat.recheck} disabled={chat.checking} className="flex h-9 items-center gap-2 rounded-lg bg-accent-600 px-3.5 text-[14px] font-medium text-white hover:bg-accent-500 disabled:opacity-60">
            <RefreshCw className={`size-3.5 ${chat.checking ? "animate-spin" : ""}`} /> Check again
          </button>
        </div>
      </div>
    </div>
  );
}

function ProviderCard({ p, openDocs }: { p: ProviderStatus; openDocs(url: string): void }) {
  const signedIn = p.installed && p.loggedIn === "yes";
  return (
    <section className="rounded-xl border border-stone-200 p-4 dark:border-stone-800">
      <div className="mb-3 flex items-center gap-2">
        <h3 className="font-medium">{p.name}</h3>
        {p.experimental && <span className="rounded bg-stone-200/70 px-1.5 py-px text-[11px] font-medium text-stone-600 dark:bg-stone-800 dark:text-stone-300">experimental</span>}
        {signedIn && <span className="ml-auto flex items-center gap-1 text-[13px] text-emerald-600 dark:text-emerald-400"><Check className="size-3.5" /> Ready</span>}
      </div>

      <ol className="space-y-3 text-[14px]">
        <Step n={1} done={p.installed} title={p.installed ? "Installed" : `Install ${p.name}`}>
          {p.installed ? (
            <p className="font-mono text-[12px] break-all text-stone-500">{[p.version, p.path].filter(Boolean).join(" · ")}</p>
          ) : (
            <>
              <p className="text-stone-500 dark:text-stone-400">Follow the vendor's install guide. It has the current command for your system.</p>
              <DocsButton onClick={() => openDocs(p.installUrl)}>Open the official install guide</DocsButton>
            </>
          )}
        </Step>
        <Step n={2} done={signedIn} title={signedIn ? "Signed in" : p.installed && p.loggedIn === "unknown" ? "Sign in, if you have not yet" : "Sign in, in your terminal"}>
          {!signedIn && (
            <>
              <p className="text-stone-500 dark:text-stone-400">Run this in a terminal and finish the steps it shows:</p>
              <Command text={p.loginCommand} />
              <DocsButton onClick={() => openDocs(p.authUrl)}>Official sign-in help</DocsButton>
            </>
          )}
        </Step>
      </ol>
      {p.experimental && <p className="mt-3 text-[12px] text-stone-400">This adapter follows the vendor's docs. No one has run it against the live CLI yet, so expect rough edges and report what you find.</p>}
    </section>
  );
}

function Step({ n, done, title, children }: { n: number; done: boolean; title: string; children: React.ReactNode }) {
  return (
    <li className="flex gap-3">
      <span className={`mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full text-[11px] font-semibold ${done ? "bg-emerald-500 text-white" : "bg-stone-200 text-stone-600 dark:bg-stone-800 dark:text-stone-300"}`}>
        {done ? <Check className="size-3" /> : n}
      </span>
      <div className="min-w-0 flex-1 space-y-1.5">
        <p className={done ? "text-stone-500" : "font-medium"}>{title}</p>
        {children}
      </div>
    </li>
  );
}

function Command({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <div className="flex items-center gap-2 rounded-lg bg-stone-900 py-1.5 pr-1.5 pl-3 font-mono text-[13px] text-stone-100">
      <span className="text-stone-500 select-none">$</span>
      <code className="flex-1">{text}</code>
      <button
        onClick={() => copyText(text).then(() => { setCopied(true); setTimeout(() => setCopied(false), 1500); })}
        className="flex h-7 items-center gap-1.5 rounded-md px-2 font-sans text-[12px] text-stone-300 hover:bg-stone-700"
      >
        {copied ? <Check className="size-3.5" /> : <Copy className="size-3.5" />} {copied ? "Copied" : "Copy"}
      </button>
    </div>
  );
}

function DocsButton({ onClick, children }: { onClick(): void; children: React.ReactNode }) {
  return (
    <button onClick={onClick} className="flex items-center gap-1.5 text-[13px] font-medium text-accent-600 hover:underline dark:text-accent-400">
      {children} <ExternalLink className="size-3.5" />
    </button>
  );
}
