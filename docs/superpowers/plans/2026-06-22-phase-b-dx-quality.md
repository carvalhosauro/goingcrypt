# Phase B — DX & Quality Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Install a reproducible Go quality toolchain (lefthook hooks, curated-strong golangci-lint, per-layer coverage gate at 80% total) backed by a real test suite — unit tests for domain/adapters/http and testcontainers-backed integration tests for postgres — and a GitHub Actions CI that mirrors the local gate.

**Architecture:** Tooling is pinned in `mise.toml`; `lefthook` runs fast checks on commit and the full coverage gate on push; `go-test-coverage` enforces declarative per-layer thresholds; CI re-runs the same commands authoritatively. Tests follow the existing hand-written `testify/mock` style; postgres repositories are tested against an ephemeral container via `testcontainers-go`, gated behind the `integration` build tag so the default `go test ./...` stays fast and Docker-free.

**Tech Stack:** Go 1.25.1, mise, golangci-lint v2.12.2, lefthook 1.13.6, go-test-coverage v2.18.8, testify, testcontainers-go (postgres module), golang-migrate v4.19.1 (already a dependency), chi v5, GitHub Actions.

## Global Constraints

- Go version floor: **1.25.1** (matches `mise.toml [tools] go`).
- **No Node/npm/Python dependencies** may be added to the repo. New deps must be Go modules only.
- Pin every tool to a concrete version (no `latest`): golangci-lint **2.12.2**, lefthook **1.13.6**, go-test-coverage **v2.18.8**.
- golangci-lint config uses **schema `version: "2"`** (linters and formatters are separate sections).
- Conventional Commits for every commit; end each commit message with the co-author trailer:
  `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`
- Coverage gate (locked after renegotiation — see "Coverage decision" below): **total ≥ 80%**, package default **≥ 75%**, `internal/core` and `internal/domain` **≥ 90%**; exclude `internal/core/mocks`, `^cmd/`, `internal/web`, and any generated/hand-written mock packages.
- Module path: `github.com/carvalhosauro/goingcrypt`.
- Work happens on branch `chore/phase-b-dx-quality` (already created).

---

## Coverage decision (renegotiated with user, supersedes spec §5.4 ambiguity)

Measured reality before this plan: `internal/core` = **93.7%**, every other package = **0%**, **total = 25.3%**. To reach the user's stated **80% total**, the user chose to **bring up a real database with containers and test against it** — i.e. postgres repositories are covered by integration tests using `testcontainers-go`, not excluded. Therefore **no I/O layer is excluded** from the gate except `cmd/` (process wiring/`main`), generated mocks, and the future `internal/web` embed package.

Build-tag strategy: postgres integration tests carry `//go:build integration`. `mise run test` (unit only) stays fast and Docker-free; `mise run cover-check` and CI run with `-tags=integration` (Docker required). This keeps the inner dev loop quick while the gate stays honest.

---

## File structure (created / modified)

```
mise.toml                                   [mod]  pin tools; add tasks test-integration, cover-check, hooks, dx
.golangci.yml                               [new]  v2 curated-strong config (revive `exported` rule disabled)
.testcoverage.yml                           [new]  per-layer thresholds
lefthook.yml                                [new]  pre-commit / commit-msg / pre-push
.github/workflows/ci.yml                    [new]  lint + cover-check(+integration) + build
.gitignore                                  [mod]  coverage artifacts

internal/core/link_service_test.go          [mod]  fix 3 red AccessLink tests (Task 1)
internal/domain/link_test.go                [new]  Link state machine tests
internal/domain/user_test.go                [new]  User + RefreshToken tests
internal/env/env_test.go                     [new]  GetString/GetInt/GetBool tests
adapters/generator_test.go                   [new]  UUID/slug tests
adapters/hasher_test.go                      [new]  argon2id hash/verify tests
adapters/token_manager_test.go               [new]  JWT generate/validate tests
adapters/totp_test.go                        [new]  TOTP secret/uri/validate tests
internal/ports/services/mocks/auth_service.go [new] hand-written testify mock
internal/ports/services/mocks/link_service.go [new] hand-written testify mock
adapters/http/helpers_test.go                [new]  extractIP / validateStruct / writers
adapters/http/health_handler_test.go         [new]  health endpoint
adapters/http/auth_handler_test.go           [new]  signup/login/login-mfa/recovery
adapters/http/link_handler_test.go           [new]  create/access/delete
adapters/http/middleware_test.go             [new]  AuthMiddleware context injection
adapters/postgres/maindb_test.go             [new]  testcontainers harness (//go:build integration)
adapters/postgres/link_repository_test.go     [new]  (//go:build integration)
adapters/postgres/user_repository_test.go      [new]  (//go:build integration)
adapters/postgres/refresh_token_repository_test.go [new] (//go:build integration)
adapters/postgres/transactor_test.go           [new]  (//go:build integration)
```

---

### Task 1: Fix the failing AccessLink tests (green suite prerequisite)

`LinkService.AccessLink` calls `generator.GenerateUUID(ctx)` on the success path (after `CanAccess` + correct key). Three tests reach that path but never stub it, so the mock panics: `TestAccessLink_HappyPath`, `TestAccessLink_TxUpdateError`, `TestAccessLink_TxCreateAccessLogError`. (The first panic masks the other two until fixed.) Mock signature is `GenerateUUID(ctx) (uuid.UUID, error)` → stub with `mock.Anything`.

**Files:**
- Modify: `internal/core/link_service_test.go` (3 functions)

**Interfaces:**
- Consumes: `mocks.Generator` (`internal/core/mocks/generator.go`), method `GenerateUUID(ctx context.Context) (uuid.UUID, error)`.
- Produces: a green `internal/core` package (no API change).

- [ ] **Step 1: Run the suite to see the current failure**

Run: `go test ./internal/core/... -run TestAccessLink -v 2>&1 | head -20`
Expected: FAIL / panic `mock: I don't know what to return because the method call was unexpected` at `mocks/generator.go:15`.

- [ ] **Step 2: Add the stub to `TestAccessLink_HappyPath`**

In `TestAccessLink_HappyPath`, immediately before the `repo.On("GetBySlug", ...)` line, add:

```go
	logID := uuid.New()
	gen.On("GenerateUUID", mock.Anything).Return(logID, nil)
```

- [ ] **Step 3: Add the stub to `TestAccessLink_TxUpdateError`**

In `TestAccessLink_TxUpdateError`, immediately before its `repo.On("GetBySlug", ...)` line, add:

```go
	gen.On("GenerateUUID", mock.Anything).Return(uuid.New(), nil)
```

- [ ] **Step 4: Add the stub to `TestAccessLink_TxCreateAccessLogError`**

In `TestAccessLink_TxCreateAccessLogError`, immediately before its `repo.On("GetBySlug", ...)` line, add:

