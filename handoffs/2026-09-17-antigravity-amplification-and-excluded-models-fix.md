# Handoff: Antigravity Amplification Loop & Excluded Models Fix

- **Date**: 2026-09-17
- **Topic**: Antigravity Request Amplification Loop (240+ calls per request) & Config-Declared API Key Excluded Models Bug (PR #18)
- **Project Root**: `/Users/arrrrny/Developer/CLIProxyAPIPlus`
- **Runtime Environment**: `/Users/arrrrny/Library/Application Support/Quotio/`

---

## 1. Session Gist

This session tackled two distinct issues:
1. **The Excluded Models Bug**: Config-declared API keys (and openai-compatibility entries) disabled via `PATCH /v0/management/auth-files/status` were never marked `Disabled`. Instead, they wrote `excluded-models: ["*"]` to `config.yaml`, which the synthesizer stored in `auth.Attributes["excluded_models"]`, but **nothing in routing ever read it**. Consequently, disabled config keys stayed fully eligible routing candidates, and `fill-first` deterministically picked them first. We implemented a complete TDD-driven fix, verified it, and opened **PR #18** on the fork (`fix/fallback-disabled-accounts` -> `snapshot`).
2. **The Antigravity Amplification Loop**: The user reported that all antigravity requests were hitting a single account until exhausted under round-robin. Logs revealed that round-robin *was* rotating across 13 accounts, but a single client request (`gemini-3.8-flash-high`) generated **240 upstream attempts** (runs of 8 calls per account in an internal retry/fallback loop within the Antigravity executor, alternating `daily-cloudcode-pa` ⇄ `cloudcode-pa`). Lowering `request-retry` to 1 and switching to `gemini-3.5-flash-lite` successfully mitigated the amplification loop.

---

## 2. Current State — Where We Are

- **Repository**: `/Users/arrrrny/Developer/CLIProxyAPIPlus`
- **Active Branch**: `fix/fallback-disabled-accounts` (pushed to `origin/fix/fallback-disabled-accounts`, PR #18 open against base `snapshot` at commit `109a066d`).
- **Running Binary**: `/Users/arrrrny/Library/Application Support/Quotio/proxy/current/CLIProxyAPI` (v7.5.4-65114cc5).
- **User Config**: `/Users/arrrrny/Library/Application Support/Quotio/config.yaml` (`routing.strategy: "round-robin"`, retries lowered to 1).
- **Auth Directory**: `/Users/arrrrny/.cli-proxy-api/` (33 JSON auth files, 15 antigravity, 13 kiro, etc.).
- **TDD Artifacts (Local Only)**: `.specify/bugs/fallback-disabled-accounts/` (contains `assessment.md`, `fix.md`, `spec.md`, `tasks.md`, `test.md`, `issue-draft.md`, `pr.md`, `pr-body.md`, and `tdd/` folder). `.specify/feature.json` has been deleted to clean up the TDD feature pin.

---

## 3. The Threads — What's In Flight

1. **PR #18 (`fix/fallback-disabled-accounts` -> `snapshot`)**:
   - Status: Open on GitHub (`https://github.com/arrrrny/CLIProxyAPIPlus/pull/18`).
   - What's in it: The `excluded-models` fix (`sdk/cliproxy/auth/selector.go`, `classification.go`, `internal/watcher/synthesizer/helpers.go`, plus comprehensive unit and synthesizer tests).
   - Next action: Await review / merge into `snapshot` (or rebase/retarget if desired).
2. **Issue Tracking**:
   - Status: Local draft at `.specify/bugs/fallback-disabled-accounts/issue-draft.md`.
   - Reason not filed: GitHub Issues are disabled on the fork `arrrrny/CLIProxyAPIPlus`, causing `gh issue create` to fail.
   - Next action: Enable issues on the fork or file upstream if required.
3. **Antigravity Internal Retry / Amplification Loop**:
   - Status: Mitigated by user lowering retries to 1 and avoiding preview/alias models (`gemini-3.5-flash-lite`).
   - Root cause identified: The Antigravity executor (`internal/runtime/executor/antigravity_executor.go`) has its own internal base-URL fallback / soft-rate-limit retry mechanism that loops repeatedly on the *same* credential before bubbling an error up to the manager to trigger account rotation.

---

## 4. Credentials & Access

- **GitHub CLI (`gh`)**: Authenticated as `arrrrny` (`gh auth status` active on `github.com`).
- **Remote**: `origin` = `git@github.com:arrrrny/CLIProxyAPIPlus.git`, `upstream` = `https://github.com/router-for-me/CLIProxyAPI.git`.
- **Local Auth Files**: Located under `~/.cli-proxy-api/` (OAuth and API key tokens stored securely on disk).

---

## 5. GOTCHAS — Hard-Won Lessons

- **Gitignored subdirectories**: `sdk/cliproxy` is gitignored in this repository. Running `git add sdk/cliproxy/...` exits non-zero, which can cause staging workflows to silently drop changes if error checking isn't strict. Always verify with `git status` after staging.
- **Fork Default Branch vs Snapshot**: The fork's default branch `sync` sits behind the work base and contains unrelated commits (`pre-wipe snapshot`, kiro fix). Always base feature/bug branches and PRs on `snapshot` (`109a066d`).
- **Antigravity Executor Internal Retries**: Lowering `request-retry` in config only affects the auth manager's outer rotation loop. If an antigravity model triggers internal base-URL switching or soft-rate-limit backoffs in `antigravity_executor.go`, it will hammer the same credential many times *before* the manager ever sees an error.

---

## 6. Tools & Conventions We Built / Used

- **Spec-Kit / TDD Extensions**: `.specify/bugs/fallback-disabled-accounts/` contains the full TDD spec, task list, test list (`tdd/test-list.md`), and cycle log (`tdd/cycle-log.md`).
- **Test Commands**:
  - `go test ./sdk/cliproxy/auth/...` (runs credential selection & auth tests)
  - `go test ./internal/watcher/synthesizer/...` (runs synthesizer tests)
  - `go build -o test-output ./cmd/server && rm test-output` (verifies compilation)

---

## 7. What To Do Next

1. Monitor live traffic with the new model (`gemini-3.5-flash-lite`) and lowered retry settings to confirm no further amplification loops occur.
2. Review and merge **PR #18** (`https://github.com/arrrrny/CLIProxyAPIPlus/pull/18`) when ready.
3. Decide whether to enable GitHub Issues on `arrrrny/CLIProxyAPIPlus` to publish the issue draft (`issue-draft.md`), or leave it as a local record.

---

## 8. Open Questions / Decisions Pending

- Whether upstreaming the `excluded-models` fix to `router-for-me/CLIProxyAPI` is desired once PR #18 is verified in Quotio.
- Whether any further hardening of the Antigravity executor's internal retry budget is needed to prevent multi-call fan-out on rate-limited models.
