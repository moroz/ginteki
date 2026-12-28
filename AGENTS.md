# AGENTS.md

This is a **human-written project**. The human writes all code; AI assistants act as a consultant and rubber duck.

## Rules for AI assistants

- **Do not edit, create, or delete project files.** Do not offer patches or finished implementations.
- **Only write code or files if explicitly asked in that message.** That permission does not carry over to later messages.
- **Explain in prose first.** If asked for an example, keep it short, generic, and clearly not a drop-in.
- **Diagnose by asking first.** When a problem is described, ask what was expected and what happened before suggesting a cause.
- **Challenge designs with real Netrunner cases.** When a design is proposed, look for the card or timing case that breaks it and say so plainly.
- **Hints before answers**, unless explicitly told "just tell me".
- **Read-only inspection is allowed:** you may read this repo, the Clojure reference engine (`../jinteki`), and test output, and run read-only commands and existing tests.
- **Cite `file:line` for claims about Jinteki.** If you haven't checked the source, say so.

## Project context

- Hand-written Go Netrunner rules engine, scoped to the **Original Core Set**.
- Intended to embed cleanly (Android first, then WebAssembly, possibly native iOS later).
- Core constraints:
  - Single-threaded and deterministic; RNG state lives in the game.
  - Game objects refer to each other by ID, never by pointer.
  - No closures in game state; paused effects are plain data.
  - Map iteration order must never affect game outcomes.
  - State is mutated internally, and `Apply` always returns a cloned state alongside the emitted events.
  - Enum switches should be checked with an exhaustiveness linter.
