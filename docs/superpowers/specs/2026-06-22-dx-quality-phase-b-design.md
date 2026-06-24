# Phase B — DX & Quality (Go-only) — Design Spec

**Date:** 2026-06-22
**Status:** Approved (design), pending spec review
**Scope:** Backend Go developer experience and quality gates. Frontend tooling is explicitly deferred to Phase A.

This is the first of three planned phases for the goingcrypt overhaul:

| Phase | Theme | Status |
|---|---|---|
| **B — DX & Quality** | pre-commit, lint, format, type/static check, 80% coverage gate, CI | **this spec** |
| A — Frontend | rebuild React→Svelte (SPA, embedded in Go binary), new UI/UX, frontend DX | later |
| C — Security | rate limiting, CSP/security headers, audit hardening, etc. | later |

Phase B is sequenced first so every line written afterward (Phase A/C) is born under the quality rails.

---

## 1. Context (current repository state)

- **Backend:** Go 1.25.1, hexagonal architecture (`adapters` / `internal/ports` / `internal/core` / `internal/domain`), chi router, JWT + TOTP MFA, argon2id, PostgreSQL with `golang-migrate`. Tooling driven by `mise.toml`.
- **Frontend:** Does **not** exist as source. `frontend/` contains only `node_modules/`; `web/` contains only a compiled, minified Vite/React bundle. Not tracked in git, no history. The Go server (`cmd/api/main.go`) does **not** serve `web/` — it exposes only `/health` and `/api/v1/*`. Frontend rebuild is Phase A.
- **DX configs:** None present — no `.golangci.yml`, no pre-commit/lefthook/husky, no `.github/` CI. Only `mise` tasks (`fmt`, `vet`, `lint`, `test`, `test-cover`, migrations, docker).
- **Linting:** `golangci-lint` is installed via mise and runs clean on its default config.
- **Tests:** **Not green.** `go test ./...` reports `42 passed, 1 FAILED`. See §7.
- **Remote:** `git@github.com:carvalhosauro/goingcrypt.git` → CI target is GitHub Actions.

---

## 2. Goals / Non-Goals

### Goals
1. Reproducible, pinned toolchain (everything installable via `mise install`).
2. Fast pre-commit hooks + Conventional Commits enforcement, heavier checks on pre-push.
3. Strong curated `golangci-lint` profile, including the `gosec` security linter.
4. Per-layer test coverage gate: **80% total**, with `core`/`domain` held higher.
5. GitHub Actions CI mirroring the local quality commands.
6. Green test suite (fix the one failing test, root-caused in §7).
7. A single `mise run dx` task that reproduces CI locally.

### Non-Goals (this phase)
- Frontend tooling (ESLint, Prettier, svelte-check) — deferred to Phase A.
- Writing *new* tests to reach 80% beyond what the gate forces. The gate is the target; closing real gaps is incremental work tracked by the gate, not a big-bang test-writing exercise in this phase. (If existing coverage is already below the configured thresholds, the implementation plan must raise it to pass — measured during planning.)
- Any security feature work (Phase C). `gosec` is included as a *linter* only.
- No Node/npm/Python dependencies introduced.

---

## 3. Decisions (locked)

| Decision | Choice | Rationale |
|---|---|---|
| Frontend DX timing | Go-only now | No Svelte source exists; avoid orphan config. |
| Pre-commit orchestrator | **Lefthook** | Single Go binary, parallel, YAML, no Node/Python. Scales to frontend in Phase A. |
| Coverage tool & shape | **go-test-coverage**, per-layer | Declarative YAML thresholds, CI-friendly; per-layer reflects hexagonal value. |
| Lint profile | **Curated strong** (incl. `gosec`) | High signal, low noise; security-aware. |
| Commit message validation | **Regex `commit-msg` hook** via lefthook | Enforces Conventional Commits with zero Node dependency. |
| CI | **GitHub Actions** | Matches the remote. |

---

## 4. File layout (new / modified)

```
.golangci.yml              [new]  golangci-lint v2 config, curated-strong
lefthook.yml               [new]  pre-commit / commit-msg / pre-push hooks
.testcoverage.yml          [new]  go-test-coverage per-layer thresholds
.github/workflows/ci.yml   [new]  lint + coverage + build pipeline
mise.toml                  [mod]  + [tools] entries, + tasks (cover-check, hooks, dx)
internal/core/link_service_test.go  [mod]  fix failing test (§7)
.gitignore                 [mod]  ignore coverage artifacts (coverage.out, temp/)
```

