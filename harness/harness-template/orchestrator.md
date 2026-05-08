# Harness Orchestrator — Parallel Pipeline
#
# FILL IN before use:
#   {{PROJECT_NAME}}    — e.g. "MyApp"
#   {{TEST_COMMANDS}}   — commands to run tests, e.g. "go test ./..." or "npm test"
#   {{BUILD_COMMANDS}}  — commands to verify a clean build, e.g. "go build ./..." or "npm run build"

# Harness Orchestrator — Parallel Pipeline

This document describes the orchestration logic for the **{{PROJECT_NAME}}** harness. The orchestrator is the entity that reads this document and executes the pipeline — it is not a subagent, it is the controller.

## Pipeline: PM → Engineer (parallel by level) → QA

For each feature request, execute these stages in order:

---

### Stage 1: Plan (PM subagent)

**Dispatch:** Spawn one PM subagent using `harness/prompts/pm.md` as the system prompt.

**Input to PM:**
- The feature description (from the user or orchestrator)
- The project's architecture reference (CLAUDE.md or equivalent)

**Output from PM:**
- A task breakdown saved to `harness/plans/<feature>.md`
- A dependency graph identifying which tasks can run in parallel

**Orchestrator action after Stage 1:**
- Parse the task list
- Group tasks by dependency level (level 0 = no deps, level 1 = depends on level 0 tasks, etc.)
- Proceed to Stage 2

---

### Stage 2: Implement (Engineer subagents, parallel by dependency level)

**Step 2a — Build the dependency graph**

From the PM plan, assign each task to a level:
- **Level 0:** tasks with `Depends on: none`
- **Level 1:** tasks whose dependencies are all level 0
- **Level N:** tasks whose dependencies are all level N-1 or lower

**Step 2b — Dispatch each level in parallel**

For each level (starting at 0):

1. **Fire all tasks at this level simultaneously** — spawn one Engineer subagent per task in a single orchestrator action (multiple Agent tool calls in one response)
2. **Wait for all** to return before proceeding to the next level
3. If any Engineer returns FAIL → re-dispatch that task (max 1 retry) before advancing the level

**Input to each Engineer (context boundary):**
- The single task description + acceptance criteria
- File paths to read (from the plan)
- The project's shared context block (`harness/context/shared.md`)
- The Engineer reports of tasks this one depends on (not full conversations)

**Parallelism safety rule:** Two tasks are safe to run in parallel if and only if their "Files to create/modify" lists do not overlap. The PM plan guarantees this by design (each task owns distinct files).

---

### Stage 3: Validate (QA subagents, parallel per level)

QA dispatches mirror the Engineer structure: all tasks at the same dependency level can be QA'd in parallel (their outputs are independent).

For each task that Engineer reported PASS, dispatch one QA subagent using `harness/prompts/qa.md`.

**Input to QA (context boundary):**
- The task acceptance criteria (from PM plan)
- The Engineer report for this task
- The files the Engineer created or modified

**Output from QA:** PASS/FAIL/PARTIAL per criterion

**Orchestrator action after QA:**
- PASS → mark task complete
- FAIL → enter **Error Recovery** (see below)
- PARTIAL → orchestrator judgment: sufficient to unblock downstream? If yes proceed with note; if no enter Error Recovery

---

### Error Recovery Protocol

When QA returns FAIL or unresolvable PARTIAL:

#### Strategy A — Retry (default, max 2 attempts)

Re-dispatch the Engineer with:
- Original task description + acceptance criteria (unchanged)
- **QA failures section only** — NOT the full QA report, NOT the full conversation
- The files that need fixing

If Engineer attempt 2 also fails QA → move to Strategy B.

**Why only the failures section?** The retry prompt must stay small. Passing the full QA report (all PASS rows + verbose notes) inflates context without adding information. The Engineer only needs to know what is wrong and where.

#### Strategy B — Escalate to PM

Re-dispatch the PM subagent with:
- The original feature description
- The failing acceptance criterion (verbatim)
- A one-paragraph description of what the Engineer tried and why QA rejected it

Ask the PM to either:
1. Rewrite the failing criterion to be more precise, OR
2. Split the failing task into two smaller tasks

If the PM produces a revised plan → return to Stage 2 with the new tasks.
If the PM cannot resolve → move to Strategy C.

**When to escalate:** if the same criterion fails twice, the problem is usually in the criterion itself (ambiguous) or in a hidden dependency the PM didn't model. The Engineer is not the right agent to diagnose this.

#### Strategy C — Abort and Report

Stop the pipeline for this feature. Report to the user:
- Which task failed
- Which criteria failed (verbatim)
- What the Engineer tried (summary)
- What the PM said when escalated
- Recommended next action (user clarification needed)

**Abort triggers:** criterion fails after 2 Engineer retries AND PM escalation cannot produce a clearer spec.

---

### Stage 4: Aggregate

After all tasks complete:
1. Run `{{TEST_COMMANDS}}` from the project root — all tests must pass
2. Run `{{BUILD_COMMANDS}}` — must compile/build cleanly
3. Report: list of completed tasks, files created/modified, any open issues

---

## Decision Tree (parallel pipeline)

```
Feature request
    │
    ▼
[PM] Plan → task list + dependency graph
    │
    ▼ group tasks by dependency level
    │
    ▼ for each level:
┌─────────────────────────────────────┐
│  Fire ALL tasks at this level NOW   │ ← parallel Agent calls
│  [Engineer A]  [Engineer B]  [...]  │
└─────────────────────────────────────┘
    │ wait for all to return
    ▼
┌─────────────────────────────────────┐
│  QA ALL tasks at this level NOW     │ ← parallel Agent calls
│  [QA A]        [QA B]        [...]  │
└─────────────────────────────────────┘
    │ any FAIL → retry that task (max 2), then escalate
    ▼ all PASS
Next level (or Aggregate if last level)
    │
    ▼
[Aggregate] {{TEST_COMMANDS}} + {{BUILD_COMMANDS}}
    │
    ▼
Done
```

---

## Context Budget Guidelines

| Stage | What to include | What to exclude |
|-------|----------------|-----------------|
| PM dispatch | Feature description + architecture reference | Code files, previous plans |
| Engineer dispatch | One task + criteria + listed files + shared context | Other tasks, full plan, conversation history |
| QA dispatch | Criteria + Engineer report + modified files | Implementation files not listed in the task |
| Re-dispatch Engineer | Original task + criteria + QA failures only | Full QA report, other tasks |

---

## Version History

- Start with v1 (sequential) if you are new to harness orchestration — dispatch one Engineer at a time.
- Upgrade to v2 (parallel) once you are comfortable grouping tasks by dependency level.
