# Phase B — DX & Quality — Status

**Branch:** `chore/phase-b-dx-quality`
**Plan:** `docs/superpowers/plans/2026-06-22-phase-b-dx-quality.md`
**Spec:** `docs/superpowers/specs/2026-06-22-dx-quality-phase-b-design.md`
**Execution model:** subagent-driven (one implementer + one reviewer per task; ledger in `.superpowers/sdd/progress.md`).
**Last updated:** 2026-06-22 — **⏸ PAUSED by user after Task 7** (see "Stopped here" below).

---

## ⏸ Stopped here

- **Committed & reviewed:** Tasks 1–7. `HEAD = d00eab8` on branch `chore/phase-b-dx-quality`.
- **Working tree is dirty — Task 8 was started then halted:**
  - `go.mod` / `go.sum` modified (testcontainers deps added; `go mod tidy` may be incomplete).
  - Partial, **unverified, uncommitted** files: `adapters/postgres/maindb_test.go`, `link_repository_test.go`, `user_repository_test.go`.
  - Not yet written: `transactor_test.go`, `refresh_token_repository_test.go`. The integration suite was **never run**.
- **To resume Task 8** (BASE = `d00eab8`): either finish the partial files, or clean-restart with
  `git checkout -- go.mod go.sum && rm -f adapters/postgres/*_test.go` then re-dispatch the Task 8 implementer.
- **Remaining after Task 8:** Tasks 9–12, then final whole-branch review + branch finishing.
- **Not pushed.** No PR opened.

---

## Goal (why this phase exists)

Put quality rails under the Go backend **before** the frontend rebuild (Phase A) and security work (Phase C), so every later line is born linted, formatted, type-checked, and covered. Concretely: reproducible pinned toolchain, fast pre-commit hooks + Conventional-Commits enforcement, a curated-strong linter (incl. `gosec`), and an **80% total** test-coverage gate (core/domain ≥90%) enforced locally and in CI.

Coverage started at **25.3% total** (only `internal/core` tested). The user chose to reach 80% honestly — including a **real DB via testcontainers** for the postgres layer rather than excluding it.

---

## Done so far (Tasks 1–7) — what + why

| # | Task | Commit | Why |
|---|------|--------|-----|
| 1 | Fix red AccessLink tests | `046116e` | Suite was red (`GenerateUUID` mock stub missing in 3 tests after commit `a9c3b90`); a coverage gate can't sit on a red suite. |
| 2 | Pin toolchain in `mise.toml` | `88724c5` | Reproducible env: `golangci-lint 2.12.2`, `lefthook 1.13.6`, `go-test-coverage v2.18.8` via `mise install`. |
| 3 | `.golangci.yml` curated-strong + fix findings | `2400451` | High-signal lint (errcheck/staticcheck/revive/gosec/gocritic/…); fixed the real errcheck/gocritic findings; disabled revive `exported`/`package-comments` (noise on DTOs). `gosec` clean. |
| 4 | Domain unit tests | `1cc9595` | `internal/domain` was 0%; pure state-machine logic (Link/User/RefreshToken) → **100%**. |
| 5 | env unit tests | `711f510` | `internal/env` was 0%; fallback helpers → **100%**. |
| 6 | Pure adapter tests | `7c96d58` | `adapters` (generator/hasher/JWT/TOTP) was 0% → **86.4%**; includes JWT alg-confusion + wrong-secret/issuer security guards. |
| 7 | HTTP handler tests + service mocks | `f0ce9fd` | `adapters/http` was 0% → **97.3%**; hand-wrote `services.AuthService`/`LinkService` testify mocks; covered every route branch via httptest. |

**Current suite:** 133 tests passing, `golangci-lint run` clean, `golangci-lint fmt --diff` clean. (Postgres layer still untested → total not yet at 80%; that's Task 8.)

Reviews: each task passed an independent code-reviewer gate (verdict files in `.superpowers/sdd/task-N-review.md`).

---

## Remaining (Tasks 8–12) — what's left

| # | Task | Scope | Status |
|---|------|-------|--------|
| 8 | Postgres integration tests (testcontainers) | Ephemeral Postgres + golang-migrate; test link/user/refresh-token repos + transactor; gated behind `//go:build integration`. Adds `testcontainers-go` (Go dep). **Requires Docker.** | pending |
| 9 | Coverage gate config + verify 80% | `.testcoverage.yml` (total 80%, core/domain 90%, pkg 75%, exclude mocks/cmd/web) + `mise run cover-check`; close any gap. | pending |
| 10 | lefthook hooks + mise tasks | `lefthook.yml` (pre-commit fmt/vet/lint; commit-msg regex; pre-push cover-check) + `mise run hooks`/`dx`. | pending |
| 11 | GitHub Actions CI | `.github/workflows/ci.yml`: mise → fmt-diff → lint → cover-check(+integration) → build. | pending |
| 12 | `.gitignore` + final whole-gate verification | Ignore coverage artifacts; run full `mise run dx` green; confirm spec §8 acceptance. | pending |

After Task 12: a final whole-branch code review, then branch finishing (merge/PR per user).

---

## Definition of Done (acceptance criteria — from spec §8)

Phase B is complete only when **all** hold:

1. `mise install` on a clean checkout provisions golangci-lint, lefthook, go-test-coverage at the pinned versions.
2. `go test ./...` is fully green (0 failures).
3. `golangci-lint run ./...` passes clean (curated-strong config).
4. `golangci-lint fmt --diff ./...` reports no changes.
5. `mise run cover-check` passes: **total ≥ 80%**, `internal/core` ≥ 90%, `internal/domain` ≥ 90%, package default ≥ 75%, with documented exclusions (mocks, `cmd/`, `internal/web`).
6. `mise run hooks` installs lefthook; a commit violating Conventional Commits or failing fmt/vet/lint is blocked locally.
7. A pushed branch / opened PR triggers GitHub Actions running lint + cover-check (incl. integration) + build, failing on any violation.
8. No Node/npm/Python dependency added to the repo (only Go modules — `testcontainers-go`).

**Coverage thresholds are locked** — gaps are closed by adding tests, not by lowering numbers (per user decision).
