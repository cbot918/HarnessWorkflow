# Harness — Usage Guide

This directory has two distinct parts: the **CyFeed example** (project-specific, do not copy) and the **generic template** (copy this to any new project).

---

## Template vs. CyFeed-specific — at a glance

### Copy to a new project (`harness/template/`)

| File | What it is |
|------|-----------|
| `template/orchestrator.md` | Pipeline logic with `{{PLACEHOLDERS}}` |
| `template/context/shared.md` | Shared context skeleton with `{{PLACEHOLDERS}}` |
| `template/prompts/pm.md` | PM role prompt with `{{PLACEHOLDERS}}` |
| `template/prompts/engineer.md` | Engineer role prompt with `{{PLACEHOLDERS}}` |
| `template/prompts/qa.md` | QA role prompt with `{{PLACEHOLDERS}}` |
| `template/prompts/reviewer.md` | Reviewer role prompt with `{{PLACEHOLDERS}}` |
| `template/prompts/deployer.md` | Deployer role prompt with `{{PLACEHOLDERS}}` |

**See `template/USAGE.md` for step-by-step setup instructions.**

### Do NOT copy — CyFeed example only

| File/Dir | Why not |
|----------|---------|
| `prompts/` | CyFeed-filled versions (no placeholders) |
| `context/shared.md` | CyFeed's Go+Chi patterns |
| `orchestrator.md` | CyFeed's `go test`/`go build` commands |
| `plans/` | PM output for CyFeed features |
| `cost-log.md` | CyFeed token tracking |

### Keep as reference (read, don't copy)

- `HarnessDefinition.md` (root) — 10-section concept reference
- This `README.md` — documentation

---

## Directory Layout

```
harness/
  README.md          ← you are here
  orchestrator.md    ← master orchestration prompt (CyFeed-specific)
  cost-log.md        ← per-dispatch token tracking
  context/
    shared.md        ← shared context block injected into every subagent prompt
  prompts/           ← filled-in prompts for the CyFeed project
  plans/             ← PM output: auth.md, posts.md, comments.md, …
  template/
    prompts/         ← generic, parameterized prompt templates
      pm.md
      engineer.md
      qa.md
      reviewer.md
      deployer.md
```

---

## Quickstart — New Project

### 1. Copy the template

```
cp -r harness/template/prompts/ my-project/harness/prompts/
```

### 2. Create `harness/context/shared.md`

This is the **shared context block** — injected at the top of every subagent prompt identically so Anthropic's prompt cache can reuse it. Include:

- Directory layout (key paths only)
- Store pattern (mutex + map, example struct skeleton)
- Handler pattern (struct with methods, no free functions)
- Session resolution code (copy-paste exact snippet)
- Sentinel errors your project defines
- Test commands (`go test ./...`, etc.)
- Any wiring checklist (e.g. "add route in routes.go, instantiate in main.go")

Keep it under ~3,000 tokens. Every byte here is paid on every dispatch.

### 3. Fill in the template placeholders

Each template file has `{{PLACEHOLDER}}` markers. Replace them for your project:

| Placeholder | Where used | What to fill |
|-------------|-----------|--------------|
| `{{PROJECT_NAME}}` | all | e.g. "MyApp" |
| `{{TECH_STACK}}` | pm.md | e.g. "Go + Chi + Vue 3" |
| `{{ARCHITECTURE}}` | pm.md | paste `shared.md` content |
| `{{EXISTING_WORK}}` | pm.md | list of already-implemented stores/handlers/routes |
| `{{FEATURE}}` | pm.md | the feature description to decompose |
| `{{SHARED_CONTEXT}}` | engineer.md, reviewer.md | paste `shared.md` content |
| `{{FILES_TO_READ}}` | engineer.md, qa.md | file paths the agent must read first |
| `{{TASK_TITLE}}` | engineer.md, qa.md | task title from PM output |
| `{{TASK_DESCRIPTION}}` | engineer.md | task description from PM output |
| `{{ACCEPTANCE_CRITERIA}}` | engineer.md, qa.md | criteria list from PM output |
| `{{FILES_TO_MODIFY}}` | engineer.md | file paths from PM output |
| `{{TEST_COMMAND}}` | engineer.md, qa.md | e.g. `go test ./internal/handler/...` |
| `{{WORK_DIR}}` | engineer.md, qa.md | absolute path to run commands from |
| `{{ENGINEER_REPORT}}` | qa.md | paste the Engineer's output report |
| `{{FEATURE_NAME}}` | reviewer.md | the feature being reviewed |
| `{{FILES_TO_REVIEW}}` | reviewer.md | all files created/modified for this feature |
| `{{BUILD_COMMANDS}}` | deployer.md | e.g. `go build ./...`, `npm run build` |
| `{{DEPLOY_PLATFORM}}` | deployer.md | e.g. "Zeabur", "Fly.io", "Railway" |
| `{{BACKEND_DIR}}` | deployer.md | path to backend source |
| `{{FRONTEND_DIR}}` | deployer.md | path to frontend build output |
| `{{HEALTH_ENDPOINT}}` | deployer.md | e.g. `GET /health` returning `{"status":"ok"}` |