```go
	gen.On("GenerateUUID", mock.Anything).Return(uuid.New(), nil)
```

- [ ] **Step 5: Run the suite to verify green**

Run: `go test ./internal/core/... 2>&1 | tail -5`
Expected: `ok  github.com/carvalhosauro/goingcrypt/internal/core` (no FAIL, no panic). Full `go test ./...` should report all packages `ok` or `no test files`.

- [ ] **Step 6: Commit**

```bash
git add internal/core/link_service_test.go
git commit -m "fix(core): stub GenerateUUID in AccessLink success-path tests

The access-log UUID generation (commit a9c3b90) left three AccessLink
tests without a GenerateUUID expectation, panicking the mock and aborting
core coverage. Stub it so the suite is green.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 2: Pin the quality toolchain in mise

**Files:**
- Modify: `mise.toml` (the `[tools]` block)

**Interfaces:**
- Produces: `golangci-lint`, `lefthook`, `go-test-coverage` on PATH after `mise install`.

- [ ] **Step 1: Replace the `[tools]` block**

Change the existing `[tools]` block (currently only `go = "1.25.1"`) to:

```toml
[tools]
go = "1.25.1"
golangci-lint = "2.12.2"
lefthook = "1.13.6"
"go:github.com/vladopajic/go-test-coverage/v2" = "2.18.8"
```

- [ ] **Step 2: Install and verify**

Run: `mise install && go-test-coverage --help >/dev/null 2>&1 && echo OK-cover && lefthook version && golangci-lint version 2>/dev/null | head -1`
Expected: `OK-cover`, lefthook prints `1.13.6`, golangci-lint reports `2.12.2`.

- [ ] **Step 3: Commit**

```bash
git add mise.toml
git commit -m "build: pin golangci-lint, lefthook, go-test-coverage in mise

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 3: golangci-lint config + fix violations

The curated-strong set reports **57 issues** on the current tree: 50 are `revive`'s "exported … should have comment" on DTO/interface types (low value on plain data structs), 2 `errcheck`, 2 `gocritic`, and 3 `gofumpt`/EOF-newline (auto-fixable). `gosec` is clean (0). Decision: disable `revive`'s `exported` and `package-comments` rules (documented), auto-format the rest, and fix the 4 real findings.

**Files:**
- Create: `.golangci.yml`
- Modify: whatever files `errcheck`/`gocritic` flag (discovered in Step 3)

**Interfaces:**
- Produces: a clean `golangci-lint run` and `golangci-lint fmt --diff` (no output) on the whole module.

- [ ] **Step 1: Create `.golangci.yml`**

```yaml
version: "2"

linters:
  enable:
    - errcheck
    - govet
    - staticcheck
    - revive
    - gosec
    - gocritic
    - errorlint
    - bodyclose
    - ineffassign
    - unconvert
    - misspell
  settings:
    revive:
      rules:
        # Doc-comment-on-every-exported-symbol is noise on plain DTO structs here.
        - name: exported
          disabled: true
        - name: package-comments
          disabled: true
  exclusions:
    rules:
      # Generated / hand-written mocks: not our code to lint.
      - path: mocks/
        linters: [errcheck, gosec, govet, revive, gocritic, staticcheck, bodyclose]
      # Tests: relax security/errcheck/resource pedantry.
      - path: _test\.go
        linters: [gosec, errcheck, bodyclose]

formatters:
  enable:
    - gofumpt
    - goimports
```

- [ ] **Step 2: Auto-format**

Run: `golangci-lint fmt ./...`
This fixes the 3 `gofumpt` findings and the missing-EOF-newline files (`internal/ports/generator.go`, `internal/ports/repository/link.go`, etc.).

- [ ] **Step 3: Run the linter and read the remaining real findings**

Run: `golangci-lint run ./... 2>&1 | tail -30`
Expected at this point: only the 2 `errcheck` and 2 `gocritic` findings remain (the 50 revive ones are gone). Read each: `errcheck` flags an unchecked error return; fix by handling or explicitly ignoring with a justified `//nolint:errcheck` only if the ignore is genuinely correct (prefer handling). `gocritic` typically flags style (e.g. `ifElseChain`, `singleCaseSwitch`); apply the suggested rewrite.

- [ ] **Step 4: Fix the 4 findings, then re-run until clean**

Apply minimal, behavior-preserving fixes for each reported line. Re-run:
Run: `golangci-lint run ./... && golangci-lint fmt --diff ./... && echo CLEAN`
Expected: `CLEAN` (both commands produce no findings/diff).

- [ ] **Step 5: Verify tests still green**

Run: `go test ./... 2>&1 | tail -3`
Expected: all `ok` / `no test files`, no FAIL.

- [ ] **Step 6: Commit**

```bash
git add .golangci.yml $(git diff --name-only -- '*.go')
git commit -m "ci: add curated-strong golangci-lint config and fix findings

Enable errcheck/govet/staticcheck/revive/gosec/gocritic/errorlint/
bodyclose/ineffassign/unconvert/misspell. Disable revive's exported and
package-comments rules (noise on DTO structs). Auto-format with gofumpt+
goimports and resolve the errcheck/gocritic findings. gosec is clean.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 4: Domain unit tests

Pure logic, currently 0% — target ≥ 90%. Covers `Link` (`CanAccess`, `IsExpired`, `Open`, `Invalidate`) and `User`/`RefreshToken` (`IsDeleted`, `Delete`, `UnDelete`, `IsValid`, `Revoke`).

**Files:**
- Create: `internal/domain/link_test.go`
- Create: `internal/domain/user_test.go`
- Test: both above

**Interfaces:**
- Consumes: `domain.Link`, `domain.User`, `domain.RefreshToken`, `domain.StatusWaiting/Opened/Expired`, `domain.ErrLinkAlreadyOpened`, `domain.ErrLinkAlreadyExpired`.
- Produces: `internal/domain` package coverage ≥ 90%.

- [ ] **Step 1: Write `internal/domain/link_test.go`**

```go
package domain_test

import (
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptrTime(t time.Time) *time.Time { return &t }

func TestLink_IsExpired(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)
	assert.False(t, (&domain.Link{ExpiresAt: nil}).IsExpired(), "nil never expires")
	assert.True(t, (&domain.Link{ExpiresAt: ptrTime(past)}).IsExpired())
	assert.False(t, (&domain.Link{ExpiresAt: ptrTime(future)}).IsExpired())
}

func TestLink_CanAccess(t *testing.T) {
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	assert.True(t, (&domain.Link{Status: domain.StatusWaiting, ExpiresAt: ptrTime(future)}).CanAccess())
	assert.True(t, (&domain.Link{Status: domain.StatusWaiting}).CanAccess(), "no expiry, waiting")
	assert.False(t, (&domain.Link{Status: domain.StatusOpened}).CanAccess())
	assert.False(t, (&domain.Link{Status: domain.StatusExpired}).CanAccess())
	assert.False(t, (&domain.Link{Status: domain.StatusWaiting, ExpiresAt: ptrTime(past)}).CanAccess(), "waiting but expired")
}

