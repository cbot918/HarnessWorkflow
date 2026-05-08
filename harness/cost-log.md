# Harness Cost Log

Token usage per subagent dispatch. Recorded from Step 7 onward.
Input tokens dominate cost — this is the lever to control.

| Step | Feature | Agent | Task | Total Tokens | Duration |
|------|---------|-------|------|-------------|----------|
| 2 | Auth | PM | Plan 7 tasks | ~2,700 | ~33s |
| 3 | Auth | Engineer | T1 User store | ~14,343 | ~87s |
| 4 | Auth | Engineer | T2 Session store | ~14,322 | ~47s |
| 4 | Auth | Engineer | T3 Auth handlers | ~18,213 | ~106s |
| 4 | Auth | QA | T3 Auth handlers | ~16,486 | ~30s |
| 5 | Posts | PM | Plan 3 tasks | ~10,367 | ~17s |
| 5 | Posts | Engineer | T1 PostStore | ~15,262 | ~57s |
| 5 | Posts | QA | T1 PostStore | ~14,252 | ~20s |
| 5 | Posts | Engineer | T2 PostHandler | ~22,303 | ~83s |
| 5 | Posts | QA | T2 PostHandler | ~17,881 | ~21s |
| 5 | Posts | Engineer | T3 Wire routes | ~18,270 | ~88s |
| 6 | Comments | PM | Plan 4 tasks | ~10,587 | ~20s |
| 6 | Comments | Engineer ‖ | T1 CommentStore | ~17,094 | ~156s (parallel) |
| 6 | Comments | Engineer ‖ | T2 CommentSection.vue | ~11,997 | ~131s (parallel) |
| 6 | Comments | Engineer | T3 CommentHandler | ~28,687 | ~114s |
| 6 | Comments | Engineer | T4 Wire routes | ~14,792 | ~44s |
| 6 | Comments | QA ‖ | T1 CommentStore | ~14,043 | ~24s (parallel) |
| 6 | Comments | QA ‖ | T3 CommentHandler | ~17,533 | ~22s (parallel) |
| 7 | Profiles | PM | Plan 4 tasks | ~10,982 | ~28s |
| 7 | Profiles | Engineer ‖ | T1 ProfileStore | ~14,066 | ~48s (parallel) |
| 7 | Profiles | Engineer ‖ | T2 ProfilePage.vue | ~12,725 | ~31s (parallel) |
| 7 | Profiles | Engineer | T3 ProfileHandler | ~24,589 | ~77s |
| 7 | Profiles | Engineer | T4 Wire routes | ~16,477 | ~124s |
| 7 | Profiles | QA ‖ | T1 ProfileStore | ~14,227 | ~21s (parallel) |
| 7 | Profiles | QA ‖ | T3 ProfileHandler | ~16,974 | ~27s (parallel) |

‖ = ran in parallel with another agent

---

## Observations

### Engineer task size vs token cost
| Complexity | Avg tokens | Examples |
|-----------|-----------|---------|
| XS (wiring) | ~15,000 | Wire routes tasks |
| S (store) | ~14,000 | UserStore, SessionStore, ProfileStore |
| M (handler) | ~22,000 | Auth handlers, ProfileHandler |
| L (large handler) | ~28,000 | CommentHandler (most files to read) |

The biggest driver of Engineer token cost is **how many files are in "Files to Read"**.
CommentHandler needed 4 source files → highest Engineer cost at ~28,687 tokens.
ProfileStore needed 1 source file → lowest at ~14,066 tokens.

### QA is consistently cheap
QA ranges from ~14,000–17,500 tokens regardless of task size.
It reads only the output files (2 files per task) + runs tests. Flat cost.

### Shared context block impact
Starting Step 7, every prompt begins with `harness/context/shared.md` (~800 tokens).
This is larger than the old ad-hoc CLAUDE.md snippets (~400 tokens per prompt),
BUT when used via the Anthropic API with `cache_control: ephemeral`, this block
is cached after the first dispatch and costs only **10% of input price** on subsequent
dispatches in the same session. At 5+ dispatches per feature, this pays for itself.

### Biggest savings opportunity
Engineer T3 (handlers) consistently costs most. The fix: trim "Files to Read" to the
minimum needed. CommentHandler was given 4 files; it only truly needed comment_store.go
and one example handler for the session-resolution pattern.
