# Clidock

Dock the agent CLI into any app.

If you have Claude Code or Codex, you already pay for an agent. Clidock lets a local app use it: an app you build for yourself, or one you ship to people who have their own CLI. The app calls one Go function, `agent.Run`, and gets back streamed text, the tools the agent ran and the ones it was refused. The CLI brings its own tools, skills and MCP servers, so the app gets an agent that reads and edits files, not a text box. No API key, no backend, no AI bill of your own.

```go
err := claude.New().Run(ctx, core.TurnRequest{
	Prompt:    "Categorise the new rows in bank-2026-12.csv",
	Workspace: "/home/you/books",
	Mode:      core.ModeEdit,
}, func(e core.Event) { /* text_delta, tool_start, tool_end, denied, done ... */ })
```

The pattern: the app owns a folder of plain files and hands it to the CLI as the workspace. The agent edits the files with its own tools. The app redraws them. A bookkeeping app, a freelancer CRM or an interview coach built this way needs no server and no AI subscription of its own. More in [docs/IDEAS.md](docs/IDEAS.md).

Page with a live demo: [umarfarooq.io/clidock](https://umarfarooq.io/clidock)

## The first app: a chat window

This repo ships one app on the core, to prove it: a desktop chat for Claude Code and Codex, in Go with Wails and React.

![A read only chat in Clidock. Claude Code read the file, found the bug, and its edit was refused and shown.](docs/clidock-light.png)

Each message starts your CLI in the chat's workspace folder and shows the reply as it streams: text, the tools it ran, the ones it was refused. No account with us. There is no "us". It is a local app and a folder of files.

```
you type  ->  the app starts `claude -p` in your workspace folder  ->  the CLI streams JSON
          <-  text, tool cards and denials render as they arrive   <-
```

The core lives inside this repo for now. Splitting it into its own Go module, so any app can import it, is on the roadmap in [docs/IDEAS.md](docs/IDEAS.md).

## What it does not do

It never signs you in. It has no login form, reads no token, stores no key, and makes no network call of its own. If a CLI is missing or signed out, the app shows the vendor's install page and the vendor's login command, and you run that in your own terminal.

You use each CLI under its vendor's terms, with your own account. Read them if you plan to build a product on this.

## Status

| Part | State |
| --- | --- |
| Claude Code adapter | Works. Tested against Claude Code 2.1.325 on Linux, including resume and a lost session. |
| Codex adapter | Experimental. Written from the Codex docs. Not yet run against a live `codex`. |
| Linux | Built and run. |
| Windows, macOS | The code is there (`os_windows.go`). Nobody has built or run it yet. |
| Approving a tool call from the chat | Not built. A call that needs approval is denied and shown. Use "Can edit" for file edits. |

## Download

Linux on x86-64. It needs glibc 2.34 or newer (Ubuntu 22.04, Debian 12, Fedora 35 or later) and the WebKitGTK 4.1 runtime, which pulls in GTK 3.

```bash
sudo apt install libwebkit2gtk-4.1-0        # Fedora: sudo dnf install webkit2gtk4.1
curl -LO https://github.com/umar5678/clidock/releases/latest/download/clidock-linux-amd64.tar.gz
tar -xzf clidock-linux-amd64.tar.gz
./clidock/clidock
```

Then sign in once, in your own terminal: `claude auth login` or `codex login`. Each release lists the SHA-256 of the tarball. There is no Windows or macOS build yet.

## Build and run

You need Go 1.26, Node 24 with pnpm, and on Linux the GTK 3 and WebKitGTK 4.1 development packages (`libgtk-3-dev libwebkit2gtk-4.1-dev` on Debian and Ubuntu).

```bash
./build.sh
./build/bin/clidock
```

Then, in your own terminal, once:

```bash
claude auth login      # or: codex login
```

## How a conversation keeps its context

Most chat wrappers keep one long CLI session and resume it forever. That gets slow and expensive: a session resumed after hours pays for its whole transcript again, because the provider's prompt cache has expired.

This app treats the CLI session as a cache and its own transcript as the truth.

- Each message is one short process. Nothing stays running between messages.
- If you reply within 45 minutes, the app resumes the CLI's own session. The cache is warm, so that is the cheap path.
- If you come back later, the app starts a new session and gives it a brief (goal, decisions, facts, what is open) plus the last few turns word for word. You carry on as if you never left.
- If the CLI has lost the session, the app falls back to the same seeding and says nothing.
- Because the context is the app's, you can switch a conversation from Claude to Codex mid-way and the new CLI gets the same context.

A conversation is three plain files under `~/.config/clidock/conversations/<id>/`: `conversation.json`, `turns.jsonl`, `brief.md`. Copy the folder to back it up. Delete it to forget it.

## What the agent can do

| Mode | Claude Code flags | Effect |
| --- | --- | --- |
| Read only (default) | `--permission-mode manual --permission-prompts none` | Reads files. Anything that needs approval is denied, and the chat shows what and why. |
| Can edit | `--permission-mode acceptEdits --permission-prompts none` | Also creates and edits files in the workspace folder. |

There is no mode that skips permissions, and a test fails if one appears.

Your CLI loads its usual setup in the workspace folder: `CLAUDE.md`, skills, MCP servers, hooks. That is the point. Note that Claude Code skips its workspace trust dialog in non-interactive mode, so only point a chat at a folder you trust.

## Tests

```bash
go test ./...                    # 23 tests, no network, no CLI needed
CLIDOCK_LIVE=1 go test ./...      # plus 2 tests on the real claude: 5 short turns on a small model
(cd frontend && pnpm test)
```

The parser test replays a recording of a real Claude Code turn. The live end-to-end test sends a message, moves the clock forward five hours, and checks that a brand new session still knows what was said.

## Layout

Design and rules: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). What to build on top of this: [docs/IDEAS.md](docs/IDEAS.md).

## License

MIT. See [LICENSE](LICENSE).
