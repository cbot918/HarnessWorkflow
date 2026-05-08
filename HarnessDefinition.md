# Harness Definition

A living reference document. Each section is written as a new concept is learned and practiced.

---

## §1 — Vocabulary and Definitions

*(Written in Step 1: the baseline, single-agent session. No orchestration yet — just learning the words.)*

### Harness

An **orchestration layer** that sits above individual AI agents. It decides *what* to do, *who* does it, *when* to dispatch them, and *how* to combine their results. The harness itself does not write code or make design decisions — it coordinates agents that do.

Think of a harness like a project manager who never touches the keyboard: they break down goals, assign work, check results, and handle blockers.

### Orchestrator

The **central controller** of a harness. It holds the shared state of a task (what has been done, what is pending, what failed) and is the only entity that talks to all subagents. Subagents never talk to each other directly — everything routes through the orchestrator.

> Rule: The orchestrator holds state. Subagents are stateless.

### Subagent

A **specialized worker** spawned by the orchestrator to do one specific job. Each subagent:
- Receives a self-contained prompt (no conversation history)
- Reads only the files relevant to its task
- Returns a structured result to the orchestrator
- Is then discarded (stateless)

Subagents map to **roles** (PM, Engineer, QA). The role determines what the subagent is allowed to do.

### Task