---

## 5. Component design

### 5.1 Toolchain pinning (`mise.toml [tools]`)

Add to the existing `[tools]` block so `mise install` provisions the full quality toolchain:

```toml
[tools]
go = "1.25.1"
golangci-lint = "latest"   # pin to a concrete 2.x at implementation time
lefthook = "latest"        # pin
"go:github.com/vladopajic/go-test-coverage/v2" = "latest"  # pin
```

`gofumpt` and `goimports` are run **through golangci-lint v2's formatters** (see §5.3), so they do not need separate `[tools]` entries unless we also want them as standalone CLIs. Decision: rely on golangci-lint's bundled formatters to avoid version drift.

> Implementation note: replace every `latest` with a concrete pinned version at implementation time; `latest` here only documents intent.

### 5.2 Hooks (`lefthook.yml`)

Philosophy: **commits stay fast, pushes are rigorous.**

- **pre-commit** (staged Go files only, runnable in parallel):
  - `golangci-lint fmt --diff` — fail if formatting (gofumpt + goimports) would change anything.
  - `go vet ./...` — Go's built-in static/type checks (Go has no separate type checker; the compiler + vet fill that role).
  - `golangci-lint run` — curated-strong lint.
- **commit-msg**: regex validation of Conventional Commits. Accept types: `feat|fix|chore|refactor|docs|test|perf|build|ci|style|revert`, optional scope `(...)`, optional `!`, then `: <subject>`. Reject otherwise with a helpful message. Implemented as an inline shell script in `lefthook.yml` (no external file, no Node).
- **pre-push** (heavy):
  - `mise run cover-check` — full `go test` with coverage profile + threshold gate.

`mise run hooks` runs `lefthook install` to wire the git hooks. CI does not use lefthook; it calls the underlying commands directly.

### 5.3 `.golangci.yml` (schema v2)

golangci-lint v2 splits **linters** and **formatters** into separate sections (`golangci-lint run` vs `golangci-lint fmt`).

```yaml
version: "2"

linters:
  enable:
    - errcheck
    - govet
    - staticcheck      # v2 bundles gosimple + stylecheck
    - revive
    - gosec
    - gocritic
    - errorlint
    - bodyclose
    - ineffassign
    - unconvert
    - misspell
  settings:
    gosec:
      # tune at implementation time; e.g. exclude G104 noise if needed
  exclusions:
    rules:
      # generated mocks: don't lint
      - path: internal/core/mocks/
        linters: [errcheck, gosec, govet, revive, gocritic, staticcheck]
      # tests: relax security/errcheck pedantry
      - path: _test\.go
        linters: [gosec, errcheck, bodyclose]

formatters:
  enable:
    - gofumpt
    - goimports
```

> Note: `errcheck` and `ineffassign` are on by default in v2 but are listed explicitly for clarity. Exact exclusion tuning is an implementation detail; the goal is a clean `golangci-lint run` on the existing codebase plus the failing-test fix.

### 5.4 Coverage gate (`.testcoverage.yml`)

```yaml
profile: coverage.out

threshold:
  file: 0          # no per-file gate initially (avoid churn); revisit later
  package: 70
  total: 80

override:
  - path: ^internal/core      # business logic
    threshold: 90
  - path: ^internal/domain    # entities/invariants
    threshold: 90

exclude:
  paths:
    - internal/core/mocks      # generated
    - ^cmd/                     # wiring / main / migrate
    - internal/web              # future embed.FS package (Phase A); harmless if absent
```

Profile generation: `go test ./... -coverprofile=coverage.out -covermode=atomic`, then `go-test-coverage --config .testcoverage.yml`.

> Open item resolved during planning: measure actual current coverage of `internal/core` and `internal/domain` (the failing test currently aborts the `core` profile). If real coverage is below the override thresholds, the plan must add the minimum tests to pass, or the thresholds are renegotiated with the user before locking. The 80% total is the user's stated target and is treated as firm.

### 5.5 CI (`.github/workflows/ci.yml`)

```yaml
name: ci
on:
  push:
    branches: [main]
  pull_request:

jobs:
  quality:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: jdx/mise-action@v2      # provisions pinned toolchain from mise.toml
      - run: mise install
      - run: mise run lint            # golangci-lint run
      - run: mise run cover-check     # test + coverage profile + threshold gate
      - run: go build ./...
```