### 4. Run the pipeline

The standard pipeline for one feature:

```
Step 1 — PM:        dispatch pm.md → get task breakdown (auth.md, etc.)
Step 2 — Engineers: dispatch engineer.md per task (parallel if no deps)
Step 3 — QA:        dispatch qa.md per task → check acceptance criteria
Step 4 — Reviewer:  dispatch reviewer.md for the whole feature
Step 5 — Deployer:  dispatch deployer.md → ship it
```

---

## Orchestration Patterns

### Sequential (simple features, linear deps)

Dispatch one agent, wait for result, dispatch next.

### Parallel (independent tasks)

Group tasks by dependency level (topological sort). Dispatch all level-0 tasks in **one message** as multiple `Agent(...)` calls. Wait for all. Then dispatch level-1, and so on.

**Safety rule:** parallel tasks must have non-overlapping "Files to create/modify." The PM must guarantee this.

### Retry (QA fails)

```
Engineer → QA (FAIL) → re-dispatch Engineer with ONLY the Failures section
                     ↑— max 2 retries
                     → if still failing: escalate to PM or abort
```

Pass **only** QA's Failures section to the retry Engineer dispatch — not the full QA report, not the original task. This keeps retry context small.

### Error Recovery Decision Tree

```
QA FAIL, attempt 1 of 2 → Strategy A: retry Engineer with QA failures only
QA FAIL, attempt 2 of 2 → Strategy B: escalate to PM (replan the task)
                         → Strategy C: abort; report blocker to user
```

---

## Cost Control

The biggest cost lever is **Files to Read** per Engineer dispatch. Each file read adds ~3,500–7,000 tokens.

| Dispatch type | Approx tokens | Notes |
|---------------|--------------|-------|
| PM | ~2,700 | Cheap — no code reads |
| Engineer (1 file) | ~14,000 | Baseline |
| Engineer (4 files) | ~29,000 | Doubles cost |
| QA | ~15,000 | Flat — reads same files as Engineer |
| Reviewer (per feature) | ~20,000–35,000 | Reads all feature files |
| Deployer | ~5,000 | Mostly tool calls |

**Shared context block** (in `harness/context/shared.md`) is injected at the top of every prompt byte-for-byte identically. When using the Anthropic API directly (`cache_control: ephemeral`), this prefix is cached and costs 10% of normal input price on cache hits after the first call. In Claude Code, caching is automatic when the prefix is identical.

---

## Role Reference

| Role | When | Output | Blocks on |
|------|------|--------|-----------|
| PM | Start of feature | Task breakdown (T1, T2, …) | Never — planning only |
| Engineer | Per task, after PM | Modified files + test output | Failing tests |
| QA | Per task, after Engineer | PASS / FAIL / PARTIAL per criterion | Any FAIL |
| Reviewer | Per feature, after all QA pass | APPROVED / BLOCKED | Security issues, data races |
| Deployer | After Reviewer approves | DEPLOYED / PARTIAL / BLOCKED | Build failures |

---

## When to Add a New Role

Add a new role when it needs **distinct tools** (Deployer: deployment platform API) or **distinct evaluation criteria** (Reviewer: security + code patterns vs. QA: acceptance criteria). Do not split roles for organizational convenience alone — each role adds coordination overhead.

---

## Files to Track per Feature

- `harness/plans/<feature>.md` — PM output; source of truth for task list and acceptance criteria
- `harness/cost-log.md` — append a row per dispatch; track token usage
- `HarnessDefinition.md` — update with new patterns or insights you discover