A **discrete unit of work** with clear inputs and outputs. A good task has:
- A single clear goal
- Explicit acceptance criteria (how you know it's done)
- Declared dependencies (which other tasks must finish first)
- A role assignment (which subagent type handles it)

Tasks with no dependencies on each other can run **in parallel**. Tasks that depend on earlier results must run **sequentially**.

### Dispatch

The act of **sending a task to a subagent**. Dispatch involves:
1. Selecting the right subagent role
2. Building a self-contained prompt (task + acceptance criteria + relevant files only)
3. Spawning the subagent (e.g., via Claude Code's `Agent` tool)
4. Waiting for the result (or not, if dispatching in parallel)

Dispatch is where cost control happens. A bloated dispatch prompt = expensive subagent run.

### Context Boundary

The **border around what a subagent is allowed to see**. Each dispatch should cross only the minimum context needed:
- The task description and acceptance criteria
- The 2–5 files directly relevant to the task
- The project's CLAUDE.md (architecture reference)
- The output of any tasks this one depends on

Everything else — other tasks, other files, conversation history — stays on the orchestrator's side of the boundary. This is the single biggest lever for controlling cost.

### Aggregation

The **collection and synthesis of subagent results** by the orchestrator. After subagents finish, the orchestrator:
1. Checks results against acceptance criteria (or delegates to QA)
2. Resolves conflicts if parallel agents touched overlapping areas
3. Decides the next action: proceed, retry, escalate, or abort

---

## Step 1 Observation

Building the project scaffold as a single agent (no harness):
- One agent read requirements, made all design decisions, wrote all files, and ran all checks
- Fast for a small scaffold, but the agent held the *entire project context* at all times
- As the project grows, this gets expensive: every response carries everything

**The harness problem this creates:** A single agent building a 10-feature app accumulates context proportional to every previous feature. By feature 8, most of each prompt is context that feature 8 doesn't need. A harness solves this by giving each subagent only its slice.

---

*Next: §2 — Task Decomposition and the PM Role (Step 2)*

---

## §2 — Task Decomposition and the PM Role

*(Written in Step 2: first real harness dispatch. The PM subagent planned the auth feature.)*

### Why Decompose?

A goal like "add user authentication" is too large to dispatch to a single Engineer subagent. It requires multiple files, touches both backend and frontend, has internal dependencies (the session store must exist before the middleware can use it), and contains tasks that can safely run in parallel (both T1 and T2 have no dependencies).

Decomposition turns one vague goal into a **dependency graph of concrete tasks**, each of which is:
- Small enough for one subagent to complete in isolation
- Specific enough that a QA agent can verify it without asking questions
- Aware of its dependencies so the orchestrator knows the execution order

### The PM Role

The PM subagent is the only agent that **reads the feature request and writes the plan**. It is explicitly forbidden from writing code. This constraint is important:

- A planning agent costs very few tokens — it reads one feature description and CLAUDE.md, then outputs structured markdown.
- By separating planning from implementation, the plan becomes a **reusable contract**. The Engineer agents that execute T1 and T2 never need to re-derive the plan.
- The PM's acceptance criteria become the QA agent's checklist. The PM writes criteria once; QA uses them without re-reading the original feature request.

### What a Good PM Output Looks Like

The PM produced 7 tasks for auth. Each task has:

| Field | Purpose |
|-------|---------|
| Role | Which subagent type handles this (always Engineer for now) |
| Description | What to build — specific enough that the Engineer needs no other context |
| Acceptance Criteria | Testable checkboxes the QA agent will verify |
| Files to create/modify | Exact paths — no guessing |
| Depends on | Which task IDs must finish first |
| Complexity | XS/S/M/L — helps the orchestrator estimate cost before dispatch |

### The Dependency Graph Pattern

The auth plan's dependency graph reveals three **parallel execution groups**:

```
Level 0 (no deps, run in parallel): T1, T2, T6
Level 1 (needs level 0):            T3 (needs T1+T2), T4 (needs T2)
Level 2 (needs level 1):            T5 (needs T3+T4), T7 (needs T6)
```

The orchestrator uses this graph to maximize parallelism: dispatch T1, T2, and T6 simultaneously. Wait for all three. Then dispatch T3 and T4 simultaneously. And so on.

This is the core ROI of a harness: **tasks that don't depend on each other don't need to wait for each other**.

### Cost Observation from Step 2

The PM subagent dispatch cost:
- **Input:** PM system prompt + feature description + CLAUDE.md = ~1,600 tokens
- **Output:** Full 7-task plan = ~1,100 tokens
- **Total:** ~2,700 tokens for the entire planning phase

A naive single-agent approach — where the same Claude session also reads the existing code, writes all 7 tasks, re-reads them for coherence, and starts implementing — would have accumulated far more context before producing anything useful. The PM produces a plan that every subsequent dispatch can use as its source of truth, without re-reading the feature description.

### PM Prompt Design Principles

Looking at `harness/prompts/pm.md`, the key design decisions:

1. **Role constraint at the top.** "You do not write code." Stated first, not buried.
2. **Structured output format.** The PM outputs a specific markdown schema. This makes the orchestrator's job of parsing and dispatching tasks mechanical rather than interpretive.
3. **Testability requirement on criteria.** "Write criteria that a QA agent can check by reading files and running `go test`." This forces the PM to think like QA, catching vague acceptance criteria before they become ambiguous QA results.
4. **No testing tasks.** Testing is part of every Engineer task (TDD). A separate testing task would create a false dependency and slow down the pipeline.

---

*Next: §3 — Dispatch and Context Minimization (Step 3)*

---

## §3 — Dispatch and Context Minimization

*(Written in Step 3: first Engineer dispatch. T1 — user store — implemented via a single self-contained agent.)*

### What Dispatch Actually Looks Like

The Engineer subagent for T1 received exactly this context:

| What | Content |
|------|---------|
| System prompt | `harness/prompts/engineer.md` — role rules, TDD workflow, output format |
| Architecture ref | The project's CLAUDE.md — module name, file patterns, store conventions |
| Files to read | `go.mod` — one file, just to confirm module name and available deps |
| Task | T1 description + 8 acceptance criteria checkboxes + file paths |

That is the entire context boundary. The agent received:
- No knowledge of T2, T3, T4, T5, T6, T7
- No knowledge of the overall auth feature
- No conversation history from Steps 1 or 2
- No other project files

Yet it produced a complete, correct, tested implementation in ~14,000 tokens total.

### Why Context Minimization Matters

Context tokens are not just a cost — they are a **quality risk**. A large context gives the model more opportunities to be distracted by irrelevant information, to over-fit its design decisions to other tasks it wasn't asked to do, or to produce code that works but doesn't match the declared file paths.

The Engineer prompt's Rule 1 makes this explicit: *"Implement only this task. Do not add features, refactor surrounding code, or touch files not listed in 'Files to create/modify.'"*

This rule isn't politeness — it's the contract that makes parallelism safe. If T1 and T2 agents both ran simultaneously but each could modify any file, they might conflict. Because each agent's scope is locked to its declared files, parallel dispatch is safe by construction.

### What the Engineer Produced — and What It Didn't

The Engineer wrote clean, idiomatic Go that matches the project's store pattern exactly:

```go
type UserStore struct {
    mu      sync.RWMutex
    byID    map[string]User
    byEmail map[string]string  // email → ID (O(1) lookup, no struct duplication)
}
```

Notice what it *didn't* do:
- It didn't add HTTP handlers (not its task)
- It didn't create a global variable (the project uses struct injection)
- It didn't add any dependency beyond what the acceptance criteria required (bcrypt, uuid)
- It didn't write a README or add comments beyond what was needed

This is the **minimal footprint** principle. A subagent that does exactly its task and nothing more is safe to run in parallel with other subagents.

### TDD in a Harness Context

The Engineer prompt mandates TDD: write the test file first, run it (expect red), then write the implementation, then run again (expect green). This serves two purposes:

1. **Quality gate before the QA agent.** The Engineer self-validates. By the time the QA agent receives the output, tests are already green. QA then checks the *criteria* (did the right things get tested?) rather than re-running basic correctness checks.

2. **Failure is surfaced at the cheapest point.** If the implementation is wrong, the Engineer discovers this during its own run — not after the orchestrator has already dispatched downstream tasks that depend on it.

### The Engineer Prompt Design

Looking at `harness/prompts/engineer.md`, the key design decisions:

- **Role and scope declared first.** "You implement exactly one task." The agent cannot rationalize scope creep.
- **Mandatory TDD workflow with explicit step numbers.** Not a suggestion — "Do not skip steps." An LLM given a numbered list will follow it.
- **Structured output format.** The Engineer's report (PASS/FAIL, files modified, test output) is machine-parseable by the orchestrator. The QA agent in the next step will read this report as its input.
- **"No conversation history" acknowledged explicitly.** The agent is told this is intentional, so it doesn't try to ask for missing context or wonder about other tasks.

### Cost Observation from Step 3

The Engineer agent dispatch:
- **Input tokens:** ~3,200 (system prompt + CLAUDE.md + task + go.mod)
- **Output tokens:** ~1,100 (test file + implementation + report)
- **Total:** ~14,343 tokens (including tool calls for file writes and test runs)

Compare to what a naive single-agent session would carry by this point in the project: the entire conversation history from scaffolding (Step 1) plus the PM planning session (Step 2) plus the full auth plan — easily 15,000–20,000 tokens of *context* before the Engineer even starts writing. The harness approach gives the Engineer a clean slate of ~3,200 tokens of input. The savings compound with every additional task.

---

*Next: §4 — Validation and the QA Loop (Step 4)*

---

## §4 — Validation and the QA Loop

*(Written in Step 4: first QA dispatch. T2 session store and T3 auth handlers implemented; QA validated T3 against all 10 acceptance criteria.)*

### Why a Separate QA Agent?

After the Engineer reports PASS, it's tempting to trust that and move on. But the Engineer is judging its own work against its own interpretation of the criteria. Two failure modes exist:

1. **The test exists but doesn't test the right thing.** A test named `TestRegister_MissingEmail` might not actually assert a 400 — it might just not crash. The Engineer, focused on making tests green, may miss this.
2. **The criterion was misread.** "Password hash never appears in response" requires actively checking the response body for the `password_hash` key — not just that the handler doesn't explicitly include it.

The QA agent is independent. It reads the same criteria the PM wrote and the same code the Engineer produced, but with no loyalty to either. It checks what the code *actually does*, not what the Engineer *claimed* it does.

### The QA Agent's Role

The QA agent does three things the Engineer cannot objectively do for itself:

| Action | Why Engineer can't self-verify |
|--------|-------------------------------|
| Re-run tests independently | Engineer already ran them; QA confirms from a clean state |
| Check the *test file* for criterion coverage | Engineer knows what it tested; QA checks what should have been tested |
| Scan for forbidden patterns (e.g., no password in response) | Engineer may have added it without noticing |

In Step 4, QA caught nothing — the Engineer's output was clean. But the QA check on criterion 9 ("password hash never in any JSON response") required reading `auth_handler.go` and tracing the `userResponse()` helper to confirm it only projects 3 fields. That check cannot be done by running tests alone.

### The Retry Loop

When QA returns FAIL, the orchestrator follows this pattern:

```
Engineer output
    │
    ▼
QA check ──► PASS ──► proceed to next task
    │
    FAIL
    │
    ▼
Re-dispatch Engineer with:
  - Original task + acceptance criteria
  - QA report (failures section only — not the full QA report)
  - Files to fix
    │
    ▼
QA check again ──► PASS ──► proceed
    │
    FAIL (2nd time)
    │
    ▼
Escalate to orchestrator (human or PM agent)
```

**Key design:** When re-dispatching the Engineer, pass only the QA *failures section* — not the full QA report, not the original conversation. This keeps the retry context small. The Engineer already read the task in its first dispatch; it only needs to know what was wrong.

**Retry limit:** Cap at 2 retries. If QA still fails after 2 Engineer attempts, the issue is likely in the acceptance criteria (PM wrote something ambiguous) or in a dependency (the store behaves differently than expected). Escalate rather than loop forever.

### Cost Profile of the QA Agent

The QA dispatch for T3:
- **Input:** QA prompt + criteria + Engineer report + 2 source files = ~4,800 tokens
- **Output:** Full criteria table + verdict = ~900 tokens
- **Total:** ~16,486 tokens (including file reads + test run)

QA is cheap because it reads but doesn't write. It has no bcrypt operations, no code generation. For a PASS verdict, the QA agent is a fast, low-cost gate. For a FAIL verdict, the cost of the QA dispatch is recovered by catching a bug before downstream tasks are built on top of broken code.

### QA Prompt Design

Looking at `harness/prompts/qa.md`:

- **"You do not fix issues."** Explicit prohibition. An LLM will naturally want to fix things it finds. This rule keeps QA cheap (reads only) and maintains the role separation.
- **Structured table output.** Each criterion gets a row: PASS / FAIL / PARTIAL + notes. The orchestrator can parse this programmatically. A retry dispatch includes only the FAIL rows.
- **"PARTIAL means it works but incompletely."** This third state is important. A criterion that's half-met (test exists but doesn't cover the edge case) should not be reported as PASS — but it also shouldn't block the entire task if the working half is sufficient for downstream tasks to proceed.

### What Was Validated in Step 4

Two Engineer dispatches (T2 and T3) produced:

| File | Purpose |
|------|---------|
| `internal/store/session_store.go` | In-memory session store, RWMutex-guarded, UUID session IDs |
| `internal/store/session_store_test.go` | 5 tests (create-get, miss, delete, multiple sessions) |
| `internal/handler/auth_handler.go` | `AuthHandler` struct with Register/Login/Logout methods |
| `internal/handler/auth_handler_test.go` | 9 tests covering all criteria including cookie expiry and response field exclusion |

QA verified all 10 acceptance criteria for T3 with no failures. Total store tests: 18 (8 user + 5 session + 9 auth handler + existing health). All green.

---

*Next: §5 — Sequential Pipelines (Step 5)*

---

## §5 — Sequential Pipelines

*(Written in Step 5: first full PM → Engineer → QA pipeline. Posts feature built end-to-end.)*

### What a Sequential Pipeline Is

A sequential pipeline runs every stage in order, waiting for each to finish before starting the next:

```
PM → [wait] → Engineer T1 → [wait] → QA T1 → [wait]
           → Engineer T2 → [wait] → QA T2 → [wait]
           → Engineer T3 → [wait] → QA T3 → [wait]
           → Aggregate
```

Each arrow represents a dispatch. Each `[wait]` is the orchestrator blocking until the previous subagent returns. Nothing happens in parallel.

### The Orchestrator's Job

`harness/orchestrator.md` makes the orchestrator's responsibilities explicit:

1. **Parse the PM plan** — extract tasks, read dependencies, determine execution order
2. **Build each dispatch prompt** — apply the context budget rules (pass only what the subagent needs)
3. **Route results** — Engineer report goes to QA; QA failures go back to Engineer
4. **Track state** — which tasks are done, which are in-flight, which failed
5. **Aggregate** — run `go test ./...` and `go build ./...` after all tasks complete

The orchestrator does none of the actual work. It is pure coordination logic.

### Posts Feature — What Was Built

The pipeline produced 3 tasks, all passing QA:

| Task | Agent dispatches | Result |
|------|-----------------|--------|
| T1 — PostStore | Engineer + QA | 9 new tests, all green |
| T2 — PostHandler | Engineer + QA | 17 new tests, all green |
| T3 — Wire routes | Engineer only (wiring verified via `go build` + curl) | Clean build, routes live |

Total: **31 tests across the whole module, all green.** Working endpoints:
- `GET /posts` → 200 `[]`
- `POST /posts` (no cookie) → 401
- `GET /posts/{id}` → 200 or 404
- `DELETE /posts/{id}` → 401/403/404/204

### The Sequential Bottleneck

The Posts feature's dependency graph is a pure chain — T1 → T2 → T3. There was no opportunity for parallelism here because each task genuinely depended on the previous one.

But look back at the auth plan from Step 2:

```
Level 0 (parallel): T1 (user store), T2 (session store), T6 (frontend composable)
Level 1 (parallel): T3 (handlers), T4 (middleware)
```

With the v1 sequential orchestrator, those level-0 tasks ran one after another: Engineer T1 finished, then Engineer T2 started, then Engineer T6 started. Three sequential waits where zero waits were necessary. The work was independent — the orchestrator just wasn't smart enough to exploit it.

**The cost of sequential when parallel was possible:**
- Engineer T1 (user store): ~57s
- Engineer T2 (session store): ~47s
- If run in parallel: ~57s total (the longer one)
- Actual sequential total: ~104s — nearly double

This is the bottleneck. The v2 orchestrator in Step 6 fixes it by reading the dependency graph and firing independent tasks simultaneously.

### Why Learn Sequential First?

The sequential pipeline is simpler to reason about and debug. When something goes wrong, you know exactly which dispatch failed and what state the system was in. Parallelism adds a new failure mode: two agents finishing at different times, one potentially reading files the other is still writing.

Understanding sequential thoroughly means you know *what* you're parallelising in Step 6 and *why* it's safe — because parallel dispatch is only correct when the tasks truly have no shared file dependencies.

### Orchestrator v1 Design Notes

Key decisions in `harness/orchestrator.md`:

- **Context budget table.** Every stage has explicit rules for what to include and what to exclude. This prevents context bloat from accumulating across dispatches.
- **Retry limit of 2.** After two Engineer attempts on the same task, escalate rather than loop. Infinite retries waste tokens and usually signal a problem with the acceptance criteria, not the code.
- **QA per task, not per feature.** Validating immediately after each Engineer dispatch catches issues before downstream tasks build on broken foundations. A broken T1 store caught by QA before T2 starts saves re-doing the handler.
- **Version history in the document.** `orchestrator.md` explicitly says "v1 — sequential." This makes the upgrade to v2 (Step 6) a named, intentional change, not an ad-hoc modification.

---

*Next: §6 — Parallel Dispatch and Dependency Graphs (Step 6)*

---

## §6 — Parallel Dispatch and Dependency Graphs

*(Written in Step 6: orchestrator upgraded to v2. Comments feature built with parallel level-0 dispatch.)*

### The Core Idea

The v1 orchestrator ran every task sequentially — even tasks with no dependency on each other. The v2 orchestrator reads the PM's dependency graph and groups tasks by level:

```
Level 0: tasks with Depends on: none          → fire ALL simultaneously
Level 1: tasks whose deps are all level-0     → fire ALL simultaneously after level-0 finishes
Level N: tasks whose deps are all level N-1   → fire ALL simultaneously after level N-1 finishes
```

Within each level, every task fires in a **single orchestrator action** — multiple Agent tool calls in one message. The orchestrator does not wait for task A to finish before starting task B if they're at the same level.

### The Comments Feature Dependency Graph

The PM produced this graph for Comments:

```
Level 0 (parallel): T1 CommentStore  +  T2 CommentSection.vue
                         ↓
Level 1 (sequential): T3 CommentHandler  (needs T1)
                         ↓
Level 2 (sequential): T4 Wire routes    (needs T3)
```

T1 (Go store) and T2 (Vue component) have zero shared dependencies — different languages, different directories, different concerns. They're safe to run simultaneously.

### Parallelism Safety Rule

Two tasks are safe to run in parallel if and only if their **"Files to create/modify" lists do not overlap**. The PM guarantees this by design: each task owns distinct files. If two tasks both wrote to `routes.go`, they'd conflict. The PM splits them to avoid it.

This rule is the reason role-scoped file ownership matters. It's not just organisation — it's what makes parallel dispatch correct by construction.

### What Actually Ran in Parallel

| Dispatch | Tasks fired simultaneously | Combined duration |
|----------|--------------------------|-------------------|
| Level-0 | T1 (CommentStore) + T2 (CommentSection.vue) | ~157s wall clock (both finished; T1 was the bottleneck at ~156s) |
| QA level-0+T3 | QA-T1 + QA-T3 | ~25s wall clock (both ran concurrently) |

Sequential equivalent (v1 behaviour):
- T1: ~156s
- T2: ~131s
- QA-T1: ~24s
- QA-T3: ~22s
- Total sequential: ~333s

Parallel total: ~157s (level-0) + ~114s (T3 Engineer) + ~44s (T4 Engineer) + ~25s (parallel QA) ≈ **~340s** — roughly the same here because T1 dominated level-0.

**The real win shows when level-0 has 3+ independent tasks of similar size.** If T1, T2, and T3 all took 60s each, sequential = 180s, parallel = 60s. Three times faster.

### Dependency Graph Analysis — How the Orchestrator Does It

The orchestrator reads the PM plan and builds the graph in three steps:

1. **Extract nodes:** every task ID (T1, T2, T3, T4)
2. **Extract edges:** every "Depends on" declaration (T3 → T1, T4 → T3)
3. **Assign levels:** topological sort
   - Start: nodes with no incoming edges = level 0
   - Remove level-0 nodes; nodes now with no incoming edges = level 1
   - Repeat until all nodes are assigned

This is standard topological sorting. The orchestrator doesn't need to understand the tasks — it only reads the structured plan output the PM produced.

### Why the PM Is Responsible for Parallelism

The PM defines the task breakdown and the dependency declarations. If the PM declares `T6 Depends on: T1` when T6 actually has no dependency on T1, the orchestrator will run them sequentially even though it's unnecessary. The dependency graph is only as good as the PM's analysis.

This is why the PM prompt includes: *"Tasks with no dependencies can run in parallel — design tasks to maximise this."* The PM is doing dependency analysis, not just decomposition.

### Orchestrator v2 Changes

`harness/orchestrator.md` was upgraded from v1 to v2 in this step:
- Stage 2 now groups tasks by level and fires each level as a batch
- Stage 3 (QA) mirrors Stage 2 — QA dispatches are also batched by level
- The decision tree diagram shows horizontal parallel lanes rather than a single sequential chain
- The parallelism safety rule is documented explicitly

### What Was Built

| File | Tests |
|------|-------|
| `internal/store/comment.go` + test | 8 tests |
| `frontend/src/components/CommentSection.vue` | verified via `npm run build` |
| `internal/handler/comment_handler.go` + test | 12 tests |
| `internal/server/server.go`, `routes.go`, `main.go` | wired, `go build` clean |

Total tests across module: **39 passing.**

---

*Next: §7 — Cost Control and Context Management (Step 7)*

---

## §7 — Cost Control and Context Management

*(Written in Step 7: shared context block introduced. User Profiles feature built. Cost log started.)*

### The Two Token Costs

Every subagent dispatch has two costs:

1. **Input tokens** — everything in the prompt: system prompt, files read, task description, dependency outputs. This is the cost you control.
2. **Output tokens** — the subagent's response: code written, test output, report. This is determined by task size.

Input tokens are ~3-5× cheaper per token than output tokens, but they are also the cost you can actually reduce through design. Output tokens are roughly fixed by the work required. So **cost control is almost entirely about controlling input**.

### The Shared Context Block

Before Step 7, every subagent got a slightly different version of the architecture reference — sometimes from CLAUDE.md, sometimes written inline, sometimes incomplete. This had two problems:

1. **Inconsistency** — different subagents had different mental models of the project
2. **No caching** — even if the content was similar, slight differences meant the Anthropic API couldn't cache it

`harness/context/shared.md` fixes both. It is a single, canonical document that goes **at the top of every subagent prompt, word-for-word identical**. It covers:
- Directory layout
- Store pattern (copy-paste ready)
- Handler pattern
- Session resolution (copy-paste ready)
- JSON helper pattern
- Chi URL param pattern for tests
- Sentinel errors (reuse, don't redeclare)
- Test commands

### Prompt Caching — How It Works Programmatically

When calling the Anthropic API directly (not via Claude Code), you can mark the shared context block with `cache_control: {"type": "ephemeral"}`. The API then:

1. **First dispatch in a session:** pays full input price for the shared block (~800 tokens)
2. **Every subsequent dispatch:** pays only ~10% of input price for the shared block (cache hit)

At 10 dispatches per feature (PM + 4 Engineer + 4 QA + wiring), the shared block appears 10 times. Without caching: 10 × 800 = 8,000 tokens at full price. With caching: 800 + 9 × 80 = 1,520 tokens effective cost. **5× reduction on the shared block alone.**

The shared block must be identical byte-for-byte across dispatches for caching to work. Any variation (different whitespace, updated version) breaks the cache for that dispatch.

### What the Cost Log Revealed

From `harness/cost-log.md`, measured across Steps 2–7:

**QA is flat and cheap** (~14,000–17,500 tokens) regardless of task complexity. It reads 2 files and runs tests. This validates keeping QA as a separate role — it doesn't accumulate cost with task size.

**Engineer cost tracks "Files to Read" count, not task complexity:**

| Files to Read | Avg Engineer tokens |
|---------------|-------------------|
| 1 file | ~14,000 |
| 2–3 files | ~18,000 |
| 4 files | ~28,000 |

CommentHandler at ~28,687 tokens was the most expensive dispatch. It needed 4 source files. ProfileHandler at ~24,589 needed 3. The extra ~4,000 tokens came almost entirely from reading a 4th file.

**Practical rule:** give Engineers the *minimum* files needed. If the session resolution pattern is in the shared context block (which it now is), the Engineer doesn't need to read `post_handler.go` to learn it — saving ~2,000 tokens per handler dispatch.

### The Context Budget Framework

From `harness/orchestrator.md`'s context budget table, updated with Step 7 guidance:

| Layer | What to include | Tokens (approx) |
|-------|----------------|-----------------|
| Shared context block | Architecture, patterns, sentinel errors | ~800 (cached after first) |
| Task description | One task + acceptance criteria | ~400–600 |
| Files to read | Min needed (1–3 files, 100–200 lines each) | ~1,000–3,000 |
| Dependency outputs | Previous Engineer reports (not full files) | ~300–500 |
| **Total** | | **~2,500–5,000** |

Compare to a naive single-conversation approach at the same project stage: the context window carries the entire conversation — every previous feature's code, every discussion, every file read. Easily 30,000–50,000 tokens per response by feature 4. The harness keeps each dispatch under 5,000 tokens of meaningful input.

### What Was Built in Step 7

| File | Tests |
|------|-------|
| `internal/store/profile_store.go` + test | 6 tests |
| `frontend/src/components/ProfilePage.vue` | verified via `npm run build` |
| `internal/handler/profile_handler.go` + test | 10 tests |
| `internal/server/server.go`, `routes.go`, `main.go` | wired, `go build` clean |
| `harness/context/shared.md` | reusable shared context block |
| `harness/cost-log.md` | token usage tracking |

Total tests across module: **55 passing.**

---

*Next: §8 — Error Recovery and Adaptive Replanning (Step 8)*

---

## §8 — Error Recovery and Adaptive Replanning

*(Written in Step 8: Notifications feature built. Error recovery patterns exercised.)*

### Why Error Recovery Is a First-Class Concern

Steps 3–7 produced clean pipelines — every Engineer passed QA on the first attempt. That's the happy path. But a harness designed only for the happy path is brittle. Two realistic failure modes exist:

1. **Criterion ambiguity** — the PM wrote a criterion that the Engineer interpreted one way and QA interpreted another. Neither is wrong; the spec is underspecified.
2. **Cross-cutting dependencies** — a task touches files that another task also owns. The PM didn't model this dependency, so the Engineer's scope is wrong.

The Notifications feature surfaced both. The harness must have explicit strategies for handling them — otherwise a single failure blocks the entire pipeline with no recovery path.

### The Three Strategies

Documented in `harness/orchestrator.md`:

#### Strategy A — Retry (default)

**When:** QA returns FAIL and this is attempt 1 or 2.

**How:** Re-dispatch the Engineer with:
- Original task + acceptance criteria (unchanged)
- **QA failures section only** — not the full QA report, not conversation history
- The specific files to fix

**Why failures-only?** The retry prompt must stay small. Passing the full QA report (all PASS rows + verbose notes) inflates context by 3–5× without adding information the Engineer needs. The Engineer only needs to know what is wrong and where.

**Limit:** 2 retries maximum per task. After 2 failures, move to Strategy B.

#### Strategy B — Escalate to PM

**When:** The same QA criterion fails twice. This signals a problem with the criterion itself, not the implementation.

**How:** Re-dispatch the PM with:
- The original feature description
- The failing criterion verbatim  
- A one-paragraph summary of what the Engineer tried and why it was rejected

Ask the PM to either rewrite the criterion more precisely OR split the task.

**Why escalate rather than retry again?** An Engineer retrying a third time against a bad criterion will produce a third wrong answer. The PM is the right agent to fix the criterion because it has the feature context the Engineer doesn't.

#### Strategy C — Abort

**When:** Criterion fails after 2 Engineer retries AND the PM escalation also fails to produce a clearer spec.

**How:** Stop the pipeline, report to the user with: what failed, what was tried, what the PM said, what user clarification is needed.

This is not a failure of the harness — it is the harness correctly identifying that the problem requires human judgment.

### What Actually Happened in Step 8

#### Plan Inconsistency (caught, recovered gracefully)

The PM plan contained a contradiction:

- **T1 criterion:** `ListUnread` returns `ErrNotFound` when no notifications exist
- **T3 criterion:** `GET /notifications` → `200 []` (empty array, NOT 404)

These are contradictory: if the store returns `ErrNotFound`, a naïve handler would propagate this as a 404. The Engineer for T3 caught this and resolved it without a QA failure:

```go
notifications, err := h.NotificationStore.ListUnread(user.ID)
if errors.Is(err, store.ErrNotFound) {
    jsonOK(w, 200, []store.Notification{})  // empty array, not 404
    return
}
```

**What this reveals:** plan inconsistencies don't always cause failures — sometimes the Engineer resolves them intelligently. But this is unreliable. The better fix is for the PM to design the store to return `([]Notification, error)` where empty → `([]Notification{}, nil)` rather than `ErrNotFound`. That convention is now in `harness/context/shared.md`.

**If the Engineer had NOT caught this:** QA would have failed criterion 2 ("200 + `[]` when no unread"). The retry would have carried exactly this failure note, and the Engineer would have added the `errors.Is` guard on retry 1.

#### Cross-Cutting Dependency (surfaced at T4)

The PM's T2 task correctly identified that `CommentHandler` needed `NotificationStore` and `PostStore` added — but T4 (wiring) had to update `routes.go` to pass these new fields. This is the cross-cutting nature of the Notifications feature: adding a notification side-effect to comment creation required changes in three places:

1. `comment_handler.go` — new struct fields + notification call (T2)
2. `routes.go` — `CommentHandler` literal needs two new fields (T4)  
3. `main.go` — `NotificationStore` must be instantiated (T4)

The PM planned T4's file list correctly (`server.go`, `routes.go`, `main.go`), so the Engineer had the right scope. But in a less careful plan, T4 might have missed `routes.go`'s `CommentHandler` update — producing a compile error that T4's Engineer would have had to diagnose.

**The harness lesson:** cross-cutting features require the PM to trace all the places a dependency flows. A PM that only plans "add NotificationStore to the server" without noting "update CommentHandler instantiation in routes.go" will generate a T4 task that compiles incorrectly. That's a legitimate Strategy A retry scenario.

### The Retry Prompt Pattern

When re-dispatching an Engineer after a QA FAIL, the prompt structure is:

```
[Shared context block — same as always]

# Engineer Subagent — RETRY (attempt 2 of 2)

## Original Task: <task title>
<original description + acceptance criteria — unchanged>

## QA Failures to Fix
<paste ONLY the Failures section from the QA report>

## Files to Fix
<same file list as original dispatch>
```

The word "RETRY" and the attempt count are explicit. The Engineer knows it is fixing something specific, not starting from scratch. This prevents it from rewriting the entire file when only a small fix is needed.

### What Was Built in Step 8

| File | Tests |
|------|-------|
| `internal/store/notification_store.go` + test | 6 tests |
| `internal/handler/comment_handler.go` (patched) | +2 tests = 14 |
| `internal/handler/notification_handler.go` + test | 7 tests |
| `internal/server/server.go`, `routes.go`, `main.go` | wired, `go build` clean |
| `harness/orchestrator.md` | Error Recovery Protocol added |

Total tests across module: **68 passing.**

---

*Next: §9 — Role Design Heuristics (Step 9)*

---

## §9 — Role Design Heuristics

*(Written in Step 9: Reviewer and Deployer roles added. Search feature built through PM → Engineer → QA → Reviewer.)*

### The Core Heuristic

Add a new role when it has **distinct tools** OR **distinct evaluation criteria** that no existing role can provide.

| Question | If yes → add the role |
|----------|-----------------------|
| Does this role use tools no other role has? | Deployer (Zeabur MCP), DB admin (migration tools) |
| Does this role evaluate by different criteria than QA? | Reviewer (code quality vs. acceptance criteria) |
| Does this role require domain expertise no other role has? | Security auditor, legal reviewer |
| Would adding this work to an existing role bloat its prompt? | If yes, split it |

The inverse is equally important: **do not add a role for work that an existing role already handles well.** A "Documentation Writer" role is probably unnecessary — the Engineer can write a docstring. A "Performance Tester" role might be unnecessary if the QA acceptance criteria already include a latency assertion.

### The Reviewer Role

QA and the Reviewer look at the same code but ask different questions:

| | QA | Reviewer |
|--|-----|---------|
| Question | Did it meet the criteria? | Is the code safe and correct? |
| Method | Run tests, check criteria table | Read code, reason about it |
| Runs | Per task, immediately after Engineer | Per feature, after all tasks pass QA |
| Blocks on | Criterion failure | Security issues, data races |
| Flags (non-block) | PARTIAL criteria | Style, test inconsistencies |

The Reviewer in Step 9 caught something QA cannot: a test (`TestSearchPosts_ResponseShape`) that silently ignored a JSON decode error. This isn't a criterion violation — the test still caught failures via the `len(resp) == 0` guard. But it's an inconsistency across 63 tests that a code reader would notice. QA has no mechanism to flag this; the Reviewer does.

The flag was non-blocking (APPROVED WITH FLAGS). It was fixed in one line before the Deployer ran. This is the correct workflow: Reviewer findings that don't block shipment are fixed opportunistically, not held as gates.

**When to skip the Reviewer:** for trivial wiring tasks (T4-style) or hotfixes where the change is 5 lines and obviously correct. The Reviewer's value is proportional to the surface area of the change.

### The Deployer Role

The Deployer is justified by **distinct tools**: it uses the Zeabur MCP server, which no other role has access to. An Engineer or QA agent could theoretically write deployment config files, but only the Deployer can actually invoke Zeabur's API to trigger a deploy and verify the live URL.

The Deployer prompt (`harness/prompts/deployer.md`) establishes its own prerequisites check — it runs `go build`, `go test`, and `npm run build` before touching Zeabur. This is the Deployer acting as a final gate, not just a button-pusher. If prerequisites fail, it reports BLOCKED and the pipeline stops cleanly.

**When to skip the Deployer:** during feature development (Steps 1–8). The Deployer runs once at the end of a complete feature set, not after every task. Adding it to every task pipeline would multiply deployment costs for no benefit.

### The 5-Role Pipeline

The full pipeline for the Search feature:

```
PM ──► Engineer ──► QA ──► Reviewer ──► Deployer
```

Each role's verdict gates the next:
- PM FAIL → no tasks to dispatch (orchestrator asks user to clarify requirements)
- Engineer FAIL → retry (Strategy A) before QA sees it
- QA FAIL → retry Engineer (Strategy A/B)
- Reviewer BLOCKED → fix before Deployer runs
- Reviewer FLAGS → fix opportunistically, proceed
- Deployer BLOCKED → prerequisites must pass before deploy

### Role Composition Summary

By Step 9, CyFeed's harness has 5 roles:

| Role | Prompt | When it runs | What it produces |
|------|--------|-------------|-----------------|
| PM | `harness/prompts/pm.md` | Once per feature | Task breakdown + dependency graph |
| Engineer | `harness/prompts/engineer.md` | Once per task (parallel by level) | Code + tests + Engineer report |
| QA | `harness/prompts/qa.md` | Once per task (parallel by level) | PASS/FAIL per criterion |
| Reviewer | `harness/prompts/reviewer.md` | Once per feature, after all QA pass | APPROVED / APPROVED WITH FLAGS / BLOCKED |
| Deployer | `harness/prompts/deployer.md` | Once per release, after Reviewer approves | Deployment URLs + verification |

This composition is not arbitrary — each role was added when the previous set couldn't handle a new concern without overloading an existing role.

### What Was Built in Step 9

| File | Purpose |
|------|---------|
| `harness/prompts/reviewer.md` | Reviewer role — security, correctness, patterns, test quality |
| `harness/prompts/deployer.md` | Deployer role — Zeabur MCP, prerequisites gate, live verification |
| `harness/plans/search.md` | 1-task Search plan from PM |
| `internal/handler/post_handler.go` | `SearchPosts` method added |
| `internal/server/routes.go` | `GET /search` registered |

Search pipeline result: PM → Engineer (PASS) → QA (PASS) → Reviewer (APPROVED WITH FLAGS → fixed).

Total tests across module: **75 passing** (63 handler + 12 store from previous steps, all green).

---

---

## §10 — Template Extraction and Harness Generalization

*(Written in Step 10: the last step. CyFeed is feature-complete. The harness concepts are mature enough to extract into a generic, reusable starter.)*

### Why Extract a Template

By Step 9, the harness prompts in `harness/prompts/` are filled with CyFeed-specific details: Go package paths, Chi router patterns, Vue 3 component names, Zeabur deployment steps. They work perfectly for CyFeed and nowhere else.

Template extraction answers: **what would you hand to someone starting a brand-new project?**

The answer is a set of prompt files where all project-specific content is replaced by clearly labeled `{{PLACEHOLDER}}` variables. The structure, rules, and output formats stay — only the specifics are swapped out.

### What Gets Parameterized vs. What Stays Fixed

| Fixed (harness concept) | Parameterized (project-specific) |
|------------------------|----------------------------------|
| PM produces a task breakdown with acceptance criteria | `{{PROJECT_NAME}}`, `{{TECH_STACK}}`, `{{ARCHITECTURE}}`, `{{EXISTING_WORK}}`, `{{FEATURE}}` |
| Engineers follow TDD (test first, then implement) | `{{TASK_TITLE}}`, `{{TASK_DESCRIPTION}}`, `{{ACCEPTANCE_CRITERIA}}`, `{{FILES_TO_MODIFY}}`, `{{TEST_COMMAND}}`, `{{WORK_DIR}}` |
| QA checks each criterion and emits PASS/FAIL/PARTIAL | `{{ENGINEER_REPORT}}`, `{{FILES_TO_READ}}` |
| Reviewer checks security (BLOCK), correctness (BLOCK), patterns (FLAG), test quality (FLAG) | `{{FEATURE_NAME}}`, `{{FILES_TO_REVIEW}}`, `{{SHARED_CONTEXT}}` |
| Deployer verifies prerequisites before deploying | `{{DEPLOY_PLATFORM}}`, `{{BUILD_COMMANDS}}`, `{{BACKEND_DIR}}`, `{{FRONTEND_DIR}}`, `{{HEALTH_ENDPOINT}}` |

The fixed parts encode the accumulated harness knowledge. The parameterized parts are the project-specific contract.

### The Shared Context Block Is the Most Reusable Artifact

After 10 steps, the single highest-leverage artifact is `harness/context/shared.md` — the shared context block injected at the top of every subagent prompt.

What it contains for a new project:

1. **Directory layout** — just the key paths; not a complete `tree` dump
2. **Store pattern** — the exact mutex + map skeleton every store follows
3. **Handler pattern** — struct with methods, not free functions
4. **Session resolution** — exact copy-paste snippet (cannot drift between agents)
5. **Sentinel errors** — what they are, how to check them (`errors.Is`)
6. **Test commands** — per-package commands so Engineers and QA use the same invocation
7. **Wiring checklist** — "add route in routes.go, instantiate in server.go" — the things Engineers forget

**Critical property:** the shared context block must be **byte-for-byte identical** across all prompts. Any variation breaks prompt caching. Do not add a comment, change whitespace, or summarize it differently per role.

### Template Directory Structure

```
harness/template/
  prompts/
    pm.md           — feature → task breakdown (with {{PLACEHOLDERS}})
    engineer.md     — task → implementation, TDD, structured report
    qa.md           — task → PASS/FAIL per criterion
    reviewer.md     — feature → APPROVED/BLOCKED on security and correctness
    deployer.md     — release → DEPLOYED/PARTIAL/BLOCKED
```

To use for a new project:

```
cp -r harness/template/prompts/ <new-project>/harness/prompts/
# Create harness/context/shared.md for the new project
# Fill in {{PLACEHOLDERS}} before each dispatch
```

### Token Costs at Full Scale

After tracking costs through Steps 2–9, the per-dispatch picture is:

| Role | Typical tokens | Notes |
|------|---------------|-------|
| PM | ~2,700 | No code reads; cheap |
| Engineer (1 file to read) | ~14,000 | Baseline |
| Engineer (4 files to read) | ~29,000 | Files to Read is the #1 cost driver |
| QA | ~15,000 | Flat; reads same files as Engineer |
| Reviewer | ~20,000–35,000 | Reads all feature files |
| Deployer | ~5,000 | Mostly tool calls, minimal reading |

For a medium feature (4 tasks, each touching 2 files):
- 1× PM + 4× Engineer + 4× QA + 1× Reviewer = ~1 × 2,700 + 4 × 18,000 + 4 × 15,000 + 1 × 25,000 = **~99,700 tokens**

With the shared context block cached (10% of input price on cache hits): the ~3,000-token prefix costs ~300 tokens effective price per dispatch. On 10 dispatches, caching saves roughly the equivalent of 1 full Engineer dispatch.

### What the CyFeed Project Produced

Over 10 steps, the following was built:

**Social media app:**

| Package | Contents |
|---------|----------|
| `internal/store/` | UserStore, SessionStore, PostStore, CommentStore, ProfileStore, NotificationStore |
| `internal/handler/` | AuthHandler, PostHandler, CommentHandler, ProfileHandler, NotificationHandler |
| `internal/server/` | Server, routes (all wired) |
| `frontend/src/` | App.vue, CommentSection.vue, ProfilePage.vue |

**Final test count: 105 passing** (`go test ./... -v`)

**Harness artifacts:**

| File | Purpose |
|------|---------|
| `harness/orchestrator.md` | Master orchestration prompt (v1: sequential; v2: parallel + error recovery) |
| `harness/context/shared.md` | Shared context block for prompt caching |
| `harness/prompts/{pm,engineer,qa,reviewer,deployer}.md` | CyFeed-filled role prompts |
| `harness/template/prompts/*.md` | Generic parameterized templates |
| `harness/plans/*.md` | PM output for all 6 features |
| `harness/cost-log.md` | Per-dispatch token tracking |
| `harness/README.md` | Usage guide for the template |
| `HarnessDefinition.md` | This document — the accumulated concept reference |

### The 10-Concept Summary

| Step | Concept | One-sentence rule |
|------|---------|-------------------|
| 1 | Vocabulary | The orchestrator holds state; subagents are stateless workers. |
| 2 | Task decomposition | A PM agent converts a feature into testable tasks with explicit dependencies — it never writes code. |
| 3 | Context minimization | Each Engineer dispatch receives only its task, relevant file paths, and shared context — no history. |
| 4 | QA validation loop | QA checks acceptance criteria; on failure, re-dispatch the Engineer with only the Failures section. |
| 5 | Sequential pipeline | PM → Engineer → QA is the baseline; the sequential bottleneck motivates parallelism. |
| 6 | Parallel dispatch | Group tasks by dependency level; fire all level-N tasks simultaneously as multiple Agent calls in one message. |
| 7 | Cost control | Files to Read per dispatch is the #1 cost lever; shared context prefix enables prompt caching. |
| 8 | Error recovery | Retry with failures only (max 2) → escalate to PM → abort. Never pass full history on retry. |
| 9 | Role design | Add a role when it needs distinct tools or distinct evaluation criteria — not for organizational convenience. |
| 10 | Template extraction | Parameterize prompts with `{{PLACEHOLDERS}}`; keep the shared context block byte-for-byte identical across all roles. |
