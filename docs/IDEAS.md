# What to build on this

The reusable part is not the chat window. It is `core.Agent` plus the adapters and the context policy: about 1,250 lines of Go that turn "a CLI the user already pays for" into a function any local app can call. `Run(request, emit)`, and the app gets streamed text, tool calls and a session that survives a break.

So the pattern is: a small desktop app that owns a folder of plain files, and hands that folder to the user's own CLI as the workspace. The app draws the files. The agent edits them. No backend, no API bill, no accounts.

## Apps where this replaces a paid AI feature

| App | The folder holds | The agent does |
| --- | --- | --- |
| Interview practice (Capability) | question sets, transcripts of your answers, a ledger | writes the next interview from your weak spots, grades a transcript against a rubric |
| Personal workspace | notes, tasks, a decisions log | files a brain dump into the right notes, drafts the weekly review from the task log |
| Inbox triage | exported mail or pasted threads | drafts replies in your voice, extracts tasks into the task file |
| Reading notes | PDFs and highlights | answers questions with the page it found the answer on, writes the summary note |
| Bookkeeping for one person | CSV bank exports, a categories file | categorises new rows, explains what it was unsure of |
| CRM for a freelancer | one markdown file per client | writes the follow-up, updates the status line after you paste a call note |
| Content desk | drafts, a style file, past posts | rewrites to the style file, makes the five variants |

Each of these is sold today as a monthly AI SaaS. With this model the user's existing CLI subscription pays for all of them.

## The "clone and tell Claude what you want" template

A starter repo that is this architecture with the chat feature removed and a `CLAUDE.md` that explains the layers. A person clones it, opens their CLI in it and says "make me a habit tracker that reviews my week". The instructions tell the agent where a feature goes: a file format in the workspace folder, a use case in the service, a screen in `features/`. The agent never touches `core` or the adapters.

What makes that work, in order of need:

1. Extract `core`, `providers/` and the context policy into their own Go module, so an app imports it and updates it.
2. An MCP server inside the app for the things that are not files: "open this note", "show this diff", "add a row to the view". The CLI calls it as a tool. This is how the agent drives the app's UI.
3. A `CLAUDE.md` with one worked feature, so the agent copies a real pattern and not a description of one.

## Next sprints for this repo, in order

1. Run the Codex adapter against a live `codex` and fix what the docs got wrong.
2. Build on Windows. Fix process stop and `.cmd` shims.
3. Approve or deny a tool call from the chat (two-way stream).
4. The in-app MCP server.
5. Split the module out, then cut the template repo.
