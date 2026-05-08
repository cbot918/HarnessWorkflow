# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Purpose

This is a learning and reference project for **AI agent harness engineering**. The goal is to understand how to build multi-agent orchestration systems (harnesses) that are:

- **Parallel-capable** — tasks should be dispatched concurrently wherever dependencies allow
- **Cost-efficient** — minimize token usage; avoid redundant context, duplicate work, or unnecessary subagent spawns
- **Role-structured** — harness subagents should map to real team roles (at minimum: PM, Engineer, QA), with additional roles added as the problem warrants

The deliverable from this project is a **reusable starter template** for building harnesses, documented via `HarnessDefinition.md`.

## Architectural Vision

A harness is an orchestration layer that:

1. **Decomposes** a goal into parallel or sequential tasks
2. **Dispatches** tasks to specialized subagents (PM plans, Engineer implements, QA validates)
3. **Aggregates** results and handles inter-agent dependencies
4. **Controls cost** by passing only the context each subagent actually needs (not the full conversation)

### Core Design Principles

- Subagents are stateless workers — each receives a self-contained prompt with just enough context
- The orchestrator (harness) holds state and routes results between agents
- Parallelism is the default; sequential execution is the exception (only when there's a true dependency)
- Cost is controlled at the prompt level: trim context aggressively before dispatch, cache shared context where the API supports it

### Suggested Subagent Roles

| Role | Responsibility |
|------|---------------|
| PM | Break down goals into tasks, define acceptance criteria |
| Engineer | Implement or research a specific task |
| QA | Validate outputs against acceptance criteria, flag issues |

Additional roles (Researcher, Reviewer, Deployer) should be added only when the problem clearly calls for them.

## Key Files

- `ProjectGoal.md` — original learning objectives for this project
- `HarnessDefinition.md` — working definition and template for a harness (fill this in as the project matures)