func TestLink_Open(t *testing.T) {
	t.Run("success returns text, clears it, marks opened", func(t *testing.T) {
		l := &domain.Link{Status: domain.StatusWaiting, CipheredText: "secret"}
		text, err := l.Open()
		require.NoError(t, err)
		assert.Equal(t, "secret", text)
		assert.Equal(t, domain.StatusOpened, l.Status)
		assert.Empty(t, l.CipheredText)
	})
	t.Run("already opened", func(t *testing.T) {
		_, err := (&domain.Link{Status: domain.StatusOpened}).Open()
		assert.ErrorIs(t, err, domain.ErrLinkAlreadyOpened)
	})
	t.Run("status expired", func(t *testing.T) {
		_, err := (&domain.Link{Status: domain.StatusExpired}).Open()
		assert.ErrorIs(t, err, domain.ErrLinkAlreadyExpired)
	})
	t.Run("waiting but past expiry", func(t *testing.T) {
		_, err := (&domain.Link{Status: domain.StatusWaiting, ExpiresAt: ptrTime(time.Now().Add(-time.Hour))}).Open()
		assert.ErrorIs(t, err, domain.ErrLinkAlreadyExpired)
	})
}

func TestLink_Invalidate(t *testing.T) {
	t.Run("opened cannot be invalidated", func(t *testing.T) {
		l := &domain.Link{Status: domain.StatusOpened}
		assert.ErrorIs(t, l.Invalidate(), domain.ErrLinkAlreadyOpened)
		assert.Equal(t, domain.StatusOpened, l.Status)
	})
	t.Run("waiting becomes expired", func(t *testing.T) {
		l := &domain.Link{Status: domain.StatusWaiting}
		require.NoError(t, l.Invalidate())
		assert.Equal(t, domain.StatusExpired, l.Status)
	})
}
```

- [ ] **Step 2: Write `internal/domain/user_test.go`**

```go
package domain_test