CI fails on: format drift, lint errors, test failures, coverage below threshold, build break. No database is required — `internal/core` tests use mocks; `adapters/postgres` has no unit tests yet and is excluded from the strict gate via the package default (70%) rather than integration tests in this phase.

### 5.6 `mise.toml` tasks (new / modified)

```toml
[tasks.cover-check]
description = "Run tests with coverage profile and enforce per-layer thresholds"
run = """
go test ./... -coverprofile=coverage.out -covermode=atomic
go-test-coverage --config .testcoverage.yml
"""

[tasks.hooks]
description = "Install git hooks via lefthook"
run = "lefthook install"

[tasks.dx]
description = "Run the full local quality gate (mirrors CI)"
run = """
golangci-lint fmt
golangci-lint run
mise run cover-check
go build ./...
"""
```

(`lint`, `fmt`, `vet`, `test`, `test-cover` already exist and are kept.)

---

## 6. Data flow

```
developer commit
   │
   ├─ pre-commit  → golangci-lint fmt --diff → go vet → golangci-lint run   (fast, staged)
   ├─ commit-msg  → Conventional Commits regex
   │
developer push
   └─ pre-push    → mise run cover-check (test + 80%/per-layer gate)

GitHub PR / push to main
   └─ CI: mise install → lint → cover-check → build   (same commands, authoritative)
```

Local hooks are the fast feedback loop; CI is the authoritative gate (a developer can `--no-verify`, CI cannot be bypassed).

---

## 7. Prerequisite fix: failing test

**Symptom:** `go test ./...` → `TestAccessLink_HappyPath` panics: `mock: I don't know what to return because the method call was unexpected ... mocks/generator.go`.

**Root cause:** `LinkService.AccessLink` (`internal/core/link_service.go:53`) calls `s.generator.GenerateUUID(ctx)` to build the access-log ID. This call was introduced in commit `a9c3b90` ("feat: include UUID in link access logs"). The happy-path test (`internal/core/link_service_test.go:46-50`) was not updated and never registers a `gen.On("GenerateUUID", ...)` expectation, so the mock generator hits an unexpected call and panics — which also aborts coverage collection for the whole `core` package.

**Fix:** In `TestAccessLink_HappyPath`, register the expectation before the call, e.g.:

```go
logID := uuid.New()
gen.On("GenerateUUID", mock.Anything).Return(logID, nil)
```

and assert `gen.AssertExpectations(t)`. This is a prerequisite — the coverage gate cannot be enabled while the suite is red. The implementation plan must verify the **exact** `GenerateUUID` mock signature (`internal/core/mocks/generator.go`) and the real generator's signature before writing the stub.

---

## 8. Acceptance criteria

1. `mise install` on a clean checkout provisions golangci-lint, lefthook, and go-test-coverage at pinned versions.
2. `go test ./...` is fully green (0 failures).
3. `golangci-lint run` passes clean with the curated-strong config.
4. `golangci-lint fmt --diff` reports no changes (codebase is gofumpt + goimports clean).
5. `mise run cover-check` passes: total ≥ 80%, `internal/core` ≥ 90%, `internal/domain` ≥ 90%, package default ≥ 70%, with the documented exclusions.
6. `mise run hooks` installs lefthook; a commit that violates Conventional Commits or fails fmt/vet/lint is blocked locally.
7. A pushed branch / opened PR triggers GitHub Actions running lint + cover-check + build, and the job fails on any violation.
8. No Node/npm/Python dependency is added to the repo.

---

## 9. Risks & mitigations

| Risk | Mitigation |
|---|---|
| Existing code fails the new curated-strong lint | Measure during planning; fix violations or scope-justify minimal exclusions (documented inline). |
| Real `core`/`domain` coverage below 90% | Measured during planning (blocked today by the red test); add minimal tests or renegotiate thresholds with user before locking. |
| `golangci-lint` v2 config drift vs installed version | Pin a concrete `2.x` in `mise.toml`; CI uses the same pin via mise-action. |
| `adapters/postgres` has no unit tests, dragging package coverage | Excluded from the 90% override; held to the 70% package default. Integration tests are out of scope for Phase B (candidate for a later phase). |
| Developers bypass hooks with `--no-verify` | CI is the authoritative, non-bypassable gate. |

---

## 10. Out of scope (explicit)

- Frontend rebuild and frontend DX → Phase A.
- Security features (rate limiting, CSP, headers, audit) → Phase C. `gosec` here is a linter only.
- `adapters/postgres` integration tests / testcontainers.
- Release automation, changelog generation, semantic-release.
