# Architecture

## The rule

Dependencies point inward. `core` imports only the standard library. Every other package imports `core`. No package imports its sibling.

```
main.go                      builds every part and joins them (composition root)
internal/
  core/                      types, ports, the context policy        imports: stdlib
  chat/                      use cases: create, send, stop           imports: core
  providers/claude/          adapter for the `claude` CLI            imports: core, procrun
  providers/codex/           adapter for the `codex` CLI             imports: core, procrun
  providers/procrun/         start a process, read lines, stop it    imports: stdlib
  storage/fsstore/           conversations as plain files            imports: core
  desktop/                   the Wails binding                       imports: core, chat, wails
  e2e/                       live test of the real parts joined
frontend/src/
  lib/                       types, the Wails bridge, the reply fold (no React)
  state/useChat.ts           all window state, the only caller of the backend
  features/                  chat, sidebar, setup (components, no backend calls)
```

| If you want to | Change | Nothing else changes because |
| --- | --- | --- |
| Add a CLI | one new package under `providers/`, one line in `main.go` | `chat` sees only `core.Agent` |
| Store in SQLite | one new package under `storage/`, one line in `main.go` | `chat` sees only `core.Store` |
| Move to Wails v3, a web server or a TUI | replace `desktop/` | it holds no rules, only translation |
| Change when a session is resumed | `core.ContextPolicy` | it is a pure function with table tests |

## The ports

All four are in `internal/core`.

| Port | Says | Real part | Test part |
| --- | --- | --- | --- |
| `Agent` | `Info`, `Status`, `Run(ctx, request, emit)` | `claude.Agent`, `codex.Agent` | `fakeAgent` in `chat` tests |
| `Store` | conversations, turns, the brief | `fsstore.Store` | `fsstore` on a temp folder |
| `Sink` | `Publish(conversationID, event)` | `desktop.App` | a slice in tests |
| `Clock` | `Now()` | the system clock | a clock the test moves |

## One turn

1. The UI calls `Send(id, text)`. The service saves the user turn and returns it. The reply runs in a goroutine.
2. `ContextPolicy.Decide` picks: resume the CLI session, or start a new one.
3. For a new session, the service builds the seed: the brief, then recent turns word for word, then the new message. If the brief does not cover the older turns, one tool-less CLI call folds them in first.
4. The adapter starts the CLI. The prompt goes on stdin, so it does not show in the process list.
5. The adapter turns each line of the CLI's output into a `core.Event`. The service folds events into blocks and passes each one to the `Sink`.
6. The service saves the assistant turn and the session pointer, then sends `end`. `end` is always the last event, and the turn is on disk before it is sent.

Rules that hold in that flow:

- A session is resumed only if it saw every earlier turn, belongs to the same CLI, and was used inside the resume window. Otherwise the transcript seeds a new one.
- A stopped or failed turn drops the session pointer. A session that missed part of a turn is not trusted.
- A failed resume is retried once as a new session, and the user does not see the first failure.
- Stop ends the whole process group, so a command the agent started ends too.

## Events

Every adapter emits the same events, and nothing above an adapter sees a CLI's own format.

`session` · `text_delta` · `thinking` · `tool_start` · `tool_end` · `denied` · `notice` · `done` · `error` · `end`

An error carries a code: `not_installed`, `not_logged_in`, `resume_failed`, `provider_error`.

The same fold from events to blocks exists twice: `accumulator` in `internal/chat` (what is saved) and `applyEvent` in `frontend/src/lib/live.ts` (what is on screen while streaming). If you change one, change the other. Both have tests.

## Credentials

The app has no code path that reads one. To find out if the user is signed in, the Claude adapter runs `claude auth status` and reads one boolean from its output. The account fields in that output are dropped inside the same function.

A desktop app does not inherit the PATH of your shell, so a CLI installed through nvm or similar is not found by a plain lookup. `procrun.Find` then asks your login shell (`$SHELL -lic 'command -v claude'`), and then checks the usual folders.

## Adding a CLI

1. Make `internal/providers/<name>/` with a type that implements `core.Agent`.
2. Keep parsing in a pure function (bytes in, events out), and test it with a recording of the real CLI.
3. Map `core.ModeRead` and `core.ModeEdit` to the CLI's own flags. Never map either to a flag that skips permissions.
4. Honour `TurnRequest.NoTools`: a plain answer, no tools, no MCP servers, no hooks, no saved session. The brief writer uses it. Add a test that fails if a NoTools flag goes missing, as `TestNoToolsArgs` does for Claude.
5. Add the adapter to the `Agents` list in `main.go`.

## Known gaps

| Gap | Detail |
| --- | --- |
| Codex NoTools | `--sandbox read-only --ephemeral` is not tool-less: Codex can still run shell commands that only read. No no-tools flag is verified yet. |
| Codex | From the docs only. Unknown: whether `codex exec resume <id>` accepts the flags after it, and the output of `codex login status`. Run it once and fix what differs. |
| Windows | Every package but the window cross-compiles for Windows. The app itself was never built or run there. A CLI installed as a `.cmd` shim may need `cmd /c`. |
| Approvals in the chat | Needs the CLI's two-way stream (`--input-format stream-json`) so the window can answer a permission request. One long process per turn replaces the stdin prompt. |
| Brief quality | The brief is one model call with a fixed prompt. It has a live test for one fact, not an eval. |
| Streaming | Markdown re-renders on each delta. Fine at chat length, slow on a 5,000 line reply. |
