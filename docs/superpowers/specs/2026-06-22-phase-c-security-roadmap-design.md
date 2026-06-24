# Phase C — Security Hardening & New Features — Roadmap Spec (macro)

**Date:** 2026-06-22
**Status:** Approved (macro design), pending spec review
**Type:** Umbrella / roadmap spec. Sequences and scopes three sub-phases (C1/C2/C3). It does **not** specify per-item implementation — each sub-phase gets its own brainstorm → spec → plan cycle.

This is one of three phases in the goingcrypt overhaul:

| Phase | Theme | Relationship |
|---|---|---|
| B — DX & Quality | quality rails (lint, coverage gate, CI) | foundation, specced separately |
| A — Frontend | rebuild React→Svelte (SPA, embedded), new UI/UX | C2/C3 couple with this |
| **C — Security** | hardening + new security features | **this roadmap** |

---

## 1. Vision

goingcrypt's core guarantee is **zero-knowledge**: the server stores `{slug, SHA-256(key), ciphertext}` and can never decrypt content (see README threat table). Phase C does **not** touch that model. It applies **defense-in-depth around** it: harden authentication, transport, abuse-resistance, and account recovery so that the surface *outside* the crypto core is as strong as the core itself.

Guiding principles:
- **No regression of the zero-knowledge property.** Nothing added here may give the server the ability to decrypt link content.
- **Close highest-risk / lowest-cost gaps first.** Order by risk-reduction per unit of effort.
- **Self-hosted first.** Defaults must work for a single-binary + Postgres deployment; scale-out (e.g. Redis) is a pluggable port, not a requirement.
- **Each sub-phase is independently shippable.**

---

## 2. Current security posture (audit summary)

Established by reading `auth_service.go`, `token_manager.go`, `hasher.go`, `middleware.go`, `auth_handler.go`, `link_handler.go`, `helpers.go`, `env.go`, `cmd/api/main.go`.

### Strong already
- **Argon2id** at OWASP minimums (64 MB, t=3, p=4), constant-time verify.
- **JWT HS256**, 15-minute access TTL, issuer + expiration validation, algorithm-confusion guard.
- **Refresh tokens**: 32 random bytes, SHA-256 hashed at rest, 30-day TTL, **rotation** (`ReplacedBy` set, old token revoked), revoked on logout.
- **MFA TOTP**: enable→confirm flow; `LoginWithMFA` re-verifies password before accepting the code (prevents MFA-step bypass).
- **Links**: single-use, constant-time key comparison, client-side AES-256-GCM.

### Gaps (the work of Phase C)

**Critical — service capabilities with no HTTP route (dead/unreachable code):**
- `RefreshTokens`, `Logout`, `EnableMFA`, `ConfirmMFA` exist in `auth_service.go` and are documented in `docs/bruno/`, but `AuthHandler.RegisterRoutes` (`adapters/http/auth_handler.go:45-50`) only registers `signup`, `login`, `recovery`, `recovery/confirm`. No handlers exist for refresh/logout/MFA. `Recovery`/`RecoveryConfirm` are `501` stubs. → A user **cannot** refresh, log out, or enable MFA via the API today.

