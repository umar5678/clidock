import { memo } from "react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import { openExternal } from "../lib/bridge.ts";

/** Renders the agent's markdown. Raw HTML in the text is not rendered. */
export const Markdown = memo(function Markdown({ text }: { text: string }) {
  return (
    <div className="prose prose-stone dark:prose-invert prose-pre:my-3 prose-pre:rounded-lg prose-pre:bg-stone-900 prose-pre:text-[13px] prose-code:before:content-none prose-code:after:content-none prose-code:rounded prose-code:bg-stone-200/60 prose-code:px-1 prose-code:py-0.5 prose-code:text-[0.86em] prose-code:font-medium dark:prose-code:bg-stone-800 [&_pre_code]:bg-transparent [&_pre_code]:p-0 prose-p:leading-relaxed prose-headings:font-semibold max-w-none text-[15px] break-words">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={{
          a: ({ href, children }) => (
            <a
              href={href}
              onClick={(e) => {
                e.preventDefault();
                if (href) openExternal(href);
              }}
            >
              {children}
            </a>
          ),
        }}
      >
        {text}
      </ReactMarkdown>
    </div>
  );
});
