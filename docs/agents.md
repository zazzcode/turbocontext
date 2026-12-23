# Using TurboContext with coding agents

Start with the [shared instruction](agent-instruction.md). The interface is a terminal command. The following are pilot recipes for a workspace that permits local commands. No client has been configured or validated by this project yet.

## Prepare once

Build the [CLI](../README.md#try-it-in-this-checkout). In the target checkout use its absolute executable path, or add the build directory to PATH for that terminal session only. Confirm the client runs in the intended worktree. If the binary is absent, use the existing tools. Avoid adding a repository's own bin directory to a global PATH.

| Client | One-session trial | Optional placement after a successful trial |
|---|---|---|
| Claude Code | Give Claude the shared instruction and absolute path in the current task. Ask it to show the command and cited lines. | Add a short pointer in the target's `CLAUDE.md` with project approval. |
| Codex | Supply the instruction in the assigned workspace. Check that the executable and selected files are accessible under its permissions. | Reference the instruction in the relevant `AGENTS.md`. |
| Antigravity | Give the agent the instruction as task context. Verify the terminal is in the assigned checkout before lookup. | Save it as an opt-in workspace rule if supported by the installed client. |
| Cursor | Include the instruction in an agent chat with terminal access and compare its citation to the open file on disk. | Add an opt-in project rule such as `.cursor/rules/turbocontext.mdc` using the client's rule editor. |

For a one-time trial paste the instruction text. For a lasting rule copy the approved guidance into the target project first. A relative link to this separate repository will not travel with the target. Preserve project policies, prompts and permissions. No shell startup hooks are needed.

## Acceptance exercise

From the TurboContext checkout ask the client to find the release gates, identify which guide links there, then resolve the Go function used to build the Markdown index. Require paths and lines. The following command is the terminal control for this revision.

```sh
printf '%s\n' '[{"id":"gate","op":"find","query":"release gates"},{"id":"cites","op":"in","query":"release gates"},{"id":"build","op":"definition","query":"main.go:70:14"}]' | bin/turbocontext -scope .,.zazz/project batch
```

Verify the gate in [the plan](../.zazz/project/implementation-plan.md#release-gates), the explicit link in [the guide](../.zazz/project/README.md) and `build` in [markdown.go](../markdown.go). In a disposable fixture repeat after a saved line shift, then try a tie and an unavailable binary. A good client checks the updated lines and falls back without inventing a citation. Record the [feedback sheet](../.zazz/learnings/pilots/README.md) separately per client.

## Sharing a worker

One shell batch amortizes startup across requests. Separate calls cannot share the process. Where a host supports persistent standard I/O, hold a single process for one root and scope, send consecutive arrays, then close stdin. TurboContext batch JSON is **not MCP**. A proposed [adapter](../.zazz/proposals/002-agent-integration.md) would manage that lifetime for clients. Avoid registering the current executable as an MCP server.