**Hardening absent:**
1. No security headers (no CSP/HSTS/X-Frame-Options/X-Content-Type-Options/Referrer-Policy/Permissions-Policy). CSP matters most: the client-side crypto page must be protected from injected scripts that could exfiltrate the decryption key.
2. No rate limiting anywhere → brute-force of passwords, 6-digit MFA codes, link keys; user enumeration.
3. No failed-attempt throttle/lockout on login or MFA.
4. No request body size limit (`http.MaxBytesReader`) → memory-exhaustion DoS.
5. No per-request timeout middleware (only the server's `WriteTimeout`).
6. `extractIP` honors `X-Forwarded-For`/`X-Real-IP` as fallback (spoofable) — becomes an evasion vector once rate-limiting keys on IP.
7. No refresh-token **reuse detection**: rotation exists, but replaying a revoked token only returns an error; theft is not detected. Best practice: reuse → revoke the entire token family.
8. Tokens (access + refresh) returned in the JSON body → frontend must store them in JS-accessible storage → XSS yields full token theft.
9. TOTP secret stored in plaintext (`users.mfa_secret`) → DB compromise enables MFA bypass.
10. No MFA backup codes / working recovery flow → lost authenticator = lockout.
11. Audit logging exists only for link access; auth events (login success/failure, MFA, refresh, logout) are not recorded.
12. Weak password policy (min length 8, no breach check, no strength signal).

---

## 3. Sub-phases

### C1 — Baseline Hardening
**Goal:** Close the highest-risk, lowest-cost gaps with backend-only middleware. No API contract change, no frontend dependency.

Scope:
- **Security headers middleware**: CSP (locked-down, `default-src 'self'`, no inline where avoidable), HSTS, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Permissions-Policy` minimal.
- **Rate limiting**: per-IP and per-account limits on `/auth/*`, link access, and (future) `/refresh`. Pluggable store (see §4.3).
- **Login/MFA throttle + lockout**: escalating delay / temporary lock after N failures.
- **Request hardening**: `http.MaxBytesReader` body cap; `chi` `Timeout` middleware.
- **Trusted-proxy IP resolution**: configurable trusted CIDRs; `XFF`/`X-Real-IP` honored **only** from trusted hops, else `RemoteAddr`.
- **Auth audit logging**: record login success/failure, MFA events, refresh, logout — reusing the existing access-log pattern.

Dependencies: **none.** Fully independent of Phase A; can begin immediately after Phase B.
Risk reduction: high. Effort: low–medium.

### C2 — Auth Completeness & Session Security
**Goal:** Make existing auth capabilities reachable and harden the session lifecycle.

Scope:
- **Wire missing routes + handlers**: `POST /auth/refresh`, `POST /auth/logout`, `POST /auth/mfa/enable`, `POST /auth/mfa/confirm` (the service methods already exist).
- **Refresh-token reuse detection**: presenting a revoked/replaced token revokes the entire family for that user/chain (theft signal).
- **Session / device management**: list active refresh tokens (device, IP, issued-at), revoke one, revoke all.
- **Encrypt TOTP secret at rest**: AES-GCM with a server-side key (see §4.4).

Dependencies: C1 (rate limits apply to the new endpoints). **Cross-cuts Phase A** for the token-transport decision (§4.1) and the session-management UI.
Risk reduction: high. Effort: medium.

### C3 — Advanced Features
**Goal:** Cutting-edge, user-facing security features. Largest effort; heavy frontend coupling.

Scope:
- **Passkeys / WebAuthn** (`go-webauthn`): phishing-resistant auth and/or strong MFA. Requires browser ceremonies (Phase A).
- **Breached-password check** (HaveIBeenPwned k-anonymity API) at signup and password change.
- **MFA backup codes + account recovery**: implement the `501` recovery stubs properly; one-time backup codes.
- **Link-level controls**: password-protected links and/or max-view-count links (extends the link domain without breaking zero-knowledge).

Dependencies: C1 + C2; strong Phase A frontend coupling (WebAuthn ceremonies, recovery UI, link options UI).
Risk reduction: medium–high (feature-dependent). Effort: high.

---

## 4. Cross-cutting decisions (to lock in each detailed spec)

These are deliberately **left open** at the roadmap level; each is resolved when the relevant sub-phase is specced, because each couples with Phase A and/or deployment topology.

### 4.1 Token transport — **recommended: HttpOnly cookie + CSRF**
Today tokens are returned in the JSON body. Recommendation: deliver the refresh token as an `HttpOnly; Secure; SameSite` cookie and protect state-changing requests with a CSRF token; keep the short-lived access token in memory (not localStorage). This removes the XSS-token-theft path (gap #8) but changes the API contract and the frontend — so it **must be locked jointly with Phase A** and lands in C2. If kept body-based, document the residual XSS risk explicitly.

### 4.2 Deployment topology / trusted proxy
Assume a reverse proxy terminates TLS in front of the binary. C1's trusted-proxy IP resolution needs the operator to configure trusted CIDRs; HSTS assumes HTTPS at the edge. Confirm the real topology when speccing C1.

### 4.3 Rate-limit store — **recommended default: in-memory, port for Redis**
Single-binary self-hosted → in-memory limiter is the zero-dependency default. Define a small `RateLimiter` port so a Redis-backed adapter can be added for multi-instance deployments without touching call sites. Decide the concrete library (`go-chi/httprate` or custom) when speccing C1.

### 4.4 Server-side key management (TOTP-at-rest, C2)
Encrypting the TOTP secret introduces the project's first server-held symmetric key. Decide source (env-provided 32-byte key vs external KMS) and rotation story when speccing C2. This key encrypts only auth secrets — never link content — so the zero-knowledge guarantee for links is preserved.

---

## 5. Recommended global sequencing

```
Phase B (DX & Quality)
   └─► C1  Baseline Hardening      ← backend-only, start right after B
          └─► Phase A (Svelte rebuild)
                 └─► C2  Auth Completeness & Session Security  (needs A for cookie/CSRF + session UI)
                        └─► C3  Advanced Features               (needs A for WebAuthn/recovery/link UI)
```

C1 is the only sub-phase with no frontend dependency and should run as soon as Phase B's rails are in place. C2 and C3 interleave with Phase A because their value surfaces through the UI.

---

## 6. Acceptance (roadmap level)

This macro spec is "done" when:
1. The three sub-phases (C1/C2/C3) have agreed scope, ordering, and dependencies (this document).
2. The four cross-cutting decisions (§4) are recorded as explicit open items to resolve at sub-phase spec time.
3. The critical finding (unreachable auth routes) is captured as the first concrete work item of C2.

Each sub-phase's *implementation* acceptance criteria are defined in its own detailed spec, not here.

---

## 7. Out of scope

- Per-item implementation detail (middleware config values, exact CSP string, library choices, schema migrations) — deferred to each sub-phase's detailed spec.
- Any change to the client-side encryption model or the server's zero-knowledge property.
- Phase A (frontend) and Phase B (DX) work, except where noted as cross-cutting dependencies.
- Infrastructure/secrets-management platform selection (KMS vendor, WAF, etc.) beyond defining the in-app integration point.

---

## 8. Risks

| Risk | Mitigation |
|---|---|
| CSP too strict breaks the SPA / crypto page | Spec the exact CSP alongside Phase A; test against the real bundle before enforcing. |
| Rate-limit IP keying defeated by spoofed `XFF` | Trusted-proxy resolution (C1, §4.2) lands before/with rate limiting. |
| Token-transport change ripples through frontend late | Lock decision §4.1 jointly with Phase A, before C2 implementation. |
| Server-side TOTP key becomes a new compromise target | Scope key management (§4.4) explicitly; key covers only auth secrets, never link content. |
| WebAuthn (C3) underestimated | Isolated to last sub-phase; can be deferred without blocking C1/C2 value. |