import (
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestUser_DeleteLifecycle(t *testing.T) {
	u := &domain.User{}
	assert.False(t, u.IsDeleted())
	u.Delete()
	assert.True(t, u.IsDeleted())
	assert.NotNil(t, u.DeletedAt)
	u.UnDelete()
	assert.False(t, u.IsDeleted())
	assert.Nil(t, u.DeletedAt)
}

func TestRefreshToken_IsValid(t *testing.T) {
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	assert.True(t, (&domain.RefreshToken{ExpiresAt: future}).IsValid())
	assert.False(t, (&domain.RefreshToken{ExpiresAt: past}).IsValid(), "expired")
	assert.False(t, (&domain.RefreshToken{ExpiresAt: future, RevokedAt: &past}).IsValid(), "revoked")
}

func TestRefreshToken_Revoke(t *testing.T) {
	rt := &domain.RefreshToken{ExpiresAt: time.Now().Add(time.Hour)}
	assert.True(t, rt.IsValid())
	rt.Revoke()
	assert.NotNil(t, rt.RevokedAt)
	assert.False(t, rt.IsValid())
}
```

- [ ] **Step 3: Run and verify coverage ≥ 90%**

Run: `go test ./internal/domain/... -cover`
Expected: `ok ... coverage: 100.0% of statements` (or ≥ 90%).

- [ ] **Step 4: Commit**

```bash
git add internal/domain/link_test.go internal/domain/user_test.go
git commit -m "test(domain): cover Link and User/RefreshToken behaviour

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 5: env unit tests

**Files:**
- Create: `internal/env/env_test.go`

**Interfaces:**
- Consumes: `env.GetString`, `env.GetInt`, `env.GetBool`.
- Produces: `internal/env` coverage ≥ 90%.

- [ ] **Step 1: Write `internal/env/env_test.go`**

```go
package env_test

import (
	"testing"

	"github.com/carvalhosauro/goingcrypt/internal/env"
	"github.com/stretchr/testify/assert"
)

func TestGetString(t *testing.T) {
	t.Setenv("GC_S", "value")
	assert.Equal(t, "value", env.GetString("GC_S", "fb"))
	assert.Equal(t, "fb", env.GetString("GC_MISSING", "fb"))
}

func TestGetInt(t *testing.T) {
	t.Setenv("GC_I", "42")
	t.Setenv("GC_BAD", "notint")
	assert.Equal(t, 42, env.GetInt("GC_I", 7))
	assert.Equal(t, 7, env.GetInt("GC_BAD", 7), "non-numeric falls back")
	assert.Equal(t, 7, env.GetInt("GC_MISSING_I", 7))
}

func TestGetBool(t *testing.T) {
	t.Setenv("GC_B", "true")
	t.Setenv("GC_BB", "notbool")
	assert.True(t, env.GetBool("GC_B", false))
	assert.False(t, env.GetBool("GC_BB", false), "non-bool falls back")
	assert.True(t, env.GetBool("GC_MISSING_B", true))
}
```

- [ ] **Step 2: Run and verify**

Run: `go test ./internal/env/... -cover`
Expected: `coverage: 100.0% of statements`.

- [ ] **Step 3: Commit**

```bash
git add internal/env/env_test.go
git commit -m "test(env): cover GetString/GetInt/GetBool fallbacks

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 6: Pure adapter unit tests

Covers `Generator`, `Argon2idHasher`, `JWTTokenManager`, `TOTPAdapter` — all unit-testable without a DB.

**Files:**
- Create: `adapters/generator_test.go`, `adapters/hasher_test.go`, `adapters/token_manager_test.go`, `adapters/totp_test.go`

**Interfaces:**
- Consumes: `adapters.NewGenerator`, `adapters.NewArgon2idHasher`, `adapters.NewJWTTokenManager`, `adapters.NewTOTPAdapter`.
- Produces: `adapters` package coverage ≥ 75% (target the four files at ~100%).

- [ ] **Step 1: `adapters/generator_test.go`**

```go
package adapters_test

import (
	"context"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerator_GenerateUUID(t *testing.T) {
	g := adapters.NewGenerator()
	id, err := g.GenerateUUID(context.Background())
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)
	assert.Equal(t, uuid.Version(7), id.Version())
}

func TestGenerator_GenerateSlug(t *testing.T) {
	g := adapters.NewGenerator()
	id := uuid.New()
	slug, err := g.GenerateSlug(context.Background(), id.String())
	require.NoError(t, err)
	assert.Len(t, slug, 22, "base64url no-pad of 16 bytes = 22 chars")

	_, err = g.GenerateSlug(context.Background(), "not-a-uuid")
	assert.Error(t, err)
}
```

- [ ] **Step 2: `adapters/hasher_test.go`**

```go
package adapters_test

import (
	"context"
	"strings"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArgon2idHasher_HashVerifyRoundTrip(t *testing.T) {
	h := adapters.NewArgon2idHasher()
	ctx := context.Background()

	encoded, err := h.Hash(ctx, "correct horse")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(encoded, "$argon2id$v="))

	ok, err := h.Verify(ctx, "correct horse", encoded)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = h.Verify(ctx, "wrong", encoded)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestArgon2idHasher_VerifyMalformed(t *testing.T) {
	h := adapters.NewArgon2idHasher()
	_, err := h.Verify(context.Background(), "x", "not-a-valid-hash")
	assert.Error(t, err)
}

func TestArgon2idHasher_HashIsSalted(t *testing.T) {
	h := adapters.NewArgon2idHasher()
	a, _ := h.Hash(context.Background(), "same")
	b, _ := h.Hash(context.Background(), "same")
	assert.NotEqual(t, a, b, "random salt → different encodings")
}
```

- [ ] **Step 3: `adapters/token_manager_test.go`**

```go
package adapters_test

import (
	"context"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTTokenManager_RoundTrip(t *testing.T) {
	tm := adapters.NewJWTTokenManager([]byte("test-secret"), "goingcrypt")
	ctx := context.Background()
	userID := uuid.New()

	token, err := tm.GenerateAccessToken(ctx, userID)
	require.NoError(t, err)

	got, err := tm.ValidateAccessToken(ctx, token)
	require.NoError(t, err)
	assert.Equal(t, userID, got)
}

func TestJWTTokenManager_RejectsGarbage(t *testing.T) {
	tm := adapters.NewJWTTokenManager([]byte("test-secret"), "goingcrypt")
	_, err := tm.ValidateAccessToken(context.Background(), "garbage.token.value")
	assert.Error(t, err)
}

func TestJWTTokenManager_RejectsWrongSecret(t *testing.T) {
	ctx := context.Background()
	signer := adapters.NewJWTTokenManager([]byte("secret-a"), "goingcrypt")
	verifier := adapters.NewJWTTokenManager([]byte("secret-b"), "goingcrypt")
	token, _ := signer.GenerateAccessToken(ctx, uuid.New())
	_, err := verifier.ValidateAccessToken(ctx, token)
	assert.Error(t, err)
}

func TestJWTTokenManager_RejectsWrongIssuer(t *testing.T) {
	ctx := context.Background()
	signer := adapters.NewJWTTokenManager([]byte("secret"), "evil")
	verifier := adapters.NewJWTTokenManager([]byte("secret"), "goingcrypt")
	token, _ := signer.GenerateAccessToken(ctx, uuid.New())
	_, err := verifier.ValidateAccessToken(ctx, token)
	assert.Error(t, err)
}

func TestJWTTokenManager_RejectsNonHMACAlg(t *testing.T) {
	// A token with alg "none" must be rejected by the signing-method guard.
	claims := jwt.RegisteredClaims{Subject: uuid.New().String(), Issuer: "goingcrypt"}
	tok := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signed, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	tm := adapters.NewJWTTokenManager([]byte("secret"), "goingcrypt")
	_, err = tm.ValidateAccessToken(context.Background(), signed)
	assert.Error(t, err)
}
```

- [ ] **Step 4: `adapters/totp_test.go`**

```go
package adapters_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/adapters"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTOTPAdapter_GenerateAndValidate(t *testing.T) {
	a := adapters.NewTOTPAdapter()
	ctx := context.Background()

	secret, err := a.GenerateSecret(ctx)
	require.NoError(t, err)
	assert.NotEmpty(t, secret)

	code, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	assert.True(t, a.Validate(ctx, secret, code))
	assert.False(t, a.Validate(ctx, secret, "000000"))
}

func TestTOTPAdapter_ProvisioningURI(t *testing.T) {
	a := adapters.NewTOTPAdapter()
	ctx := context.Background()
	secret, _ := a.GenerateSecret(ctx)
	uri := a.GenerateProvisioningURI(ctx, secret, "alice", "goingcrypt")
	assert.True(t, strings.HasPrefix(uri, "otpauth://totp/"))
	assert.Contains(t, uri, "issuer=goingcrypt")
}
```

- [ ] **Step 5: Run and verify**

Run: `go test ./adapters/ -cover` (note: package `adapters`, not recursive — postgres/http are subpackages)
Expected: `ok ... coverage:` ≥ 75% for package `adapters`.

- [ ] **Step 6: Commit**

```bash
git add adapters/generator_test.go adapters/hasher_test.go adapters/token_manager_test.go adapters/totp_test.go
git commit -m "test(adapters): cover generator, hasher, JWT and TOTP adapters

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 7: HTTP handler tests (service mocks + httptest)

Handlers depend on `services.AuthService` / `services.LinkService` interfaces. There are no service mocks yet (existing mocks cover repos/ports only), so hand-write them in the existing `testify/mock` style, then drive each route with `httptest`.

**Files:**
- Create: `internal/ports/services/mocks/auth_service.go`
- Create: `internal/ports/services/mocks/link_service.go`
- Create: `adapters/http/helpers_test.go`, `adapters/http/health_handler_test.go`, `adapters/http/auth_handler_test.go`, `adapters/http/link_handler_test.go`, `adapters/http/middleware_test.go`

**Interfaces:**
- Consumes: `services.AuthService`, `services.LinkService` (method sets below), the handler constructors `NewAuthHandler`/`NewLinkHandler`/`NewHealthHandler`, `AuthMiddleware`, `chi`.
- Produces: `adapters/http` coverage ≥ 75%; mock types `mocks.AuthService`, `mocks.LinkService`.
- The `AuthService` interface methods (from `internal/ports/services/auth.go`): `SignUp(ctx, SignUpInput) (SignUpOutput, error)`, `Login(ctx, LoginInput) (LoginOutput, error)`, `LoginWithMFA(ctx, LoginWithMFAInput) (LoginWithMFAOutput, error)`, `RefreshTokens(ctx, RefreshTokensInput) (RefreshTokensOutput, error)`, `Logout(ctx, LogoutInput) error`, `EnableMFA(ctx, EnableMFAInput) (EnableMFAOutput, error)`, `ConfirmMFA(ctx, ConfirmMFAInput) error`.
- The `LinkService` interface methods (from `internal/ports/services/link.go`): `CreateLink(ctx, CreateLinkInput) (CreateLinkOutput, error)`, `AccessLink(ctx, AccessLinkInput) (AccessLinkOutput, error)`, `DeleteLink(ctx, DeleteLinkInput) error`.

- [ ] **Step 1: Confirm the exact service interface signatures**

Run: `sed -n '1,120p' internal/ports/services/auth.go internal/ports/services/link.go`
Use the printed signatures verbatim when writing the mocks (the Input/Output struct field names matter for the handler tests). Do not guess — copy from source.

- [ ] **Step 2: Hand-write `internal/ports/services/mocks/auth_service.go`**

Mirror the existing mock style (`internal/core/mocks/*.go`): a struct embedding `mock.Mock`, one method per interface method, using `m.Called(...)` and typed returns. Template (fill every method from the signatures in Step 1):

```go
package mocks

import (
	"context"

	"github.com/carvalhosauro/goingcrypt/internal/ports/services"
	"github.com/stretchr/testify/mock"
)

type AuthService struct {
	mock.Mock
}

func (m *AuthService) SignUp(ctx context.Context, in services.SignUpInput) (services.SignUpOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.SignUpOutput), args.Error(1)
}

func (m *AuthService) Login(ctx context.Context, in services.LoginInput) (services.LoginOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.LoginOutput), args.Error(1)
}

func (m *AuthService) LoginWithMFA(ctx context.Context, in services.LoginWithMFAInput) (services.LoginWithMFAOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.LoginWithMFAOutput), args.Error(1)
}

func (m *AuthService) RefreshTokens(ctx context.Context, in services.RefreshTokensInput) (services.RefreshTokensOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.RefreshTokensOutput), args.Error(1)
}

func (m *AuthService) Logout(ctx context.Context, in services.LogoutInput) error {
	return m.Called(ctx, in).Error(0)
}

func (m *AuthService) EnableMFA(ctx context.Context, in services.EnableMFAInput) (services.EnableMFAOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.EnableMFAOutput), args.Error(1)
}

func (m *AuthService) ConfirmMFA(ctx context.Context, in services.ConfirmMFAInput) error {
	return m.Called(ctx, in).Error(0)
}
```

Verify it satisfies the interface by adding a compile-time assertion at the bottom: `var _ services.AuthService = (*AuthService)(nil)`.

- [ ] **Step 3: Hand-write `internal/ports/services/mocks/link_service.go`**

```go
package mocks

import (
	"context"

	"github.com/carvalhosauro/goingcrypt/internal/ports/services"
	"github.com/stretchr/testify/mock"
)

type LinkService struct {
	mock.Mock
}

func (m *LinkService) CreateLink(ctx context.Context, in services.CreateLinkInput) (services.CreateLinkOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.CreateLinkOutput), args.Error(1)
}

func (m *LinkService) AccessLink(ctx context.Context, in services.AccessLinkInput) (services.AccessLinkOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.AccessLinkOutput), args.Error(1)
}

func (m *LinkService) DeleteLink(ctx context.Context, in services.DeleteLinkInput) error {
	return m.Called(ctx, in).Error(0)
}

var _ services.LinkService = (*LinkService)(nil)
```

- [ ] **Step 4: `adapters/http/helpers_test.go`** (white-box; package `http`)

```go
package http

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractIP(t *testing.T) {
	t.Run("from RemoteAddr host:port", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "203.0.113.5:54321"
		assert.Equal(t, "203.0.113.5", extractIP(r))
	})
	t.Run("XFF fallback when RemoteAddr has no port", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "bad"
		r.Header.Set("X-Forwarded-For", "198.51.100.7, 10.0.0.1")
		assert.Equal(t, "198.51.100.7", extractIP(r))
	})
	t.Run("X-Real-IP fallback", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "bad"
		r.Header.Set("X-Real-IP", "192.0.2.9")
		assert.Equal(t, "192.0.2.9", extractIP(r))
	})
}

type sample struct {
	Name string `json:"name" validate:"required"`
}

func TestValidateStruct(t *testing.T) {
	assert.Nil(t, validateStruct(&sample{Name: "ok"}))
	errs := validateStruct(&sample{})
	assert.Contains(t, errs, "name")
}
```

- [ ] **Step 5: `adapters/http/health_handler_test.go`** (package `http_test`)

```go
package http_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	adapthttp "github.com/carvalhosauro/goingcrypt/adapters/http"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthHandler(t *testing.T) {
	r := chi.NewRouter()
	r.Route("/health", adapthttp.NewHealthHandler().RegisterRoutes)

	req := httptest.NewRequest("GET", "/health/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, 200, rec.Code)
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "ok", body["status"])
}
```

- [ ] **Step 6: `adapters/http/auth_handler_test.go`** (package `http_test`)

Write a router builder helper and one test per branch. Use the verified Input/Output structs. Cover, at minimum:
  - `SignUp` happy path → 201 + tokens in body (mock `SignUp` returns a `SignUpOutput`).
  - `SignUp` invalid body (malformed JSON) → 400.
  - `SignUp` validation error (missing username) → 400 with `errors` map.
  - `SignUp` username taken (`domain.ErrUsernameTaken`) → 409.
  - `Login` happy path (no MFA) → 200 + tokens.
  - `Login` MFA required (`LoginOutput{MFARequired:true}`) → 200 `{mfa_required:true}`.
  - `Login` with `mfa_code` present → calls `LoginWithMFA` → 200 + tokens.
  - `Login` invalid credentials (`domain.ErrInvalidCredentials`) → 401.
  - `Recovery` / `RecoveryConfirm` → 501.

Full example for the first two cases (replicate the pattern for the rest):

```go
package http_test

import (
	"bytes"
	"net/http/httptest"
	"testing"

	adapthttp "github.com/carvalhosauro/goingcrypt/adapters/http"
	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/carvalhosauro/goingcrypt/internal/ports/services"
	"github.com/carvalhosauro/goingcrypt/internal/ports/services/mocks"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func authRouter(svc services.AuthService) *chi.Mux {
	r := chi.NewRouter()
	r.Route("/api/v1/auth", adapthttp.NewAuthHandler(svc).RegisterRoutes)
	return r
}

func TestSignUp_HappyPath(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("SignUp", mock.Anything, mock.AnythingOfType("services.SignUpInput")).
		Return(services.SignUpOutput{UserID: uuid.New(), AccessToken: "at", RefreshToken: "rt"}, nil)

	req := httptest.NewRequest("POST", "/api/v1/auth/signup",
		bytes.NewBufferString(`{"username":"alice","password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)

	assert.Equal(t, 201, rec.Code)
	assert.Contains(t, rec.Body.String(), `"access_token":"at"`)
}

func TestSignUp_InvalidBody(t *testing.T) {
	svc := &mocks.AuthService{}
	req := httptest.NewRequest("POST", "/api/v1/auth/signup", bytes.NewBufferString(`{bad`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 400, rec.Code)
}

func TestSignUp_UsernameTaken(t *testing.T) {
	svc := &mocks.AuthService{}
	svc.On("SignUp", mock.Anything, mock.Anything).
		Return(services.SignUpOutput{}, domain.ErrUsernameTaken)
	req := httptest.NewRequest("POST", "/api/v1/auth/signup",
		bytes.NewBufferString(`{"username":"alice","password":"password123"}`))
	rec := httptest.NewRecorder()
	authRouter(svc).ServeHTTP(rec, req)
	assert.Equal(t, 409, rec.Code)
}
```

(Write the remaining enumerated cases following this exact shape; for `Login` with MFA, send `"mfa_code":"123456"` and assert the mock's `LoginWithMFA` was called.)

- [ ] **Step 7: `adapters/http/link_handler_test.go`** (package `http_test`)

Cover:
  - `Create` happy path → 201 + `{slug}` (mock `CreateLink` → `CreateLinkOutput{Slug:"s"}`).
  - `Create` invalid body → 400.
  - `Create` validation error (missing `key`/`ciphered_text`) → 400.
  - `Create` invalid `expires_in` (e.g. `"banana"`) → 400 (the handler's `toInput` returns a parse error).
  - `Access` happy path → 200 + `{ciphered_text}` (route `GET /api/v1/links/{slug}` with JSON body `{"key":"..."}`).
  - `Access` not found (`domain.ErrLinkNotFound`) → 404.
  - `Delete` without auth context → 401.
  - `Delete` happy path with userID in context → 204. To inject the userID, wrap the router with a middleware that sets `context.WithValue(r.Context(), <userIDKey>, uuid)` — since `userIDKey` is unexported, put this test in package `http` (white-box) OR add the `Authorization: Bearer` flow via `AuthMiddleware` with a real token. Simplest: white-box test in package `http` for the Delete-auth cases, using the unexported `userIDKey`.

Example for the auth-context Delete (white-box, package `http`):

```go
package http

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/carvalhosauro/goingcrypt/internal/ports/services"
	"github.com/carvalhosauro/goingcrypt/internal/ports/services/mocks"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestDelete_Unauthorized(t *testing.T) {
	h := NewLinkHandler(&mocks.LinkService{})
	r := chi.NewRouter()
	r.Route("/api/v1/links", h.RegisterRoutes)
	req := httptest.NewRequest("DELETE", "/api/v1/links/abc", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, 401, rec.Code)
}

func TestDelete_HappyPath(t *testing.T) {
	svc := &mocks.LinkService{}
	svc.On("DeleteLink", mock.Anything, mock.AnythingOfType("services.DeleteLinkInput")).Return(nil)
	h := NewLinkHandler(svc)

	r := chi.NewRouter()
	uid := uuid.New()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), userIDKey, uid)))
		})
	})
	r.Route("/api/v1/links", h.RegisterRoutes)

	req := httptest.NewRequest("DELETE", "/api/v1/links/abc", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, 204, rec.Code)
	_ = services.DeleteLinkInput{} // ensure import used
}
```

(Add `import "net/http"` to the white-box file. Place black-box cases that don't need `userIDKey` in a `http_test` file; auth-context cases in a `http` package file.)

- [ ] **Step 8: `adapters/http/middleware_test.go`** (white-box, package `http`)

```go
package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/carvalhosauro/goingcrypt/internal/core/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAuthMiddleware_InjectsUserID(t *testing.T) {
	uid := uuid.New()
	tm := &mocks.TokenManager{}
	tm.On("ValidateAccessToken", mock.Anything, "good").Return(uid, nil)

	var seen any
	h := AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Context().Value(userIDKey)
	}))
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer good")
	h.ServeHTTP(httptest.NewRecorder(), req)
	assert.Equal(t, uid, seen)
}

