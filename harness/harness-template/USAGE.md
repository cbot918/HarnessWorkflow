# Harness Template — Usage Guide

A step-by-step guide for starting a new project with this harness template.

---

## What to copy, what not to

### Copy these files to your new project

```
harness/template/
  orchestrator.md        ← pipeline logic (fill in 2 placeholders)
  context/
    shared.md            ← shared context skeleton (fill in ~8 sections)
  prompts/
    pm.md                ← PM role prompt
    engineer.md          ← Engineer role prompt
    qa.md                ← QA role prompt
    reviewer.md          ← Reviewer role prompt (add after PM+Engineer+QA working)
    deployer.md          ← Deployer role prompt (add when ready to ship)
```

### Do NOT copy these (CyFeed example — for reference only)

```
social-media/            ← the example Go+Vue app
harness/prompts/         ← CyFeed-specific filled versions
harness/plans/           ← CyFeed PM output
harness/context/shared.md ← CyFeed shared context (Go+Chi patterns)
harness/orchestrator.md  ← CyFeed orchestrator (go test/go build)
harness/cost-log.md      ← CyFeed token log
```

---

## Step-by-Step Setup

### Step 1 — Copy the template

```bash
cp -r /path/to/HarnessWorkflow/harness/template/ my-new-project/harness/
```

Your new project harness layout:

```
my-new-project/
  harness/
    orchestrator.md
    context/
      shared.md
    prompts/
      pm.md
      engineer.md
      qa.md
      reviewer.md
      deployer.md
    plans/          ← create this; PM output goes here
    cost-log.md     ← create this; track token usage
```

### Step 2 — Fill in `harness/context/shared.md`

This is the most important file to fill in correctly. It is injected into every subagent prompt. Bad context = agents inventing patterns = inconsistent code.

Open `harness/context/shared.md` and fill in each section:

| Section | What to write |
|---------|--------------|
| `{{PROJECT_NAME}}` | Your project name |
| `{{TECH_STACK}}` | e.g. "Go 1.22 + Chi v5 + Vue 3 + Vite" |
| `{{PROJECT_ROOT}}` | Absolute path |
| `{{DIRECTORY_LAYOUT}}` | Key dirs only — not a full tree dump |
| `{{STORE_PATTERN}}` | Minimal skeleton of your data store struct + one method |
| `{{HANDLER_PATTERN}}` | Minimal skeleton of your handler struct + one method signature |
| `{{SESSION_PATTERN}}` | Exact copy-paste snippet for auth resolution |
| `{{SENTINEL_ERRORS}}` | Error constants + how to check them |
| `{{TEST_COMMANDS}}` | Exact commands QA and Engineer must run |
| `{{WIRING_CHECKLIST}}` | Steps to wire up any new component |

**Target size:** under 3,000 tokens. Every byte is paid on every dispatch.

**Critical rule:** do not customize this file per role. One canonical version, injected identically into all prompts — this is what enables prompt caching.

### Step 3 — Fill in `harness/orchestrator.md`

Only two project-specific placeholders:

- `{{PROJECT_NAME}}` — your project name
- `{{TEST_COMMANDS}}` — e.g. `go test ./...` or `npm test`
- `{{BUILD_COMMANDS}}` — e.g. `go build ./...` or `npm run build`

The pipeline logic (PM → Engineer → QA → Aggregate, parallel by dependency level, error recovery) is already written and does not need changes.

### Step 4 — Create `harness/plans/` and `harness/cost-log.md`

```bash
mkdir harness/plans/
touch harness/cost-log.md
```

Cost log format (append a row per dispatch):

```
| Feature | Role | Task | Files Read | ~Tokens | Notes |
|---------|------|------|-----------|---------|-------|
| Auth | PM | - | 0 | ~2,700 | |
| Auth | Engineer | T1: UserStore | 1 | ~14,000 | |
```

---

## Your First Feature — Walkthrough

### 1. Dispatch PM

Fill in `harness/prompts/pm.md`:
- `{{PROJECT_NAME}}` — your project name
- `{{TECH_STACK}}` — your stack
- `{{ARCHITECTURE}}` — paste your `harness/context/shared.md`
- `{{EXISTING_WORK}}` — "none" for the first feature
- `{{FEATURE}}` — the feature description

Spawn a PM subagent with this prompt. Save its output to `harness/plans/<feature>.md`.

