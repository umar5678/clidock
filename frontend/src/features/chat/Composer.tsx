import { ArrowUp, Square } from "lucide-react";
import { useEffect, useRef, useState } from "react";

interface Props {
  running: boolean;
  disabled: boolean;
  placeholder: string;
  onSend(text: string): void;
  onStop(): void;
}

/** The message box. Enter sends, Shift+Enter makes a new line. */
export function Composer({ running, disabled, placeholder, onSend, onStop }: Props) {
  const [text, setText] = useState("");
  const box = useRef<HTMLTextAreaElement>(null);

  // Grow with the text, up to a third of the window.
  useEffect(() => {
    const el = box.current;
    if (!el) return;
    el.style.height = "auto";
    el.style.height = `${Math.min(el.scrollHeight, window.innerHeight / 3)}px`;
  }, [text]);

  const submit = () => {
    const t = text.trim();
    if (!t || running || disabled) return;
    onSend(t);
    setText("");
  };

  return (
    <div className="flex items-end gap-2 rounded-2xl border border-stone-300 bg-white p-2 shadow-sm focus-within:border-accent-500 dark:border-stone-700 dark:bg-stone-900">
      <textarea
        ref={box}
        rows={1}
        autoFocus
        value={text}
        disabled={disabled}
        placeholder={placeholder}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
            e.preventDefault();
            submit();
          }
        }}
        className="max-h-[33vh] min-h-9 flex-1 resize-none bg-transparent px-2 py-1.5 outline-none placeholder:text-stone-400 disabled:cursor-not-allowed"
      />
      {running ? (
        <button onClick={onStop} title="Stop the reply" className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-stone-800 text-white hover:bg-stone-700 dark:bg-stone-200 dark:text-stone-900 dark:hover:bg-white">
          <Square className="size-3.5 fill-current" />
        </button>
      ) : (
        <button onClick={submit} disabled={disabled || !text.trim()} title="Send" className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-accent-600 text-white hover:bg-accent-500 disabled:bg-stone-200 disabled:text-stone-400 dark:disabled:bg-stone-800 dark:disabled:text-stone-600">
          <ArrowUp className="size-4" />
        </button>
      )}
    </div>
  );
}
