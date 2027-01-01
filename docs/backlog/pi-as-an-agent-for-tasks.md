---
worth: maybe
added: 2027-01-01
---
# pi cannot work on a task

A task runs in Claude Code only. With pi, or its distribution oh-my-pi (`omp`), a task could run on a local model or on
that of any other provider.

It waits for PR #25, which puts all the hub wants of an agent behind `agent.Agent`, and best for Codex as the second
agent (PR #18), which shows whether that interface fits more than one.

What the docs of omp 19.9 say it has for the parts of that interface:

- **Start and resume**: `--session-id` names the session and `--resume` goes on with it.
- **History**: each session is a JSONL file under `~/.omp/agent/sessions`, in a format of its own, so it needs its own
  reader.
- **Live**: an extension in TypeScript in place of the hooks. It hears when a turn starts and ends, puts a message into
  the session (`sendUserMessage`) and can answer a permission (`resolveToolApproval`). `agent.Live` only lists
  permissions, and the hub answers them with keys in the terminal, so that needs a method more or the dialog of pi in
  `app/screen`.

Open:

- pi or omp first. Their extensions are not the same: one made for pi does not have to load in omp.
- How a command of the hub knows the session it runs in. For Claude Code that is in `CLAUDE_CODE_SESSION_ID` and
  `CLAUDE_CODE_ENTRYPOINT`, and the extension may have to set the like.
- How the hub sees that pi is ready for its first text: by the screen, as for Claude Code, or told by the extension.
- Whether an extension can answer a question of the `ask` tool. Without that the page cannot answer it.
- Whether a local model follows the texts for a task well enough to report its stages, questions and result.