### 2. Parse the plan

Read the PM's task breakdown. Identify:
- Which tasks have `Depends on: none` (level 0 — run in parallel)
- Which tasks depend on level 0 tasks (level 1)
- etc.

### 3. Dispatch Engineers

For each level, fill in `harness/prompts/engineer.md` per task:
- `{{SHARED_CONTEXT}}` — paste `harness/context/shared.md`
- `{{TASK_TITLE}}`, `{{TASK_DESCRIPTION}}`, `{{ACCEPTANCE_CRITERIA}}` — from PM plan
- `{{FILES_TO_READ}}` — from PM plan
- `{{FILES_TO_MODIFY}}` — from PM plan
- `{{TEST_COMMAND}}`, `{{WORK_DIR}}` — your test command + project root

Fire all level-0 tasks simultaneously (multiple Agent calls in one response). Wait for all to return. Then fire level-1, and so on.

### 4. Dispatch QA

For each task Engineer reported PASS, fill in `harness/prompts/qa.md`:
- `{{ACCEPTANCE_CRITERIA}}` — from PM plan (verbatim)
- `{{ENGINEER_REPORT}}` — paste Engineer's output
- `{{FILES_TO_READ}}` — same files as Engineer
- `{{TEST_COMMAND}}`, `{{WORK_DIR}}` — same as Engineer

QA tasks at the same dependency level can run in parallel.

### 5. Handle failures

- QA FAIL → re-dispatch Engineer with only the "Failures" section from QA report (not full report)
- Still FAIL after 2 tries → re-dispatch PM with the failing criterion; ask for replan
- Still blocked → abort and report to user

### 6. Aggregate

Run `{{TEST_COMMANDS}}` and `{{BUILD_COMMANDS}}`. All must pass before marking the feature done.

---

## When to Add Reviewer and Deployer

**Reviewer:** Add after the basic PM → Engineer → QA loop is working. Run Reviewer once per feature after all QA passes.

**Deployer:** Add when you have a deployment target. Run Deployer once per release after Reviewer approves.

Start with PM + Engineer + QA only. Don't add roles before you need them.

---

## Placeholder Reference

Every `{{PLACEHOLDER}}` across all template files:

| Placeholder | Files | Description |
|-------------|-------|-------------|
| `{{PROJECT_NAME}}` | all | e.g. "MyApp" |
| `{{TECH_STACK}}` | pm.md, shared.md | e.g. "Go + Chi + Vue 3" |
| `{{ARCHITECTURE}}` | pm.md | paste shared.md content |
| `{{EXISTING_WORK}}` | pm.md | already-implemented features |
| `{{FEATURE}}` | pm.md | feature to decompose |
| `{{SHARED_CONTEXT}}` | engineer.md, reviewer.md | paste shared.md content |
| `{{FILES_TO_READ}}` | engineer.md, qa.md | file paths the agent reads first |
| `{{TASK_TITLE}}` | engineer.md, qa.md | task title from PM output |
| `{{TASK_DESCRIPTION}}` | engineer.md | task description from PM output |
| `{{ACCEPTANCE_CRITERIA}}` | engineer.md, qa.md | criteria list from PM output |
| `{{FILES_TO_MODIFY}}` | engineer.md | file paths from PM output |
| `{{TEST_COMMAND}}` | engineer.md, qa.md | e.g. `go test ./internal/handler/...` |
| `{{WORK_DIR}}` | engineer.md, qa.md | absolute path to project root |
| `{{ENGINEER_REPORT}}` | qa.md | paste Engineer's output report |
| `{{FEATURE_NAME}}` | reviewer.md | the feature being reviewed |
| `{{FILES_TO_REVIEW}}` | reviewer.md | all files created/modified |
| `{{BUILD_COMMANDS}}` | deployer.md, orchestrator.md | e.g. `go build ./...` |
| `{{TEST_COMMANDS}}` | orchestrator.md | e.g. `go test ./...` |
| `{{DEPLOY_PLATFORM}}` | deployer.md | e.g. "Zeabur", "Fly.io" |
| `{{BACKEND_DIR}}` | deployer.md | path to backend source |
| `{{FRONTEND_DIR}}` | deployer.md | path to frontend build output |
| `{{HEALTH_ENDPOINT}}` | deployer.md | e.g. `GET /health` → `{"status":"ok"}` |
