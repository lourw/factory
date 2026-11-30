---
name: factory-feature
description: Turn an idea or a bug report into factory-ready work (spec with testable acceptance criteria, sized tasks with packets) using the `factory` CLI, or refresh stale task packets. Use when the user wants to add, plan, report, or queue work for `factory run`, check the factory queue, or fix stale packets. Also sets up a repository for the factory (gate commands and code map) when the user asks to init or set up factory.
---

# factory-feature

`factory` is a local work queue plus an autonomous implementer. You write features; `factory run` builds them with agents (builder, verifier, overseer), one task per session, and squash-merges finished features into a `factory` branch that the user lands with `factory land`. The builder **reads only its task packet**: packet quality decides success.

## Modes
- **Feature, full plan** (default when you can read the codebase): spec, tasks, and a complete packet for every task; the scheduler skips its plan job.
- **Bug**: same flow; investigate the cause first, then follow `factory internal template bug-flow`.
- **Quick** (only when asked): spec plus one-line tasks with hints.
- **Queue** (status, needs-you, stale work): `factory internal template queue`.
- **Refresh**: fix packets gone stale after merges: `factory internal template refresh`.
- **Init**: repo setup: `factory init` if `factory board` says no factory db, then `factory internal template init`.
- **Retro**: refresh the code map and lessons after merges (or on `map stale`): `factory internal template retro`.

Decide feature vs bug from the wording ("broken", "crashes", "wrong", "regression" → bug); ask if unclear.

## 1. Interview (brief)
Ask only what changes what gets built: scope edges, behavior on errors, what's out of scope. Two rounds at most. Record your defaults as assumptions.

## 2. Research, then import the whole plan
Research narrowly (symbols, relevant windows); run `factory stale` first if the feature builds on recently merged work. Then write header, spec, and every task with its packet in one call:
```sh
factory import - --ready <<'EOF'
title: Add rate limiting to the public API
kind: feat
scope: api
prio: 2
requires: 12
=== spec
## Problem
<who is affected, what's wrong today: 2-4 sentences>
## Acceptance criteria
- **AC1**: GET /x past 100 requests/minute returns 429
- **AC2**: 429 responses carry Retry-After
## Out of scope
- ...
## Assumptions
- ...
=== T1: Add token-bucket limiter in src/api/middleware/ratelimit.ts [covers AC1]
## Goal
...
## Read first (only these; use the line ranges)
- `src/api/middleware/auth.ts:10-64`: middleware shape to copy
## Do
- ...
## Verify
- Add test `rejects the 101st request within a minute` in `src/api/middleware/ratelimit.test.ts`
## Constraints
- ~80 lines across 2 files; don't touch: ...
=== T2: Return Retry-After on 429 responses [covers AC2] [deps T1]
...
EOF
```
- **Header**: `title` (imperative), `kind` feat|fix|chore|refactor|perf|test|docs|build|ci, `scope` (short area), `prio` 1 (urgent)..4, `requires` (optional: comma-separated ids of items that must merge first; omit when none). Kind and scope become the conventional commit.
- **ACs**: each checkable by an automated test. Write `**ACn**:` exactly; the CLI parses it.
- **Tasks**: as granular as you can (see "Granularity"). The line budget is a ceiling, not a target: ≤80 changed lines on opencode, ≤200 on claude (`factory internal config` → effective budget). Repo stays green after each task. Cover every AC, risky work first, `[deps]` only for real dependencies.
- **Packets** (`factory internal template task` shows the skeleton): ≤120 lines, self-contained (covered ACs are injected). Refs with line ranges (`path:A-B`) or symbols (`path (fn)`); `factory stale` tracks them. Name the exact test, its file, the pattern to copy, and what's out of scope.
  - **opencode**: full detail: line-ranged reads, step-by-step Do.
  - **claude**: may be lighter: goal, the behaviour the ACs need, key file refs, the test to add, constraints.
- **Quick mode:** task blocks with no body, titles as strong hints (area, files, pattern); the overseer writes the packets.

### Granularity (default: split)
Small units build reliably; large ones fail, get rescoped, and end up needing you.
- **One concern per task**: one function, type or file plus its test. If the title needs "and", or the task could fail for two unrelated reasons, split it.
- **Small features**: 1–2 tasks per item, 3 at most. Bigger requests become several items, each a shippable slice with its own spec, ACs and commit (e.g. "shared helper", then one item per command).
- **Layer it**: foundation items (new package or helper) first; each consumer gets its own item and declares its prerequisites with `requires: <ids>` in the import header (or `factory set <id> --requires 4,6` for an existing item). `--ready` every fully planned item; `factory run` starts each one once its requirements merge, including later in the same run.
- **ACs per item**: 1–3. More ACs usually means the item should split.
- When unsure whether to split, split. Tell the user the waves: which items start now and which wait on which `requires`.

## 3. Check
```sh
factory cat plan <id>  # tasks, AC coverage, every packet: read it like the builder would
```
If `--ready` complained, the item still exists: fix it with `write spec|task <id> ...` or `task-add`, then `factory ready <id>`; tell the user it's queued for `factory run`.