func TestAuthMiddleware_NoHeaderNoInjection(t *testing.T) {
	tm := &mocks.TokenManager{}
	var seen any = "untouched"
	h := AuthMiddleware(tm)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Context().Value(userIDKey)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	assert.Nil(t, seen)
	_ = context.Background()
}
```

Confirm the `TokenManager` mock signature in `internal/core/mocks/token_manager.go` matches `ValidateAccessToken(ctx, string) (uuid.UUID, error)` before writing (Step 1 of Task 1 style — verify, don't guess).

- [ ] **Step 9: Run, fix, verify coverage**

Run: `go get github.com/stretchr/testify/mock` (already present) then `go test ./adapters/http/... -cover`
Expected: `ok ... coverage:` ≥ 75% for `adapters/http`. If a route branch is uncovered, add the missing enumerated case.

- [ ] **Step 10: Commit**

```bash
git add internal/ports/services/mocks/ adapters/http/*_test.go
git commit -m "test(http): cover handlers, helpers and auth middleware

Hand-write AuthService/LinkService testify mocks and drive every route
branch with httptest.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 8: Postgres integration tests via testcontainers

Spin up an ephemeral Postgres with `testcontainers-go`, apply the existing migrations with `golang-migrate`, and test each repository against the real DB. All files carry `//go:build integration` so the default `go test ./...` skips them.

**Files:**
- Create: `adapters/postgres/maindb_test.go` (harness, build-tagged)
- Create: `adapters/postgres/link_repository_test.go`, `user_repository_test.go`, `refresh_token_repository_test.go`, `transactor_test.go` (all build-tagged)
- Modify: `go.mod` / `go.sum` (add testcontainers; promote migrate to direct)

**Interfaces:**
- Consumes: `postgres.NewDB`, `postgres.NewUserRepository`, `postgres.NewLinkRepository`, `postgres.NewRefreshTokenRepository`, `postgres.NewTransactor`; migrations at `cmd/migrate/migrations`.
- Produces: a `setupTestDB(t)` helper returning a ready `*sqlx.DB` (via the repos) and `adapters/postgres` coverage ≥ 75%.

- [ ] **Step 1: Add the testcontainers dependency**

Run:
```bash
go get github.com/testcontainers/testcontainers-go@latest
go get github.com/testcontainers/testcontainers-go/modules/postgres@latest
go mod tidy
```
Expected: `go.mod` now lists both as direct deps and `golang-migrate/migrate/v4` loses its `// indirect` marker once the harness imports it.

- [ ] **Step 2: Inspect the repository constructors and method signatures**

Run: `sed -n '1,60p' adapters/postgres/db.go adapters/postgres/user_repository.go adapters/postgres/link_repository.go adapters/postgres/refresh_token_repository.go adapters/postgres/transactor.go`
Note the exact constructor signatures and method sets (e.g. `NewDB(addr string, maxOpen, maxIdle int, maxIdleTime string)`), and which interface each repo satisfies. Write tests against the real method names — do not guess.

- [ ] **Step 3: Write the harness `adapters/postgres/maindb_test.go`**

```go
//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/carvalhosauro/goingcrypt/adapters/postgres"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"github.com/stretchr/testify/require"
)

// setupTestDB starts an ephemeral Postgres, applies all migrations, and
// returns a connected *sqlx.DB. The container is terminated on test cleanup.
func setupTestDB(t *testing.T) *sqlx.DB {
	t.Helper()
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("goingcrypt_test"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(),
		// extra safety: wait for the second "ready" line postgres prints
		tcpostgres.WithSQLDriver("postgres"),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// Apply migrations from the repo's migration directory.
	m, err := migrate.New("file://../../cmd/migrate/migrations", dsn)
	require.NoError(t, err)
	require.NoError(t, m.Up())

	db, err := postgres.NewDB(dsn, 5, 2, "1m")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	// sanity: connection alive
	ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	require.NoError(t, db.PingContext(ctxPing))
	return db
}
```

> If `postgres.NewDB` returns a type other than `*sqlx.DB`, adjust the return type to match Step 2's findings. If `BasicWaitStrategies` is unavailable in the pinned module version, replace the wait option with `testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp"))` and import `github.com/testcontainers/testcontainers-go`. Keep the `wait` import only if used.

- [ ] **Step 4: Write `adapters/postgres/user_repository_test.go`**

```go
//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters/postgres"
	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepository_CreateAndGet(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	u := &domain.User{ID: uuid.New(), Username: "alice", Password: "hashed"}
	require.NoError(t, repo.Create(ctx, u))

	got, err := repo.GetByUsername(ctx, "alice")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, u.ID, got.ID)

	byID, err := repo.GetByID(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, "alice", byID.Username)

	missing, err := repo.GetByUsername(ctx, "nobody")
	require.NoError(t, err)
	assert.Nil(t, missing)
}
```

Add an `Update`/MFA-enable round-trip test if `UserRepository` exposes `Update` (confirm in Step 2).

- [ ] **Step 5: Write `adapters/postgres/link_repository_test.go`**

Cover the methods confirmed in Step 2 — at minimum `Create`, `GetBySlug` (found + not-found→nil), `Update` (status transition persists), `CreateAccessLog`, `Delete`, and `InvalidateExpiredLinks` if present. Example:

```go
//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/carvalhosauro/goingcrypt/adapters/postgres"
	"github.com/carvalhosauro/goingcrypt/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLinkRepository_CreateGetUpdateDelete(t *testing.T) {
	db := setupTestDB(t)
	repo := postgres.NewLinkRepository(db)
	ctx := context.Background()

	l := &domain.Link{ID: uuid.New(), Slug: "slug123456789012345678", HashedKey: "h", CipheredText: "c", Status: domain.StatusWaiting}
	require.NoError(t, repo.Create(ctx, l))

	got, err := repo.GetBySlug(ctx, l.Slug)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, domain.StatusWaiting, got.Status)

	got.Status = domain.StatusOpened
	require.NoError(t, repo.Update(ctx, got))
	reread, _ := repo.GetBySlug(ctx, l.Slug)
	assert.Equal(t, domain.StatusOpened, reread.Status)

	require.NoError(t, repo.Delete(ctx, l.Slug))
	gone, err := repo.GetBySlug(ctx, l.Slug)
	require.NoError(t, err)
	assert.Nil(t, gone)
}
```

(Slug must be 22 chars to fit `VARCHAR(22)` — the example slug above is 22 chars; verify and use `adapters.NewGenerator().GenerateSlug` if you prefer a real one. `CreateAccessLog` needs a valid `LinkID` referencing an existing link — create the link first.)

- [ ] **Step 6: Write `adapters/postgres/refresh_token_repository_test.go`**

Cover `Create`, `GetByHash` (found + not-found→nil), `Update` (revoke persists). Requires a parent user row (FK) — create a user first via `NewUserRepository`. Mirror the patterns above.

- [ ] **Step 7: Write `adapters/postgres/transactor_test.go`**

Cover `RunInTx`: (a) committed writes are visible after the function returns nil; (b) a returned error rolls back (no row persists). Example assertion uses a repo write inside the tx callback.

- [ ] **Step 8: Run the integration suite (Docker required)**

Run: `go test -tags=integration ./adapters/postgres/... -count=1 2>&1 | tail -20`
Expected: `ok github.com/carvalhosauro/goingcrypt/adapters/postgres`. First run pulls `postgres:16-alpine` (slow); subsequent runs are fast.
Also confirm the default run still skips them: `go test ./adapters/postgres/...` → `ok ... [no test files]` or `[no tests to run]`.

- [ ] **Step 9: Verify coverage of the package with the tag**

Run: `go test -tags=integration ./adapters/postgres/... -cover`
Expected: `coverage:` ≥ 75%. Add cases for any uncovered repo method.

- [ ] **Step 10: Commit**

```bash
git add go.mod go.sum adapters/postgres/*_test.go
git commit -m "test(postgres): integration-test repositories with testcontainers

Spin up ephemeral Postgres, apply migrations via golang-migrate, and test
user/link/refresh-token repositories and the transactor against a real DB.
Gated behind the integration build tag so the default test run stays fast.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 9: Coverage gate config + cover-check task + verify 80%

**Files:**
- Create: `.testcoverage.yml`
- Modify: `mise.toml` (add `test-integration`, `cover-check` tasks)

**Interfaces:**
- Consumes: the test suites from Tasks 4–8.
- Produces: `mise run cover-check` exits 0 only when thresholds are met.

- [ ] **Step 1: Create `.testcoverage.yml`**

```yaml
profile: coverage.out

threshold:
  file: 0
  package: 75
  total: 80

override:
  - path: ^internal/core$
    threshold: 90
  - path: ^internal/domain$
    threshold: 90

exclude:
  paths:
    - mocks
    - ^cmd/
    - internal/web
```

- [ ] **Step 2: Add mise tasks**

Add to `mise.toml`:

```toml
[tasks.test-integration]
description = "Run all tests including DB integration tests (requires Docker)"
run = "go test -tags=integration ./... -count=1"

[tasks.cover-check]
description = "Run tests (incl. integration) with coverage and enforce per-layer thresholds"
run = """
go test -tags=integration ./... -coverprofile=coverage.out -covermode=atomic
go-test-coverage --config .testcoverage.yml
"""
```

- [ ] **Step 3: Run the gate (Docker required)**

Run: `mise run cover-check 2>&1 | tail -30`
Expected: prints per-package coverage and `PASS` / exit 0; total ≥ 80%, core & domain ≥ 90%, every non-excluded package ≥ 75%.

- [ ] **Step 4: If any package is below threshold, close the gap**

go-test-coverage prints each failing package. Add the missing enumerated test cases (Tasks 6–8) for the offending package and re-run Step 3 until it passes. Do not lower thresholds — the 80%/90% targets are locked (Global Constraints).

- [ ] **Step 5: Commit**

```bash
git add .testcoverage.yml mise.toml
git commit -m "ci: add per-layer coverage gate and cover-check task

total >= 80%, core/domain >= 90%, package default >= 75%; cmd, mocks and
the future web embed are excluded. cover-check runs the integration suite.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 10: lefthook hooks + mise hooks/dx tasks

**Files:**
- Create: `lefthook.yml`
- Modify: `mise.toml` (add `hooks`, `dx` tasks)

**Interfaces:**
- Produces: installed git hooks (pre-commit/commit-msg/pre-push) and `mise run dx`.

- [ ] **Step 1: Create `lefthook.yml`**

```yaml
pre-commit:
  parallel: true
  commands:
    fmt:
      glob: "*.go"
      run: golangci-lint fmt --diff {staged_files}
    vet:
      run: go vet ./...
    lint:
      glob: "*.go"
      run: golangci-lint run

commit-msg:
  commands:
    conventional:
      run: |
        head -1 "{1}" | grep -Eq '^(feat|fix|chore|refactor|docs|test|perf|build|ci|style|revert)(\([a-z0-9_-]+\))?!?: .+' \
          || { echo "✗ Commit message must follow Conventional Commits: type(scope): subject"; exit 1; }

pre-push:
  commands:
    cover-check:
      run: mise run cover-check
```

> `{1}` is lefthook's placeholder for the commit-message file path in `commit-msg`. `{staged_files}` limits fmt to staged Go files.

- [ ] **Step 2: Add mise tasks**

```toml
[tasks.hooks]
description = "Install git hooks via lefthook"
run = "lefthook install"

[tasks.dx]
description = "Run the full local quality gate (mirrors CI)"
run = """
golangci-lint fmt ./...
golangci-lint run ./...
mise run cover-check
go build ./...
"""
```

- [ ] **Step 3: Install hooks and smoke-test**

Run: `mise run hooks && ls .git/hooks/pre-commit .git/hooks/commit-msg .git/hooks/pre-push`
Expected: all three hook files exist.

- [ ] **Step 4: Verify the commit-msg regex blocks a bad message**

Run: `echo "bad message" > /tmp/cmsg && head -1 /tmp/cmsg | grep -Eq '^(feat|fix|chore|refactor|docs|test|perf|build|ci|style|revert)(\([a-z0-9_-]+\))?!?: .+' && echo PASS || echo BLOCKED`
Expected: `BLOCKED`. Then test a good one: `echo "feat(core): x" | head -1 | grep -Eq '...' && echo PASS` → `PASS`.

- [ ] **Step 5: Verify `mise run dx` is green (Docker required)**

Run: `mise run dx 2>&1 | tail -15`
Expected: format/lint clean, cover-check passes, build succeeds; exit 0.

- [ ] **Step 6: Commit**

```bash
git add lefthook.yml mise.toml
git commit -m "ci: add lefthook hooks and dx task

pre-commit runs fmt/vet/lint; commit-msg enforces Conventional Commits via
regex (no Node); pre-push runs the coverage gate. mise run dx mirrors CI.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 11: GitHub Actions CI

**Files:**
- Create: `.github/workflows/ci.yml`

**Interfaces:**
- Produces: a CI job that fails on format drift, lint errors, test failure, coverage below threshold, or build break. ubuntu-latest provides Docker, so testcontainers works.

- [ ] **Step 1: Create `.github/workflows/ci.yml`**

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

      - uses: jdx/mise-action@v2
        with:
          install: true

      - name: Verify formatting
        run: golangci-lint fmt --diff ./...

      - name: Lint
        run: golangci-lint run ./...

      - name: Test + coverage gate (incl. integration)
        run: mise run cover-check

      - name: Build
        run: go build ./...
```

> `jdx/mise-action@v2` reads `mise.toml` and installs the pinned go/golangci-lint/lefthook/go-test-coverage. The Docker daemon on `ubuntu-latest` lets testcontainers start Postgres without an extra service block.

- [ ] **Step 2: Validate the workflow locally (syntax)**

Run: `golangci-lint fmt --diff ./... >/dev/null && echo "fmt-cmd-ok"` and visually confirm the YAML is well-formed (2-space indent, valid keys). Optionally `python3 -c "import yaml,sys;yaml.safe_load(open('.github/workflows/ci.yml'))" && echo YAML-OK` (python is available ambiently; it is NOT added as a repo dependency).

- [ ] **Step 3: Commit**

```bash
git add .github/workflows/ci.yml
git commit -m "ci: add GitHub Actions quality pipeline

fmt-diff, lint, coverage gate (with integration tests via Docker) and
build, provisioned from mise.

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

### Task 12: gitignore artifacts + final whole-gate verification

**Files:**
- Modify: `.gitignore`

- [ ] **Step 1: Append coverage artifacts to `.gitignore`**

Add these lines (the file already ignores `.omc`, `.env`, `bin/`, `tmp/`):

```
coverage.out
coverage.html
```

- [ ] **Step 2: Full local gate, from a clean state (Docker required)**

Run:
```bash
mise install
go test ./... 2>&1 | tail -3          # unit-only: fast, all green / no test files
mise run dx 2>&1 | tail -20           # fmt clean, lint clean, cover-check >=80%, build ok
```
Expected: `go test ./...` all `ok`/`no test files`; `mise run dx` exits 0 with the coverage gate reporting total ≥ 80%, core & domain ≥ 90%.

- [ ] **Step 3: Confirm every acceptance criterion from the spec**

Walk the spec §8 list and confirm each:
1. `mise install` provisions golangci-lint/lefthook/go-test-coverage at pinned versions — ✅ (Task 2).
2. `go test ./...` fully green — ✅ (Task 1 + suites).
3. `golangci-lint run` clean — ✅ (Task 3).
4. `golangci-lint fmt --diff` no changes — ✅ (Task 3).
5. `mise run cover-check` passes per-layer thresholds — ✅ (Task 9).
6. `mise run hooks` installs lefthook; bad commit/format blocked — ✅ (Task 10).
7. PR triggers CI lint+cover-check+build — ✅ (Task 11).
8. No Node/npm/Python dependency added — ✅ (only Go modules added: testcontainers).

- [ ] **Step 4: Commit**

```bash
git add .gitignore
git commit -m "chore: ignore coverage artifacts

Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>"
```

---

## Notes for the executor

- **Verify before writing, never guess signatures.** Tasks 7 and 8 explicitly require reading the service interfaces and repository constructors first. The mock `m.Called` argument order and the `args.Get(0).(T)` casts must match the real signatures exactly or tests panic at runtime.
- **Docker is required** for Tasks 8–12 (testcontainers). If Docker is unavailable in the execution environment, complete Tasks 1–7 + 9 config authoring, and flag that the integration suite / full gate could not be executed locally — do not fake a green gate.
- **Coverage thresholds are locked** (Global Constraints). If a package can't reach its threshold, add tests; do not lower the numbers without an explicit user decision.
- Each task is independently committable and reviewable; do not bundle across tasks.
```
